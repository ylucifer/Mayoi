package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It holds the tests of the IDEA look that upstream
// has none of: the review's rows and tabs, the themes and the shortcuts
// it gives.

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"mayoi/internal/settings"
	"mayoi/locales"
)

// ideaSkipsReview guards the tests of upstream's source control: its
// panels of branches and remotes, its commit box, and the header that
// shows the remote's actions. The IDEA look has none of them: its review
// reads the changes and the history of the branch in two tabs, and moves
// nothing. The tests run as upstream has them while the look is off.
func ideaSkipsReview(t *testing.T) {
	t.Helper()
	if ideaLayout {
		t.Skip("the IDEA look's source control has no panels, no commit box and no remote actions")
	}
}

// ideaSkipsKeys guards the tests of VS Code's keys on Windows and Linux:
// the IDEA look takes IDEA's Windows keymap instead, where quick open is
// Ctrl+Shift+N and replace Ctrl+R. They run as upstream has them while
// the look is off.
func ideaSkipsKeys(t *testing.T) {
	t.Helper()
	if ideaLayout {
		t.Skip("the IDEA look takes IDEA's Windows keymap, not VS Code's")
	}
}

// ideaSkipsLook guards the tests of upstream's chrome that the IDEA look
// shapes otherwise: the welcome page, which lists the recent folders and
// nothing else, the command center, which is a search box, and the
// stripes, which hold the window's edges. They run as upstream has them
// while the look is off.
func ideaSkipsLook(t *testing.T) {
	t.Helper()
	if ideaLayout {
		t.Skip("the IDEA look shapes the chrome its own way")
	}
}

// TestIdeaScmRowsAreTheReview: the review's changes are two groups, those
// changed and those Git does not track, every changed file once, and its
// history is the commits of the branch.
func TestIdeaScmRowsAreTheReview(t *testing.T) {
	if !ideaLayout {
		t.Skip("the review is the IDEA look's")
	}
	hs := newHarness(t, true)
	git := hs.gitRepo()
	// One tracked file changed, and one Git does not track.
	os.WriteFile(hs.path("main.go"), []byte("package main\n\n// changed\n"), 0o644)
	os.WriteFile(hs.path("new.txt"), []byte("new\n"), 0o644)
	hs.settleGit()
	ctx := hs.a.repository().changesContext()
	rows := ctx.scmRows()
	var changed, untracked int
	for _, r := range rows {
		if !r.header && r.dir == "" {
			switch r.group {
			case groupChanged:
				changed++
			case groupNew:
				untracked++
			}
		}
	}
	if changed != 1 || untracked != 1 {
		t.Fatalf("the review groups %d changed and %d untracked, want 1 and 1", changed, untracked)
	}
	// Nothing is staged in the review: no staged or conflicted group.
	for _, r := range rows {
		if r.group == groupStaged || r.group == groupMerge {
			t.Fatalf("the review has a %s row", groupName(r.group))
		}
	}
	// The history is the commits of the branch.
	history := hs.a.repository()
	history.scm.section = scmHistory
	hrows := history.scmRows()
	if len(hrows) == 0 || hrows[0].commit == nil {
		t.Fatalf("the history shows no commit: %v", hrows)
	}
	if got := git("log", "--oneline"); len(got) == 0 {
		t.Fatal("no commit in the repository")
	}
}

// TestIdeaFilesFollowTheActiveTab: the review's file lists mark the file
// the window diffs, so switching tabs moves the mark with the tab: the
// changes list marks its row, and the history's files pane chooses it.
func TestIdeaFilesFollowTheActiveTab(t *testing.T) {
	if !ideaLayout {
		t.Skip("the review is the IDEA look's")
	}
	hs := newHarness(t, true)
	git := hs.gitRepo()
	a := hs.a
	os.WriteFile(hs.path("a.txt"), []byte("one\n"), 0o644)
	os.WriteFile(hs.path("b.txt"), []byte("two\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "two files")
	os.WriteFile(hs.path("a.txt"), []byte("one\ntwo\n"), 0o644)
	os.WriteFile(hs.path("b.txt"), []byte("two\nthree\n"), 0o644)
	hs.settleGit()
	// The history tab, with the head commit chosen, whose files the pane
	// below it lists.
	a.run("view.scm")
	ctx := a.repository()
	a.window.ScmTab = "history"
	ctx.scm.section = scmHistory
	rows := ctx.scmRows()
	cm := ctx.git.history[0]
	chosen := false
	for i, r := range rows {
		if r.commit != nil && r.commit.Hash == cm.Hash {
			ctx.scm.row = i
			chosen = true
			break
		}
	}
	if !chosen {
		t.Fatal("the history has no row of the head commit")
	}
	// The pane's files read in the background; wait for them to show.
	waitFiles := func() []scmRow {
		for range 200 {
			hs.settle()
			rows := ctx.commitFileRows(nil, &cm, -1)
			if len(rows) > 0 && rows[0].note == "" {
				return rows
			}
		}
		t.Fatal("the commit's files never loaded")
		return nil
	}
	hs.settle()
	waitFiles()
	// A tab of each file of the commit; opening one shows it, so the pane
	// marks it, and activating the other moves the mark to it.
	va := ctx.showCommitFileDiff(cm, hs.path("a.txt"), true)
	if va == nil {
		t.Fatal("a.txt did not open in a diff")
	}
	hs.settle()
	waitFiles()
	if k := scmFileRowAt(waitFiles(), hs.path("a.txt")); ctx.scm.frow != k {
		t.Errorf("the files pane marks row %d, want %d of a.txt", ctx.scm.frow, k)
	}
	vb := ctx.showCommitFileDiff(cm, hs.path("b.txt"), true)
	if vb == nil {
		t.Fatal("b.txt did not open in a diff")
	}
	hs.settle()
	if k := scmFileRowAt(waitFiles(), hs.path("b.txt")); ctx.scm.frow != k {
		t.Errorf("the files pane marks row %d, want %d of b.txt", ctx.scm.frow, k)
	}
	activateDiff := func(v *diffView) {
		for _, col := range a.cols {
			for i, tab := range col.tabs {
				if tab.diff == v {
					a.activate(col, i, true)
					return
				}
			}
		}
	}
	activateDiff(va)
	hs.settle()
	if k := scmFileRowAt(waitFiles(), hs.path("a.txt")); ctx.scm.frow != k {
		t.Errorf("back on a.txt the pane marks row %d, want %d", ctx.scm.frow, k)
	}
	// The changes list has a row of each changed file, and the file of
	// the tab shown is the one its mark lands on.
	wa := a.showFileDiff(diffTarget{path: hs.path("a.txt"), base: diffHead}, true)
	hs.settleGit()
	hs.settle()
	if got := a.activeOnePath(); got != hs.path("a.txt") {
		t.Errorf("the window diffs %q", got)
	}
	a.showFileDiff(diffTarget{path: hs.path("b.txt"), base: diffHead}, true)
	hs.settleGit()
	hs.settle()
	if got := a.activeOnePath(); got != hs.path("b.txt") {
		t.Errorf("the window diffs %q", got)
	}
	activateDiff(wa)
	hs.settle()
	if got := a.activeOnePath(); got != hs.path("a.txt") {
		t.Errorf("back on the tab of a.txt, the window diffs %q", got)
	}
	changes := a.repository().ideaChangesContext()
	changes.scm.section = scmChanges
	if k := scmFileRowAt(changes.scmRows(), hs.path("a.txt")); k < 0 {
		t.Errorf("the changes list has no row of a.txt: %v", changes.scmRows())
	}
}

// TestIdeaAccelIsIDEAWindowsKeymap: on Windows and Linux the look gives
// IDEA's Windows keymap, which the commands and the tooltips read.
func TestIdeaAccelIsIDEAWindowsKeymap(t *testing.T) {
	onOS(t, "windows")
	for id, want := range map[string]string{
		"go.quickOpen":    "Ctrl+Shift+N",
		"go.commands":     "Ctrl+Shift+A",
		"go.back":         "Ctrl+Alt+Left",
		"go.forward":      "Ctrl+Alt+Right",
		"edit.replace":    "Ctrl+R",
		"file.openRecent": "Ctrl+E",
	} {
		if got, _ := ideaAccel(id); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
	if a, ok := ideaAccel("view.splitRight"); ok {
		t.Errorf("view.splitRight takes %q, which the look leaves to upstream", a)
	}
}

// TestWritableDefaultsOff: a project opens read-only until its own file of
// preferences turns writable on.
func TestWritableDefaultsOff(t *testing.T) {
	if settings.Default().Writable {
		t.Fatal("a project opens writable")
	}
}

// Islands Dark is always dark, whatever the appearance, after PyCharm's
// Islands, without rain or a character.
func TestIslandsDarkTheme(t *testing.T) {
	if paletteFor(themeIslandsDark, false) != islandsDarkPal || paletteFor(themeIslandsDark, true) != islandsDarkPal {
		t.Error("Islands Dark follows the window's light or dark")
	}
	if themeSource(themeIslandsDark, "light") != mygo.ThemeDark || themeSource(themeIslandsDark, "") != mygo.ThemeDark {
		t.Error("the native window is not dark under Islands Dark")
	}
	if themeMascotOf(themeIslandsDark) != nil {
		t.Error("Islands Dark has a character")
	}
	hs := themeHarness(t, themeIslandsDark, false)
	if hs.a.pal != islandsDarkPal || hs.a.rain.moving {
		t.Error("a light window is not in Islands Dark, without rain")
	}
}

// The stripe's lit button keeps a tint, never the chosen color as a
// solid block, and a button's icon reads on it, in every theme: Islands
// Dark's chosen color is opaque, and the block of it that lit the chosen
// buttons covered their icons.
func TestStripeHighlight(t *testing.T) {
	pals := map[string]*palette{"light": lightPal, "dark": darkPal, "matrix": matrixPal, "claude light": claudeLightPal, "claude dark": claudeDarkPal,
		"qoder light": qoderLightPal, "qoder dark": qoderDarkPal, "grok bot light": grokBotLightPal, "grok bot dark": grokBotDarkPal,
		"cursor light": cursorLightPal, "cursor dark": cursorDarkPal, "islands dark": islandsDarkPal, "purple gold": purpleGoldPal,
		"jack-o'-lantern": pumpkinPal, "witch's brew": witchsBrewPal, "blood moon": bloodMoonPal}
	for name, p := range pals {
		hi := p.stripeHi()
		if hi.A == 255 {
			t.Errorf("%s: the stripe's highlight is a solid block", name)
		}
		if r := contrast(p.text, hi.Over(p.chrome)); r < 3 {
			t.Errorf("%s: a chosen stripe button's icon reads at %.2f:1 on its highlight", name, r)
		}
	}
}

// A file's diff of a commit opens at the file's lines: neither the card of
// the commit's message nor the file's own header, which the breadcrumbs
// name, shows over them.
func TestCommitFileDiffHasNoCardOrHeader(t *testing.T) {
	hs := newHarness(t, true)
	git := hs.gitRepo()
	os.WriteFile(hs.path("main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	git("commit", "-qam", "A message for the card")
	a, tt := hs.a, hs.tt
	a.run("view.scm")
	hs.settleGit()
	v := a.showCommitFileDiff(a.git.history[0], hs.path("main.go"), true)
	if v == nil || v.commit == nil {
		t.Fatal("the file was not opened in a commit's diff")
	}
	hs.settleDiff(v)
	if got := kinds(v); strings.ContainsAny(got, "CF") {
		t.Errorf("the file's diff shows %q over its lines", got)
	}
	if v.commit.lines != 0 {
		t.Errorf("the card takes %d lines over the file", v.commit.lines)
	}
	// The file still counts as one: its lines are where it starts, for the
	// caret of an edit to find them by.
	if len(v.heads) != 1 || v.heads[0] >= len(v.rows) || v.rows[v.heads[0]].kind == rowFile {
		t.Errorf("the file starts at %v, heads %v", v.heads, kinds(v))
	}
	if _, ok := tt.Find(locales.DiffPrevFile()); ok {
		t.Error("a diff of one file offers to go to another")
	}
}

// The buttons of a diff's toolbar are large enough to click easily.
func TestDiffToolbarButtonsAreBigger(t *testing.T) {
	hs := newHarness(t, true)
	git := hs.gitRepo()
	path := hs.path("main.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {}\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "first")
	os.WriteFile(path, []byte("package main\n\nfunc main() { println() }\n"), 0o644)
	a := hs.a
	a.showChanges(diffTarget{path: path, base: diffHead}, true)
	hs.settleGit()
	hs.settle()
	for _, label := range []string{locales.DiffPrevChange(), locales.DiffNextChange(), locales.DiffShowFullFiles()} {
		b, ok := hs.tt.Find(label)
		if !ok {
			t.Fatalf("no button %q", label)
		}
		if b.H < crumbH()-4 || b.W < 30 {
			t.Errorf("button %q is %vx%v, too small to click", label, b.W, b.H)
		}
	}
}

// chooseTabMenuItem right-clicks the tab of a name and chooses an item of
// its menu.
func (hs *harness) chooseTabMenuItem(name, item string) error {
	hs.t.Helper()
	x, y := hs.tabCenter(name)
	hs.tt.RightClickAt(x, y)
	hs.settle()
	return hs.tt.ChooseMenuItem(item)
}

// The tab menu of a diff copies the path of the one file the diff shows:
// the left of a comparison of two files, or the file a diff opened for.
// A diff of several files copies none.
func TestTabMenuCopiesTheOneFileOfADiff(t *testing.T) {
	hs := newHarness(t, true)
	git := hs.gitRepo()
	a, tt := hs.a, hs.tt
	os.WriteFile(hs.path("main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	os.WriteFile(hs.path("other.go"), []byte("package main\n"), 0o644)
	git("add", ".")
	git("commit", "-qm", "first")
	os.WriteFile(hs.path("main.go"), []byte("package main\n\nfunc main() { changed }\n"), 0o644)
	os.WriteFile(hs.path("other.go"), []byte("package main\n\nfunc other() {}\n"), 0o644)
	// A comparison of two files: the left one's path copies, absolutely
	// and relatively.
	left, right := hs.path("left.txt"), hs.path("right.txt")
	os.WriteFile(left, []byte("one\n"), 0o644)
	os.WriteFile(right, []byte("two\n"), 0o644)
	a.compareFiles(left, right)
	hs.settle()
	if err := hs.chooseTabMenuItem(a.activeTab().name(), locales.CopyPath()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != left {
		t.Errorf("clipboard %q, not the compared file %q", got, left)
	}
	if err := hs.chooseTabMenuItem(a.activeTab().name(), locales.CopyRelativePath()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "left.txt" {
		t.Errorf("clipboard %q, not the compared file's relative path", got)
	}
	// A diff of one file: its path copies too.
	a.showFileDiff(diffTarget{path: hs.path("main.go"), base: diffHead}, true)
	hs.settleGit()
	hs.settle()
	if err := hs.chooseTabMenuItem(a.activeTab().name(), locales.CopyRelativePath()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "main.go" {
		t.Errorf("clipboard %q, not the file's relative path", got)
	}
	// The changes tab shows two files, so it copies neither. The tabs the
	// comparison and the one file opened stand in for it until they go.
	var tabs []*colTab
	for _, col := range a.cols {
		for _, tab := range col.tabs {
			if tab.diff != nil {
				tabs = append(tabs, tab)
			}
		}
	}
	for _, tab := range tabs {
		a.closeTab(tab, nil, nil)
	}
	hs.settle()
	a.openChangesTab(true)
	hs.settleGit()
	hs.settle()
	if err := hs.chooseTabMenuItem(a.activeTab().name(), locales.CopyPath()); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Errorf("copy path on the changes tab: %v", err)
	}
}
