package main

import (
	"fmt"
	"path/filepath"
	"runtime/debug"
	"sync"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"mayoi/internal/bg"
	"mayoi/internal/nav"
)

// The parser grammars and the index push the heap up for the whole
// window's life, and the default collector leaves twice the live memory
// free above it: room an editor does not need to feel quick. Half the
// headroom reads the same in hand and holds far less.
func init() {
	debug.SetGCPercent(50)
}

// The index of definitions behind Ctrl+Click lives here, ours alone:
// upstream never has a reason to touch this file. The index is made when
// a window first shows a folder, and lives for the rest of the window,
// the watcher keeping it with the files on disk.

var (
	navMu    sync.Mutex
	navRoot  string
	navIndex *nav.Index
)

// The hover behind Ctrl: while the keys are held, the word the pointer
// is on underlines and the pointer turns to a hand, so a click reads as
// a jump before it happens. The states live beside their editors, since
// the editor struct is upstream's.

var (
	ideaLastMods ui.Modifiers // the keys held at the last event an editor saw
	ideaHovers   = map[*editor]*ideaHoverState{}
)

type ideaHoverState struct {
	x, y    float32 // where the pointer was when the word was found
	version uint64  // the text the word was found in
	over    bool    // whether the pointer is on the area at all
	word    string  // the word under the pointer, "" when none
	rects   []runeRect
}

// ideaMods remembers the keys of the last event an editor's area took.
func (a *app) ideaMods(mods ui.Modifiers) {
	ideaLastMods = mods
}

// ideaIndex returns the index of the folder, when one was made.
func (a *app) ideaIndex() *nav.Index {
	navMu.Lock()
	defer navMu.Unlock()
	if navIndex == nil || navRoot != a.folder() {
		return nil
	}
	return navIndex
}

// ideaHoverable reports whether the file takes jumps at all, and starts
// the index walking the folder when it does and none runs yet: a code
// file on screen warms it, so a first hover or click finds words already,
// or does once the walk reaches their files.
func (a *app) ideaHoverable(d *editor) bool {
	if d.path == "" || nav.LangOf(filepath.Base(d.path)) == "" {
		return false
	}
	folder := a.folder()
	if folder == "" {
		return false
	}
	navFor(folder)
	return true
}

// ideaHover finds the word under the pointer, when the Ctrl keys are
// held and the index knows where it is declared, and keeps where it
// shows. It runs in the frame that builds the editor.
func (a *app) ideaHover(d *editor, area ui.Element, g geometry, snap ui.TextSnapshot, textX float32) {
	h := ideaHovers[d]
	if h == nil {
		h = &ideaHoverState{}
		ideaHovers[d] = h
	}
	px, py, over := area.PointerPosition()
	same := h.over == over && h.x == px && h.y == py && h.version == snap.Version()
	h.x, h.y, h.over, h.version = px, py, over, snap.Version()
	// Asked every frame, so a code file on screen warms the index even
	// before the keys are held.
	hoverable := a.ideaHoverable(d)
	// The press state plays no part: a click that jumps away can cost
	// this editor its release, and an underline under a drag costs
	// nothing, while a hover blinded by it lasts the tab.
	if !over || ideaLastMods&(ui.Ctrl|ui.Cmd) == 0 {
		h.word, h.rects = "", h.rects[:0]
		return
	}
	if same && (h.word != "" || !hoverable) {
		return // the pointer and the text sit where the last look read them
	}
	h.word, h.rects = "", h.rects[:0]
	if !hoverable {
		return
	}
	line := g.at(py + d.vscroll.Y - editorPadY)
	if line < 0 || line >= snap.LineCount() {
		return
	}
	s, e := snap.LineRange(line)
	if e-s > 2000 {
		return
	}
	text := snap.Slice(s, e)
	// A line that wraps reads as one long row here, so the columns past
	// its first rows land wide of their words; code reads unwrapped.
	at := a.font.columnAt(text, px-textX)
	i0, i1 := at, at
	for i0 > 0 {
		r, n := utf8.DecodeLastRuneInString(text[:i0])
		if !isWordRune(r) {
			break
		}
		i0 -= n
	}
	for i1 < len(text) {
		r, n := utf8.DecodeRuneInString(text[i1:])
		if !isWordRune(r) {
			break
		}
		i1 += n
	}
	if i1 == i0 {
		return
	}
	ix := a.ideaIndex()
	if ix == nil {
		return
	}
	if len(ix.Lookup(text[i0:i1], d.path)) == 0 {
		return
	}
	h.word = text[i0:i1]
	h.rects = append(h.rects, a.runeRectOf(snap, s+i0, s+i1))
}

// ideaCursor reports whether the pointer hovers a jumpable word, so the
// area shows the hand.
func (a *app) ideaCursor(d *editor) bool {
	h := ideaHovers[d]
	return h != nil && h.word != ""
}

// ideaHoverMarks is where the hovered word shows, for its underline.
func (a *app) ideaHoverMarks(d *editor) []runeRect {
	h := ideaHovers[d]
	if h == nil {
		return nil
	}
	return h.rects
}

// ideaIndexStatus keeps the index on the status bar, always: its walk
// with the count so far, the memory it holds once done, or the word for
// a folder it finds nothing to index.
func (a *app) ideaIndexStatus(c *ui.Context, text func(string) ui.Element) {
	folder := a.folder()
	if folder == "" {
		return // no folder, nothing the bar can describe
	}
	ix := navFor(folder)
	var label, tip string
	switch {
	case ix.Walking():
		a.invalidate() // the count moves while the walk runs
		label, tip = fmt.Sprintf("Indexing %d files…", ix.Indexed()), "Indexing the definitions of the project"
	case ix.Indexed() == 0:
		label, tip = "Index unsupported", "The project holds no files the index reads"
	default:
		label, tip = fmt.Sprintf("Index %.1fM", float64(ix.Memory())/(1<<20)), "The definitions index of the project, in memory"
	}
	ui.Row(c.Key("status:idea-index")).Height(statusH()).Padding(0, 6).Gap(5).AlignItems(ui.Center).Tooltip(tip).Children(func() {
		text(label)
	})
}

// columnAt finds how far into s the width x reaches: the byte offset of
// the rune that starts past it, or the end of s. A tab may widen by more
// than one rune; the widths still grow, so a search over the rune offsets
// finds the place in a few widths of the line.
func (f codeFont) columnAt(s string, x float32) int {
	offs := make([]int, 0, utf8.RuneCountInString(s)+1)
	for i := range s {
		offs = append(offs, i)
	}
	offs = append(offs, len(s))
	lo, hi := 0, len(offs)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if f.width(s[:offs[mid]]) <= x {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return offs[lo]
}

// navFor returns the index of a folder, making it on first use.
func navFor(folder string) *nav.Index {
	navMu.Lock()
	defer navMu.Unlock()
	if navIndex == nil || navRoot != folder {
		if navIndex != nil {
			navIndex.Close()
		}
		navRoot, navIndex = folder, nav.NewIndex(folder)
	}
	return navIndex
}

// navWalking reports whether the folder's index is walking it now, for the
// tests to wait on, which the walk's own goroutine is not one of bg's to.
// It makes no index where there is none.
func (a *app) navWalking() bool {
	// A window that has none yet, as a test's app before it opens one,
	// has no folder to index.
	if a.window == nil {
		return false
	}
	folder := a.folder()
	if folder == "" {
		return false
	}
	navMu.Lock()
	defer navMu.Unlock()
	return navIndex != nil && navRoot == folder && navIndex.Walking()
}

// wordAtCaret reads the word the caret is in: its text and where it
// spans, in offsets of the snapshot.
func wordAtCaret(snap ui.TextSnapshot, caret int) (string, int, int) {
	s, e := snap.LineRange(snap.LineAt(caret))
	if e-s > 2000 {
		return "", 0, 0
	}
	runes := []rune(snap.Slice(s, e))
	i, j := caret-s, caret-s
	for i > 0 && isWordRune(runes[i-1]) {
		i--
	}
	for j < len(runes) && isWordRune(runes[j]) {
		j++
	}
	if j-i < 1 || j-i > 80 {
		return "", 0, 0
	}
	return string(runes[i:j]), s + i, s + j
}

// navSpot is where the caret was when a jump left it: the file, the line
// and the column of the line it was on.
type navSpot struct {
	path      string
	line, col int
}

// navHistory is the trail the jumps of navigation leave, Back and
// Forward to walk it again, as IDEA's Navigate keeps it.
type navHistory struct {
	back, fwd []navSpot
}

// navSpotOf is the spot of the caret of the editor shown now, false for
// none: no editor, or a new file without a path.
func (a *app) navSpotOf() (navSpot, bool) {
	d := a.activeEditor()
	if d == nil || d.path == "" {
		return navSpot{}, false
	}
	snap := d.buf.Snapshot()
	at := min(d.sel[1], snap.Len())
	line := snap.LineAt(at)
	s, _ := snap.LineRange(line)
	return navSpot{d.path, line, at - s}, true
}

// navJump notes where the caret is as a jump of navigation starts, which
// Back returns to, and takes Forward away: the next jump is the way on.
func (a *app) navJump() {
	if spot, ok := a.navSpotOf(); ok {
		a.navJumped(spot)
	}
}

// navJumped notes spot, which the caller took of the caret before it
// moved. One the same as the last noted stays out, so that jumps in
// place, and returning to a spot, do not fill the trail.
func (a *app) navJumped(spot navSpot) {
	n := &a.nav
	if len(n.back) > 0 && n.back[len(n.back)-1] == spot {
		return
	}
	n.back = append(n.back, spot)
	n.fwd = n.fwd[:0]
}

// navGo returns the caret to where Back or Forward takes it: the last
// spot of the trail it walks, leaving where the caret is for the other
// to keep, as IDEA's Navigate › Back/Forward does. Nothing when that
// trail has no spot to return to.
func (a *app) navGo(fwd bool) {
	n := &a.nav
	from := n.fwd
	if !fwd {
		from = n.back
	}
	if len(from) == 0 {
		return
	}
	spot := from[len(from)-1]
	from = from[:len(from)-1]
	if now, ok := a.navSpotOf(); ok && now != spot {
		if fwd {
			n.back = append(n.back, now)
		} else {
			n.fwd = append(n.fwd, now)
		}
	}
	if fwd {
		n.fwd = from
	} else {
		n.back = from
	}
	a.openFileAt(spot.path, spot.line, true)
	if d := a.activeEditor(); d != nil && d.path == spot.path && spot.col > 0 {
		snap := d.buf.Snapshot()
		line := min(max(spot.line, 0), snap.LineCount()-1)
		s, e := snap.LineRange(line)
		at := s + min(spot.col, e-s)
		d.selectRange(at, at, true)
	}
}

// navBack returns the caret to where the last jump of navigation left
// it, and navForward to where going back took it from.
func (a *app) navBack() { a.navGo(false) }

func (a *app) navForward() { a.navGo(true) }

// ideaGoToDefinition jumps to the declaration of the word the caret is
// in, as a Ctrl+Click on one asks. The best ranked declaration wins, and
// the index walks the folder in the background, so a click in a fresh
// project may find nothing until its walk reaches the file.
func (a *app) ideaGoToDefinition(d *editor) {
	if isMarkdown(d.document) {
		return // a Cmd-click there follows wiki links instead
	}
	path := d.path
	if path == "" || nav.LangOf(filepath.Base(path)) == "" {
		return
	}
	folder := a.folder()
	if folder == "" {
		return
	}
	snap := d.buf.Snapshot()
	word, _, _ := wordAtCaret(snap, min(d.sel[1], snap.Len()))
	if word == "" {
		return
	}
	from, _ := a.navSpotOf()
	ix := navFor(folder)
	// Finding it reads the index, away from the UI thread.
	bg.Go(func() {
		defer recoverCrash()
		hits := ix.Lookup(word, path)
		a.post(func() {
			if len(hits) > 0 {
				a.ideaOpenDef(hits[0].Path, hits[0].Line, hits[0].Col, word, from)
			}
		})
	})
}

// ideaOpenDef shows a file with its caret on the name of a definition,
// noting from, where the caret was when the jump asked for it, for Back.
func (a *app) ideaOpenDef(path string, line, col int, name string, from navSpot) {
	a.navJumped(from)
	a.openFileAt(path, line, true)
	d := a.activeEditor()
	if d == nil || d.path != path {
		return
	}
	snap := d.buf.Snapshot()
	line = min(max(line, 0), snap.LineCount()-1)
	s, e := snap.LineRange(line)
	runes := []rune(snap.Slice(s, e))
	if col < 0 || col >= len(runes) {
		return
	}
	// The file may have changed since the index saw it; then the word
	// where the name was still beats the plain line openFileAt chose.
	end := col + utf8.RuneCountInString(name)
	if end > len(runes) || string(runes[col:end]) != name {
		_, s2, e2 := wordAtCaret(snap, s+col)
		if s2 != e2 {
			d.selectRange(s2, e2, true)
		}
		return
	}
	d.selectRange(s+col, s+end, true)
	d.lightLanding()
}
