package main

import (
	"os"
	"testing"
)

// Back and Forward return the caret through the trail the jumps of
// navigation leave: where a jump of Go to File left, with the column it
// was at, and a new jump takes Forward away.
func TestNavBackForward(t *testing.T) {
	hs := newHarness(t, false)
	a := hs.a
	aPath, bPath := hs.path("a.go"), hs.path("b.go")
	os.WriteFile(aPath, []byte("one\ntwo\nthree\n"), 0o644)
	os.WriteFile(bPath, []byte("alpha\nbeta\ngamma\n"), 0o644)
	a.openFile(aPath, true)
	hs.settle()
	d := a.activeEditor()
	hs.place(d, 5, 5) // on the w of two
	// Nothing to go back to yet: Back stays put.
	a.run("go.back")
	hs.settle()
	if d := a.activeEditor(); d.path != aPath {
		t.Fatal("Back moved with no trail")
	}
	// A jump to another file notes where the caret was.
	a.navJump()
	a.openFileAt(bPath, 2, true)
	hs.settle()
	if d := a.activeEditor(); d.path != bPath {
		t.Fatal("b.go did not open")
	}
	a.run("go.back")
	hs.settle()
	if d := a.activeEditor(); d.path != aPath || d.sel[0] != 5 {
		t.Fatalf("Back went to %q at %d", d.path, d.sel[0])
	}
	// Forward returns, and a new jump takes it away.
	a.run("go.forward")
	hs.settle()
	if d := a.activeEditor(); d.path != bPath {
		t.Fatalf("Forward went to %q", d.path)
	}
	a.navJump()
	a.openFileAt(aPath, 0, true)
	hs.settle()
	if len(a.nav.fwd) != 0 {
		t.Error("a new jump kept Forward")
	}
	// Back through the two spots of the trail, then Forward back again.
	a.run("go.back")
	hs.settle()
	if d := a.activeEditor(); d.path != bPath {
		t.Fatalf("the second Back went to %q", d.path)
	}
	a.run("go.forward")
	hs.settle()
	if d := a.activeEditor(); d.path != aPath || d.sel[0] != 0 {
		t.Fatalf("the second Forward went to %q at %d", d.path, d.sel[0])
	}
}
