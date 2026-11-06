package main

import (
	"os"
	"strings"
	"testing"

	"mayoi/internal/settings"
	"mayoi/locales"

	"github.com/egoist/mygo/ui"
)

// A project opens read-only: the keys that would edit it, the typed
// text among them, do nothing, while the keys that move the caret do;
// what writes, a replacement and the commands of the menus, says why
// and stands down. Turning writable on makes the keys work again.
func TestReadOnlyBlocksEdits(t *testing.T) {
	hs, d := editHarness(t, "review.txt", "one\ntwo\nthree")
	hs.a.settings.Prefs.Writable = false
	hs.settle()
	if a := hs.a; a.writable() {
		t.Fatal("a project is writable before its switch says so")
	}
	hs.place(d, 5, 5)

	// The keys of the hand do nothing, and leave nothing to undo.
	hs.key(ui.Cmd, ui.KeyX)
	expectText(t, d, "one\ntwo\nthree")
	hs.key(0, ui.KeyTab)
	expectText(t, d, "one\ntwo\nthree")
	hs.tt.Type("x")
	hs.settle()
	expectText(t, d, "one\ntwo\nthree")
	hs.key(ui.Cmd, ui.KeyZ)
	expectText(t, d, "one\ntwo\nthree")

	// A replacement says the project is read-only, and writes nothing.
	hs.a.replaceAll(d)
	if len(hs.a.notes) == 0 || hs.a.notes[len(hs.a.notes)-1].message != locales.ReadOnlyHint() {
		t.Fatalf("a replacement read-only said %v", hs.a.notes)
	}
	hs.a.notes = hs.a.notes[:0]

	// A command of the menu that writes says so too, and does nothing.
	hs.a.run("edit.cut")
	expectText(t, d, "one\ntwo\nthree")
	if len(hs.a.notes) == 0 || hs.a.notes[len(hs.a.notes)-1].message != locales.ReadOnlyHint() {
		t.Fatalf("the cut command read-only said %v", hs.a.notes)
	}
	hs.a.notes = hs.a.notes[:0]

	// The keys of review still work: Home takes the caret to the line's
	// head, and the finder takes the text.
	hs.key(0, ui.KeyHome)
	expectSel(t, d, 4, 4)
	hs.a.find.query = "two"
	hs.a.search(d)
	if len(hs.a.find.matches) != 1 {
		t.Fatalf("the finder found %d", len(hs.a.find.matches))
	}

	// With the switch on, the keys of the hand work again.
	hs.a.settings.Prefs.Writable = true
	hs.settle()
	hs.key(0, ui.KeyTab)
	expectText(t, d, "one\n    two\nthree")
	hs.key(ui.Cmd, ui.KeyX)
	expectText(t, d, "one\nthree")
}

// The writable switch is the project's own: it writes the folder's
// .mayoi/settings.json, and the folder's file answers for it from then
// on, over the person's.
func TestWritableSwitchWritesTheFolder(t *testing.T) {
	hs := newHarness(t, false)
	a := hs.a
	if a.folderPrefs == nil {
		t.Fatal("no preferences of the folder")
	}
	a.settings.Prefs.Writable = false
	a.folderPrefsChanged()
	a.notes = a.notes[:0]
	if a.writable() {
		t.Fatal("writable before the switch")
	}

	a.toggleWritable()
	if !a.writable() {
		t.Error("the switch left the project read-only")
	}
	data, err := os.ReadFile(settings.FolderPath(hs.root))
	if err != nil || !strings.Contains(string(data), `"writable": true`) {
		t.Fatalf("the folder's file is %s (%v)", data, err)
	}

	a.toggleWritable()
	if a.writable() {
		t.Error("the switch left the project writable")
	}
	if data, err = os.ReadFile(settings.FolderPath(hs.root)); err != nil || !strings.Contains(string(data), `"writable": false`) {
		t.Fatalf("the folder's file is %s (%v)", data, err)
	}

	// The folder's file chooses, as any preference of the folder does:
	// writing it by hand applies to the project.
	os.WriteFile(settings.FolderPath(hs.root), []byte(`{"writable": true}`), 0o644)
	a.folderPrefs.f.Reload()
	if !a.writable() {
		t.Error("the folder's file did not make the project writable")
	}
}

// The tree's making, naming and dropping of files wait for the switch,
// and say so when they are asked while the project is read-only.
func TestReadOnlyBlocksTheTree(t *testing.T) {
	hs := newHarness(t, false)
	a := hs.a
	a.settings.Prefs.Writable = false
	a.folderPrefsChanged()
	a.notes = a.notes[:0]
	dir := hs.path("tree")

	a.askNewEntry(dir, false)
	if a.prompt != nil {
		t.Fatal("a read-only project asked for a new file's name")
	}
	a.notes = a.notes[:0]

	a.askRename(hs.path("tree"))
	if a.prompt != nil {
		t.Fatal("a read-only project asked for a new name")
	}
	a.notes = a.notes[:0]

	a.trash(hs.path("tree"))
	if len(a.notes) == 0 || a.notes[len(a.notes)-1].message != locales.ReadOnlyHint() {
		t.Fatalf("dropping a file read-only said %v", a.notes)
	}
	a.notes = a.notes[:0]
}
