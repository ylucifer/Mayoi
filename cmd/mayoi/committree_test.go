package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mayoi/locales"
)

// showTree spells the rows of a tree of files, a folder's name ending in
// a slash, each indented by its depth.
func showTree(rows []treeRow) string {
	var out []string
	for _, r := range rows {
		s := strings.Repeat(" ", r.depth)
		if r.dir != "" {
			s += r.name + "/"
		} else {
			s += filepath.Base(r.e.Path)
		}
		out = append(out, s)
	}
	return strings.Join(out, "|")
}

// The tab of a commit hides the panel of its files at first; shown, it
// lists them beside the diff, in a tree of their folders: a click on one
// scrolls the diff to it, a folder closes, and the panel hides again.
func TestCommitFilesPanel(t *testing.T) {
	hs := newHarness(t, true)
	hs.gitRepo()
	a, tt := hs.a, hs.tt
	a.settings.ScmTree = true
	a.window.SidebarClosed = true // the Explorer's folders are named as the panel's
	a.showCommit(a.git.history[0], true)
	hs.settleGit()
	hs.settle()
	v := a.activeTab().diff
	if v == nil || len(v.files) == 0 {
		t.Fatalf("no files in the commit's tab")
	}
	if a.window.CommitFilesOpen || tt.HasText("Hide Files") {
		t.Fatalf("the panel shows at first")
	}
	a.run("git.toggleCommitFiles")
	hs.settle()
	rows := v.tree.rows
	var trees []treeRow
	for _, r := range rows {
		trees = append(trees, r.treeRow)
	}
	if got, want := showTree(trees), "internal/| a/|  a.go| b/|  b.ts|web/| index.html| style.css|.gitignore|README.md|go.mod|main.go"; got != want {
		t.Fatalf("rows\n%s, want\n%s", got, want)
	}
	if !tt.HasText("Files") {
		t.Errorf("no panel: %q", tt.Texts())
	}
	hs.shot("commit-files-panel")
	// A file clicked is the one the diff shows at its top.
	if err := tt.Click("style.css"); err != nil {
		t.Fatal(err)
	}
	hs.settle()
	k := slices.IndexFunc(v.files, func(f *diffFile) bool { return filepath.Base(f.path) == "style.css" })
	if k < 0 || v.cursor != v.heads[k] {
		t.Errorf("cursor %d, not the header %v of style.css", v.cursor, v.heads)
	}
	if v.tree.top != v.files[k] {
		t.Errorf("the file at the top is not style.css")
	}
	// A folder closed hides its files.
	if err := tt.Click("internal"); err != nil {
		t.Fatal(err)
	}
	hs.settle()
	if got, want := len(v.tree.rows), len(rows)-4; got != want {
		t.Errorf("%d rows with internal closed, want %d", got, want)
	}
	// Hidden, the diff takes the tab; shown, the panel is back.
	a.run("git.toggleCommitFiles")
	hs.settle()
	if a.window.CommitFilesOpen || tt.HasText("Hide Files") {
		t.Errorf("the panel did not hide")
	}
	a.run("git.toggleCommitFiles")
	hs.settle()
	if !a.window.CommitFilesOpen || !tt.HasText("Hide Files") {
		t.Errorf("the panel did not show again")
	}
	// As a list, the files go by path.
	a.settings.ScmTree = false
	hs.settle()
	if got := len(v.tree.rows); got != len(v.files) {
		t.Errorf("%d rows as a list, want %d", got, len(v.files))
	}
}

// A commit chosen in the history's tab lists the files it changed in the
// pane below it, and a click on one opens the commit's changes of that
// file in a tab of its own.
func TestCommitFilesInHistory(t *testing.T) {
	hs := newHarness(t, true)
	git := hs.gitRepo()
	a, tt := hs.a, hs.tt
	a.settings.ScmTree = true
	os.WriteFile(hs.path("internal/a/a.go"), []byte("package a\n\nconst Answer = 43\n"), 0o644)
	os.WriteFile(hs.path("notes.txt"), []byte("notes\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "second")
	a.window.ScmTab = "history"
	a.run("view.scm")
	hs.settleGit()
	hs.settle()
	ctx := a.repository()
	cm := a.git.history[0]
	if err := tt.Click(cm.Subject); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		hs.settle()
		if r := ctx.scm.commitFiles[cm.Hash]; r != nil && !r.loading {
			break
		}
	}
	if ctx.scm.commit != cm.Hash {
		t.Fatalf("the commit chosen is %q, want %s", ctx.scm.commit, cm.Hash)
	}
	var got []string
	for _, r := range ctx.commitFileRows(nil, &cm, -1) {
		s := strings.Repeat(" ", r.depth)
		switch {
		case r.note != "":
			s += "(" + r.note + ")"
		case r.dir != "":
			s += r.name + "/"
		default:
			s += filepath.Base(r.e.Path)
		}
		got = append(got, s)
	}
	if want := "internal/a/| a.go|notes.txt"; strings.Join(got, "|") != want {
		t.Fatalf("rows under the commit %q, want %q", got, want)
	}
	hs.shot("commit-files-history")
	if err := tt.Click("notes.txt"); err != nil {
		t.Fatal(err)
	}
	hs.settle()
	hs.settle()
	v := a.columnTabDiff()
	if v == nil || v.commit == nil || v.commit.hash != cm.Hash || v.only == nil || v.only.path != hs.path("notes.txt") {
		t.Fatalf("the commit's changes of notes.txt do not show in a tab of their own")
	}
	if len(v.files) != 1 || v.files[0].path != hs.path("notes.txt") {
		t.Errorf("%d files in the tab, want notes.txt alone", len(v.files))
	}
}

// The tabs switch: the changes show at first, a click on History shows
// the commits of the branch, and a click on Changes goes back.
func TestScmTabsSwitch(t *testing.T) {
	hs := newHarness(t, true)
	git := hs.gitRepo()
	a, tt := hs.a, hs.tt
	if err := os.WriteFile(hs.path("main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "second")
	os.WriteFile(hs.path("main.go"), []byte("package main // changed\n"), 0o644)
	a.run("view.scm")
	hs.settleGit()
	hs.settle()
	if a.window.ScmTab == "history" {
		t.Fatal("the changes tab is not the default")
	}
	if !tt.HasText("CHANGED") {
		t.Fatalf("no changes at first: %q", tt.Texts())
	}
	if err := tt.Click(locales.ScmTabHistory()); err != nil {
		t.Fatal(err)
	}
	hs.settle()
	if a.window.ScmTab != "history" {
		t.Fatal("the history tab did not switch")
	}
	if !tt.HasText("second") {
		t.Fatalf("no commits in the history tab: %q", tt.Texts())
	}
	if err := tt.Click(locales.ScmTabChanges()); err != nil {
		t.Fatal(err)
	}
	hs.settle()
	if a.window.ScmTab == "history" || !tt.HasText("CHANGED") {
		t.Fatal("the changes tab did not come back")
	}
}

// columnTabDiff is the diff the column of the files shows, nil for none.
func (a *app) columnTabDiff() *diffView {
	if t := a.fileColumn().tab(); t != nil {
		return t.diff
	}
	return nil
}
