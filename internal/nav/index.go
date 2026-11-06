package nav

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
	gts "github.com/odvcencio/gotreesitter"
	"mayoi/internal/workspace"
)

// maxFile is the longest source whose definitions are indexed; a file
// larger than this is unlikely to be jumped within by hand.
const maxFile = 1 << 20

// maxWatchDirs caps the directories nav watches: past it, changes in new
// directories are picked up on the next start instead.
const maxWatchDirs = 20_000

// maxHits is the most candidates a Lookup returns.
const maxHits = 8

// skippedNav are directories the workspace tree does not skip but that
// hold no sources worth indexing.
var skippedNav = map[string]bool{"vendor": true, "dist": true, ".idea": true, "build": true}

// Hit is one place a word is declared.
type Hit struct {
	Path string
	Line int    // 0-based row
	Col  int    // runes from the line start to the name
	Kind string // "function", "class", …

	score int // ranking within one Lookup, not stored
}

// fileStamp tells an indexed file's state, so a watch event whose file
// did not actually change costs one stat and no parse.
type fileStamp struct {
	size int64
	mod  int64 // unix nanoseconds
}

// Index holds the definitions of the code files under a root. One
// goroutine walks the root when the index is made, then reindexes the
// paths a watcher reports; lookups read what is indexed so far, so a
// click works while the walk is still running.
type Index struct {
	root    string
	taggers taggers

	mu     sync.RWMutex
	words  map[string][]Hit
	stamps map[string]fileStamp

	dirty   chan string
	quit    chan struct{}
	walked  chan struct{} // closed once the first walk finished
	watcher *fsnotify.Watcher
	watched int

	walking atomic.Bool // the first walk is still going
	indexed atomic.Int64
}

// NewIndex starts indexing the code files under root and watching them
// for changes. Call Close when the workspace closes.
func NewIndex(root string) *Index {
	// The compact parse route is several times faster than the GLR one
	// on the fresh full parses the index does all day, and any parse it
	// declines falls back on its own.
	gts.SetAdmissionCandidateRouteDefault(true)
	ix := &Index{
		root:   root,
		words:  map[string][]Hit{},
		stamps: map[string]fileStamp{},
		dirty:  make(chan string, 256),
		quit:   make(chan struct{}),
		walked: make(chan struct{}),
	}
	ix.walking.Store(true)
	if w, err := fsnotify.NewWatcher(); err == nil {
		ix.watcher = w
		go ix.watch()
	} else {
		navLogf("watcher err=%v", err)
	}
	navLogf("new index root=%q", root)
	if abs, err := filepath.Abs(root); err != nil {
		navLogf("  abs err=%v", err)
	} else {
		navLogf("  abs=%q", abs)
	}
	if fi, err := os.Lstat(root); err != nil {
		navLogf("  lstat err=%v", err)
	} else {
		navLogf("  lstat mode=%v isDir=%v type=%v", fi.Mode(), fi.IsDir(), fi.Mode()&os.ModeType)
	}
	if fi, err := os.Stat(root); err != nil {
		navLogf("  stat err=%v", err)
	} else {
		navLogf("  stat mode=%v isDir=%v", fi.Mode(), fi.IsDir())
	}
	if eval, err := filepath.EvalSymlinks(root); err != nil {
		navLogf("  evalsymlinks err=%v", err)
	} else {
		navLogf("  evalsymlinks=%q", eval)
	}
	go ix.work()
	return ix
}

// Walking reports whether the first walk of the root is still going: a
// file it has not reached yet answers no lookups.
func (ix *Index) Walking() bool { return ix.walking.Load() }

// Indexed counts the files the walk has indexed so far.
func (ix *Index) Indexed() int64 { return ix.indexed.Load() }

// Memory estimates how many bytes the index holds: every word, the hits
// it carries, and the stamps of the indexed files. The grammar blobs and
// the compiled queries that serve the parsing live outside it, and the
// strings a hit points into are shared, so the estimate reads low.
func (ix *Index) Memory() int64 {
	const hitSize = 40   // a path header, a line, a column and a kind header
	const stampSize = 16 // a size and a mod time
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	var b int64
	for w, hits := range ix.words {
		b += int64(len(w)) + int64(len(hits))*hitSize
	}
	for p := range ix.stamps {
		b += int64(len(p)) + stampSize
	}
	return b
}

// Close stops the walk, the watcher and the worker.
func (ix *Index) Close() {
	close(ix.quit)
	if ix.watcher != nil {
		ix.watcher.Close()
	}
}

// Lookup ranks the declarations of a word, best first. from is the file
// the word was clicked in: hits near it rank higher.
func (ix *Index) Lookup(word, from string) []Hit {
	ix.mu.RLock()
	hits := ix.words[word]
	if len(hits) == 0 {
		ix.mu.RUnlock()
		return nil
	}
	out := make([]Hit, len(hits))
	copy(out, hits)
	ix.mu.RUnlock()

	dir := filepath.Dir(from)
	parent := filepath.Dir(dir)
	for i := range out {
		h := &out[i]
		s := 0
		switch {
		case h.Path == from:
			s += 40
		case filepath.Dir(h.Path) == dir:
			s += 30
		case filepath.Dir(filepath.Dir(h.Path)) == parent:
			s += 15
		}
		if !isTest(h.Path) {
			s += 8
		}
		s += extRank(h.Path)
		s += kindRank(h.Kind)
		h.score = s
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Line < out[j].Line
	})
	if len(out) > maxHits {
		out = out[:maxHits]
	}
	return out
}

// extRank prefers declarations in TypeScript over the same name's in
// JavaScript, whose files often sit beside the sources they came from.
// Both shift equally in a project of one kind, so only a mix reorders.
func extRank(path string) int {
	switch filepath.Ext(path) {
	case ".ts", ".tsx", ".mts", ".cts":
		return 8
	case ".js", ".jsx", ".mjs", ".cjs":
		return -8
	}
	return 0
}

// kindRank prefers the kinds a definition jump usually means.
func kindRank(kind string) int {
	switch kind {
	case "function", "method":
		return 6
	case "class", "interface", "struct", "type", "module", "enum", "trait", "impl":
		return 4
	case "constant", "variable":
		return 3
	case "field":
		return 1
	}
	return 0
}

// isTest reports whether a path looks like a test file, which ranks
// behind the sources it tests.
func isTest(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, "_test.go") || strings.HasPrefix(base, "test_") ||
		strings.HasSuffix(base, "_test.py") || strings.Contains(base, ".test.") ||
		strings.Contains(base, ".spec.")
}

// work walks the root once, then serves the paths the watcher reports
// until the index closes.
func (ix *Index) work() {
	defer func() {
		if ix.watcher != nil {
			ix.watcher.Close()
		}
	}()
	ix.walk(ix.root)
	navLogf("walk done root=%q indexed=%d walking=%v", ix.root, ix.indexed.Load(), ix.walking.Load())
	// The walk parsed every file of the root: the arenas those parses
	// sat in are strong references the GC cannot take, and the pool
	// keeps them until told. The next parse takes a fresh arena. The
	// free that follows asks the runtime to hand the memory back to the
	// system now, not whenever its next cycles get to it.
	gts.DrainArenaPools()
	debug.FreeOSMemory()
	ix.walking.Store(false)
	close(ix.walked)
	pending := map[string]bool{}
	for {
		select {
		case <-ix.quit:
			return
		case p := <-ix.dirty:
			pending[p] = true
			// Take what else queued while no one looked, so a burst
			// of saves of one file costs one reindex.
			for more := true; more; {
				select {
				case q := <-ix.dirty:
					pending[q] = true
				default:
					more = false
				}
			}
			for p := range pending {
				ix.refresh(p)
				delete(pending, p)
			}
			// A reindexed file leaves its parse's arena behind as the
			// walk did; a batch of saves gives back a batch of them.
			gts.DrainArenaPools()
			debug.FreeOSMemory()
		}
	}
}

// walk indexes the sources of a tree, watching the directories it
// passes so later changes find the index. The root is read with Stat,
// not the Lstat filepath.WalkDir starts from: a junction (mklink /j)
// root Lstats as a plain file, and a workspace opened through one would
// end its walk at once with nothing indexed. The entries below come
// from ReadDir, as WalkDir's descent reads them.
func (ix *Index) walk(root string) {
	info, err := os.Stat(root)
	if err != nil {
		navLogf("walk root err %q err=%v", root, err)
		return
	}
	if !info.IsDir() {
		navLogf("walk root not a dir %q", root)
		return
	}
	ix.walkDir(root)
}

// walkDir indexes one directory's tree, depth first.
func (ix *Index) walkDir(dir string) {
	select {
	case <-ix.quit:
		return
	default:
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		navLogf("read dir err %q err=%v", dir, err)
		return
	}
	ix.watchDir(dir)
	for _, e := range entries {
		select {
		case <-ix.quit:
			return
		default:
		}
		name := e.Name()
		path := filepath.Join(dir, name)
		if e.IsDir() {
			if workspace.Hidden(name) || workspace.Skipped(name) || skippedNav[name] {
				navLogf("skip dir %q", path)
				continue
			}
			ix.walkDir(path)
			continue
		}
		if lang := LangOf(name); lang != "" {
			info, err := e.Info()
			if err != nil {
				navLogf("file info err %q err=%v", path, err)
				continue
			}
			if info.Size() > maxFile {
				navLogf("skip big %q size=%d", path, info.Size())
				continue
			}
			ix.indexFile(path, info)
		}
	}
}

// refresh reindexes one path the watcher reported: an existing file is
// parsed anew when it changed, a directory is walked, a missing path
// drops out of the index.
func (ix *Index) refresh(path string) {
	info, err := os.Stat(path)
	if err != nil {
		ix.removeFile(path)
		return
	}
	if info.IsDir() {
		ix.walk(path)
		return
	}
	if info.Size() > maxFile || LangOf(info.Name()) == "" {
		return
	}
	stamp := stampOf(info)
	ix.mu.RLock()
	old, had := ix.stamps[path]
	ix.mu.RUnlock()
	if had && old == stamp {
		return
	}
	ix.indexFile(path, info)
}

// indexFile parses one file and swaps its definitions into the index.
func (ix *Index) indexFile(path string, info fs.FileInfo) {
	lang := LangOf(info.Name())
	tg := ix.taggers.forLang(lang)
	if tg == nil {
		navLogf("no tagger lang=%s path=%q", lang, path)
		return
	}
	src, err := os.ReadFile(path)
	if err != nil {
		navLogf("read err path=%q err=%v", path, err)
		return
	}
	defs := defsOf(tg, src)
	navLogf("indexed %q lang=%s defs=%d", path, lang, len(defs))
	stamp := stampOf(info)
	if ix.walking.Load() {
		ix.indexed.Add(1)
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.removeFileLocked(path)
	for _, d := range defs {
		ix.words[d.name] = append(ix.words[d.name], Hit{Path: path, Line: d.line, Col: d.col, Kind: d.kind})
	}
	ix.stamps[path] = stamp
}

// removeFile drops a path's definitions from the index.
func (ix *Index) removeFile(path string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.removeFileLocked(path)
}

// removeFileLocked drops a path's definitions; the caller holds mu. A
// file never indexed is already absent, so it costs one map read.
func (ix *Index) removeFileLocked(path string) {
	if _, ok := ix.stamps[path]; !ok {
		return
	}
	for word, hits := range ix.words {
		keep := hits[:0]
		for _, h := range hits {
			if h.Path != path {
				keep = append(keep, h)
			}
		}
		if len(keep) == 0 {
			delete(ix.words, word)
		} else {
			ix.words[word] = keep
		}
	}
	delete(ix.stamps, path)
}

// watchDir adds a directory to the watcher, within the cap.
func (ix *Index) watchDir(path string) {
	if ix.watcher == nil || ix.watched >= maxWatchDirs {
		return
	}
	if err := ix.watcher.Add(path); err == nil {
		ix.watched++
	}
}

// watch gathers the watcher's events and queues them for the worker;
// refresh decides what each means.
func (ix *Index) watch() {
	for {
		select {
		case <-ix.quit:
			return
		case ev, ok := <-ix.watcher.Events:
			if !ok {
				return
			}
			select {
			case ix.dirty <- ev.Name:
			default:
			}
		case <-ix.watcher.Errors:
			return
		}
	}
}

// stampOf reads a file's state.
func stampOf(info fs.FileInfo) fileStamp {
	return fileStamp{size: info.Size(), mod: info.ModTime().UnixNano()}
}
