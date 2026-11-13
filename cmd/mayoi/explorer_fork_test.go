package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It holds the tests of the fork's explorer changes
// that upstream has none of.

import (
	"os"
	"path/filepath"
	"testing"
)

// A js beside a ts of the same name folds under it, and shows when the
// ts's row opens, as when the js is revealed.
func TestExplorerNestsJsUnderTs(t *testing.T) {
	hs := newHarness(t, true)
	a, tt := hs.a, hs.tt
	for _, name := range []string{"src/demo.ts", "src/demo.js", "src/only.js", "solo.js"} {
		path := hs.path(name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("export {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a.tree.Refresh()
	hs.until("the folder", func() bool { return tt.HasText("src") })
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	hs.until("the ts file", func() bool { return tt.HasText("demo.ts") })
	if tt.HasText("demo.js") {
		t.Fatalf("the js beside its ts showed: %q", tt.Texts())
	}
	if !tt.HasText("only.js") || !tt.HasText("solo.js") {
		t.Fatalf("a js without a ts of its name was hidden: %q", tt.Texts())
	}
	// Opening the js reveals it under its ts.
	a.revealInTree(hs.path("src/demo.js"))
	hs.until("the nested js", func() bool { return explorerDepth(a, hs.path("src/demo.js")) == 2 })
	if explorerDepth(a, hs.path("src/demo.ts")) != 1 {
		t.Fatalf("the ts at depth %d", explorerDepth(a, hs.path("src/demo.ts")))
	}
}
