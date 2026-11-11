package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mayoi/internal/git"
	"mayoi/internal/settings"
)

func scmSelectionFixture(t *testing.T, tree bool) *harness {
	t.Helper()
	hs := newHarness(t, true)
	hs.gitRepo()
	for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		if err := os.WriteFile(hs.path(name), []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hs.a.settings.ScmTree = tree
	hs.a.run("view.scm")
	hs.settleGit()
	return hs
}

// changesState is the state of the changes tab, whose rows the files and
// their selection live in.
func changesState(a *app) *gitContext {
	return a.repository().changesContext()
}

func expectScmSelection(t *testing.T, hs *harness, names ...string) {
	t.Helper()
	ctx := changesState(hs.a)
	var got, want []string
	for _, r := range ctx.scmRows() {
		if r.file() && ctx.scm.selection.Has(r.key) {
			got = append(got, r.e.Path)
		}
	}
	for _, name := range names {
		want = append(want, hs.path(name))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("selected %v, want %v", got, want)
	}
}

// The changes are one group of files: every file that differs from HEAD,
// whatever the index holds of it, above those Git does not track. A range
// chosen by click and keyboard stays within the files, and a plain click
// opens the file's diff, whose keyboard the list takes back with a click
// that keeps the choice.
func TestScmRangeSelection(t *testing.T) {
	for _, tree := range []bool{false, true} {
		name := "list"
		if tree {
			name = "tree"
		}
		t.Run(name, func(t *testing.T) {
			hs := scmSelectionFixture(t, tree)
			if err := hs.tt.Click("d.txt"); err != nil {
				t.Fatal(err)
			}
			hs.settle()
			hs.tt.ClickWith(ui.Shift, "b.txt")
			hs.settle()
			expectScmSelection(t, hs, "b.txt", "c.txt", "d.txt")
			// Moving back towards the anchor shrinks the range.
			hs.key(ui.Shift, ui.KeyDown)
			expectScmSelection(t, hs, "c.txt", "d.txt")
			hs.key(ui.Shift, ui.KeyUp)
			expectScmSelection(t, hs, "b.txt", "c.txt", "d.txt")
			hs.shot("scm-range-" + name)
			// A plain click chooses its row alone and anchors the range
			// there; the arrows move the choice through the files.
			hs.tt.Click("a.txt")
			hs.settle()
			expectScmSelection(t, hs, "a.txt")
			hs.tt.ClickWith(ui.Shift, "a.txt")
			hs.settle()
			hs.key(0, ui.KeyDown)
			expectScmSelection(t, hs, "b.txt")
			hs.key(ui.Shift, ui.KeyDown)
			expectScmSelection(t, hs, "b.txt", "c.txt")
			hs.key(ui.Shift, ui.KeyHome)
			expectScmSelection(t, hs, "a.txt", "b.txt")
			hs.command("selectAll")
			expectScmSelection(t, hs, "a.txt", "b.txt", "c.txt", "d.txt")
		})
	}
}

func TestScmToggleSelection(t *testing.T) {
	hs := scmSelectionFixture(t, false)
	hs.tt.Click("b.txt")
	hs.settle()
	hs.tt.ClickWith(ui.Cmd, "d.txt")
	hs.settle()
	expectScmSelection(t, hs, "b.txt", "d.txt")
	hs.tt.ClickWith(ui.Cmd, "d.txt")
	hs.settle()
	expectScmSelection(t, hs, "b.txt")
}

func TestScmSelectionGroupsAndCollapsedFolders(t *testing.T) {
	root := t.TempDir()
	a := &app{settings: settings.Default()}
	a.settings.ScmTree = true
	a.git.repo = &git.Repo{Root: root}
	a.git.status = &git.Status{Entries: []git.Entry{
		{Path: filepath.Join(root, "dir", "both.txt"), X: 'M', Y: 'M'},
		{Path: filepath.Join(root, "dir", "new.txt"), X: '?', Y: '?'},
	}}
	// The review lists each file once: a file staged and not as one, in
	// the group of the changed, below those Git does not track.
	ctx := a.rootRepository().changesContext()
	var rows []scmRow
	for _, r := range ctx.scmRows() {
		if r.file() {
			ctx.scm.selection.Add(r.key)
			rows = append(rows, r)
		}
	}
	if len(rows) != 2 {
		t.Fatalf("%d files listed, want each once: %+v", len(rows), rows)
	}
	if rows[0].group != groupChanged || rows[1].group != groupNew {
		t.Fatalf("groups %v and %v, want changed then new", rows[0].group, rows[1].group)
	}
	for _, r := range ctx.scmRows() {
		if r.dir != "" {
			ctx.toggleDir(r)
		}
	}
	ctx.scmRows()
	if ctx.scm.selection.Len() != 0 {
		t.Fatal("collapsed files remain selected")
	}
}

func TestScmCommitSelectionAndCopy(t *testing.T) {
	hs := newHarness(t, true)
	run := hs.gitRepo()
	for _, msg := range []string{"second", "third", "fourth"} {
		if err := os.WriteFile(hs.path(msg+".txt"), []byte(msg+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", ".")
		run("commit", "-qm", msg)
	}
	if err := os.WriteFile(hs.path("loose.txt"), []byte("loose\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, tt := hs.a, hs.tt
	a.run("view.scm")
	hs.settleGit()
	h := a.git.history
	short := func(subjects ...string) string {
		var hashes []string
		for _, s := range subjects {
			for _, cm := range h {
				if cm.Subject == s {
					hashes = append(hashes, cm.Short())
				}
			}
		}
		return strings.Join(hashes, "\n")
	}
	chosen := func() string {
		var subjects []string
		for _, r := range a.scmRows() {
			if r.commit != nil && a.scm.selection.Has(r.key) {
				subjects = append(subjects, r.commit.Subject)
			}
		}
		return strings.Join(subjects, ",")
	}
	// A file of the changes and a commit of the history are chosen apart,
	// in their own lists.
	loose, ok := tt.Find("loose.txt")
	if !ok {
		t.Fatalf("missing loose.txt")
	}
	tt.ClickAtWith(0, loose.X+loose.W/2, loose.Y+loose.H/2)
	hs.settle()
	expectScmSelection(t, hs, "loose.txt")
	// The rows are found before a choice puts their subjects in the pane
	// below, where their texts would find the header's too. The files
	// pane keeps the height a ratio sets, so the commits stay where they
	// were found however its content changes.
	a.window.ScmTab = "history"
	a.window.ScmHistoryRatio = 0.4
	hs.settle()
	at := map[string]ui.Rect{}
	for _, name := range []string{"fourth", "third", "second"} {
		b, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		at[name] = b
	}
	click := func(mods ui.Modifiers, name string) {
		b := at[name]
		tt.ClickAtWith(mods, b.X+b.W/2, b.Y+b.H/2)
		hs.settle()
	}
	click(0, "fourth")
	if got := chosen(); got != "fourth" {
		t.Fatalf("a click chose %q", got)
	}
	expectScmSelection(t, hs, "loose.txt")
	hs.command("copy")
	if got := tt.Clipboard(); got != short("fourth") {
		t.Fatalf("copied after a click %q", got)
	}
	click(ui.Cmd, "second")
	if got := chosen(); got != "fourth,second" {
		t.Fatalf("Cmd-click chose %q", got)
	}
	hs.command("copy")
	if got := tt.Clipboard(); got != short("fourth", "second") {
		t.Fatalf("copied %q", got)
	}
	click(ui.Cmd, "second")
	if got := chosen(); got != "fourth" {
		t.Fatalf("Cmd-click again chose %q", got)
	}
	click(0, "fourth")
	click(ui.Shift, "second")
	if got := chosen(); got != "fourth,third,second" {
		t.Fatalf("Shift-click chose %q", got)
	}
	hs.key(ui.Shift, ui.KeyDown)
	if got := chosen(); got != "fourth,third,second,first" {
		t.Fatalf("Shift+Down chose %q", got)
	}
	hs.command("copy")
	if got := tt.Clipboard(); got != short("fourth", "third", "second", "first") {
		t.Fatalf("copied range %q", got)
	}
	click(0, "third")
	hs.command("selectAll")
	if got := chosen(); got != "fourth,third,second,first" {
		t.Fatalf("Select All chose %q", got)
	}
}
