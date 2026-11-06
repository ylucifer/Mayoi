package nav

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLangOf(t *testing.T) {
	cases := map[string]string{
		"main.go":       "go",
		"a.MIN.go":      "go",
		"app.tsx":       "tsx",
		"lib.mjs":       "javascript",
		"Prime.cs":      "c_sharp",
		"run.ps1":       "powershell",
		"note.md":       "",
		"data.json":     "",
		"Makefile":      "",
		"no-ext":        "",
		"dir.go/name":   "",
		"src/add.py":    "python",
		"schema.sql":    "sql",
		"a.h":           "c",
		"a.hpp":         "cpp",
		"a.d":           "d",
		"server.exs":    "elixir",
	}
	for name, want := range cases {
		if got := LangOf(name); got != want {
			t.Errorf("LangOf(%q) = %q, want %q", name, got, want)
		}
	}
}

// defsGoOf tags a Go source in one go, for the tests below.
func defsGoOf(t *testing.T, src string) []def {
	t.Helper()
	tg := (&taggers{}).forLang("go")
	if tg == nil {
		t.Fatal("no Go tagger")
	}
	return defsOf(tg, []byte(src))
}

func TestDefsOfFindsDeclarations(t *testing.T) {
	defs := defsGoOf(t, "package p\n\ntype T struct{}\n\nfunc (x *T) Do() {}\n\nfunc Add(n int) int { return n }\n")
	var have []string
	for _, d := range defs {
		have = append(have, d.kind+":"+d.name)
	}
	want := []string{"struct:T", "method:Do", "function:Add"}
	if len(have) != len(want) {
		t.Fatalf("defs = %v, want %v", have, want)
	}
	for i := range want {
		if have[i] != want[i] {
			t.Fatalf("defs = %v, want %v", have, want)
		}
	}
	if defs[2].line != 6 {
		t.Errorf("Add on row %d, want 6", defs[2].line)
	}
	if defs[2].col != 5 {
		t.Errorf("Add at col %d, want 5", defs[2].col)
	}
}

func TestDefsOfGoVariables(t *testing.T) {
	defs := defsGoOf(t, "package p\n\nvar G = 1\nconst C = 2\ntype S struct{ Field int }\n\nfunc F() {\n\tx := G + C\n\t_ = x\n}\n")
	var have []string
	for _, d := range defs {
		have = append(have, d.kind+":"+d.name)
	}
	want := []string{"variable:G", "constant:C", "struct:S", "field:Field", "function:F", "variable:x"}
	if len(have) != len(want) {
		t.Fatalf("defs = %v, want %v", have, want)
	}
	for i := range want {
		if have[i] != want[i] {
			t.Fatalf("defs = %v, want %v", have, want)
		}
	}
}

func TestDefsOfConvertsByteColumnsToRunes(t *testing.T) {
	// The method name sits behind a receiver with CJK text: "func (中) 名"
	// has 11 bytes but 9 runes before 名 within its line.
	defs := defsGoOf(t, "package p\n\nfunc (中) 名() {}\n")
	if len(defs) == 0 {
		t.Fatal("no defs")
	}
	d := defs[0]
	if d.name != "名" {
		t.Fatalf("name %q, want 名", d.name)
	}
	if d.col != 9 {
		t.Errorf("col %d, want 9 runes (byte column 11)", d.col)
	}
}

func TestDefsOfKeepsLastRow(t *testing.T) {
	defs := defsGoOf(t, "package p\n\nfunc end() {}")
	if len(defs) != 1 || defs[0].name != "end" || defs[0].line != 2 {
		t.Fatalf("defs = %+v, want end on row 2", defs)
	}
}

func TestDefsOfD(t *testing.T) {
	tg := (&taggers{}).forLang("d")
	if tg == nil {
		t.Fatal("no D tagger")
	}
	defs := defsOf(tg, []byte("module app.util;\n\nint add(int a) { return a; }\n\nclass Widget { void draw() {} }\n"))
	var have []string
	for _, d := range defs {
		have = append(have, d.kind+":"+d.name)
	}
	want := []string{"function:add", "class:Widget", "function:draw"}
	if len(have) != len(want) {
		t.Fatalf("defs = %v, want %v", have, want)
	}
	for i := range want {
		if have[i] != want[i] {
			t.Fatalf("defs = %v, want %v", have, want)
		}
	}
}

// newIndexOver builds an index over a tree of files, walked in line.
func newIndexOver(t *testing.T, files map[string]string) (*Index, string) {
	t.Helper()
	root := t.TempDir()
	for rel, src := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ix := &Index{root: root, words: map[string][]Hit{}, stamps: map[string]fileStamp{}}
	ix.walk(ix.root)
	return ix, root
}

func TestLookupRanksNearFilesFirst(t *testing.T) {
	ix, root := newIndexOver(t, map[string]string{
		"a/lib.go":         "package a\n\nfunc Helper() {}\n",
		"a/main.go":        "package a\n\nfunc main() { Helper() }\n",
		"b/helper_test.go": "package b\n\nfunc Helper() {}\n",
		"deep/nest/x.go":   "package x\n\nfunc Helper() {}\n",
	})
	from := filepath.Join(root, "a", "main.go")
	hits := ix.Lookup("Helper", from)
	if len(hits) == 0 {
		t.Fatal("no hits")
	}
	if hits[0].Path != filepath.Join(root, "a", "lib.go") {
		t.Errorf("best = %s, want a/lib.go", hits[0].Path)
	}
	// The test file of the sibling package beats a nested directory
	// far away, and both lose to the same directory.
	want := []string{filepath.Join(root, "a", "lib.go"), filepath.Join(root, "b", "helper_test.go"), filepath.Join(root, "deep", "nest", "x.go")}
	if len(hits) != len(want) {
		t.Fatalf("%d hits, want %d", len(hits), len(want))
	}
	for i := range want {
		if hits[i].Path != want[i] {
			t.Errorf("hit %d = %s, want %s", i, hits[i].Path, want[i])
		}
	}
	for _, h := range hits {
		if h.Line != 2 || h.Col != 5 {
			t.Errorf("hit %s at %d:%d, want 2:5", h.Path, h.Line, h.Col)
		}
	}
}

func TestLookupMissesUnknownWords(t *testing.T) {
	ix, root := newIndexOver(t, map[string]string{
		"a.go": "package a\n\nfunc Known() {}\n",
	})
	if hits := ix.Lookup("Known", filepath.Join(root, "a.go")); len(hits) != 1 {
		t.Errorf("Known = %d hits, want 1", len(hits))
	}
	if hits := ix.Lookup("Unknown", filepath.Join(root, "a.go")); len(hits) != 0 {
		t.Errorf("Unknown = %d hits, want 0", len(hits))
	}
}

func TestLookupPrefersTypeScriptOverJavaScript(t *testing.T) {
	ix, root := newIndexOver(t, map[string]string{
		"a/lib.js":  "function same() {}\n",
		"b/same.ts": "function same() {}\n",
	})
	from := filepath.Join(root, "a", "other.js")
	hits := ix.Lookup("same", from)
	if len(hits) != 2 {
		t.Fatalf("%d hits, want 2", len(hits))
	}
	if hits[0].Path != filepath.Join(root, "b", "same.ts") {
		t.Errorf("best = %s, want b/same.ts", hits[0].Path)
	}
}

func TestRefreshTracksChanges(t *testing.T) {
	ix, root := newIndexOver(t, map[string]string{
		"a.go": "package a\n\nfunc Gone() {}\nfunc Stay() {}\n",
	})
	from := filepath.Join(root, "a.go")

	p := filepath.Join(root, "a.go")
	if err := os.WriteFile(p, []byte("package a\n\nfunc New() {}\nfunc Stay() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(p); err != nil {
		t.Fatal(err)
	} else {
		ix.refresh(p)
		_ = info
	}
	if hits := ix.Lookup("Gone", from); len(hits) != 0 {
		t.Errorf("Gone = %d hits, want 0", len(hits))
	}
	if hits := ix.Lookup("New", from); len(hits) != 1 {
		t.Errorf("New = %d hits, want 1", len(hits))
	}

	// A file the index dropped no longer answers, and one never
	// indexed costs nothing to remove.
	ix.removeFile(p)
	ix.removeFile(filepath.Join(root, "never.go"))
	if hits := ix.Lookup("Stay", from); len(hits) != 0 {
		t.Errorf("Stay = %d hits, want 0", len(hits))
	}
}

func TestLookupCapsHits(t *testing.T) {
	files := map[string]string{}
	for i := range maxHits + 4 {
		files[filepath.Join("d", string(rune('a'+i))+".go")] = "package d\n\nfunc Same() {}\n"
	}
	ix, root := newIndexOver(t, files)
	hits := ix.Lookup("Same", filepath.Join(root, "d", "a.go"))
	if len(hits) != maxHits {
		t.Errorf("%d hits, want %d", len(hits), maxHits)
	}
}

func TestMemoryCountsTheWords(t *testing.T) {
	ix, _ := newIndexOver(t, map[string]string{
		"a.go": "package a\n\nfunc Known() {}\n",
	})
	if m := ix.Memory(); m <= 0 {
		t.Errorf("Memory = %d, want the words' worth", m)
	}
}
