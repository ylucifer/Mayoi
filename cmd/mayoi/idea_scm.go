package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It holds the IDEA look's source control, a review
// of the work tree and the history of the branch: patched in at the head
// of scm.go's own views with `if ideaLayout` branches, as docs/IDEA_PLAN.md
// §4.1 tells. Nothing here moves the work tree: the views read, and the
// commits are made elsewhere.

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mayoi/internal/git"
	"mayoi/locales"
)

// ideaScmView is the source control sidebar: two tabs, the changes of the
// work tree and the history of the branch. A single repository shows them
// as tabs; more show the changes of all above the history of the one
// chosen, as upstream's multi-repository list does.
func (a *app) ideaScmView(c *ui.Context, contexts []*gitContext) {
	if len(contexts) == 1 {
		a.ideaScmTabsView(c, contexts[0])
		return
	}
	ctx := a.repository()
	ctx.scm.section = scmHistory
	ctx.scm.pickCommit = false
	body := ui.Column(c.Key("repositories")).Grow(1).MinHeight(0)
	body.Children(func() {
		height := body.Bounds().H
		if height <= 0 {
			_, height = c.Size()
			height = max(height-100, 1)
		}
		ratio := a.window.ScmChangesRatio
		// Keep both panes reachable when a saved layout opens in a smaller window.
		minimum := min(float32(100), height/3)
		changes := ui.Column(c.Key("repository-changes-pane")).Shrink(0).MinHeight(0)
		if ratio > 0 {
			changes.Height(clamp(height*ratio, minimum, height-minimum))
		} else {
			// Until dragged, fit the list's content, leaving at least half
			// the sidebar to history when most repositories are clean.
			changes.MaxHeight(height / 2)
		}
		changes.Children(func() {
			ui.Text(c, strings.ToUpper(locales.GroupChanged())).FontSize(11).FontWeight(600).
				LetterSpacing(0.4).TextColor(a.pal.muted).Height(24).Padding(4, 10).Shrink(0)
			a.repositoryChanges(c, contexts)
		})
		ui.Column(c.Key("history:"+ctx.git.repo.Root)).Height(0).Grow(1).MinHeight(0).
			BorderWidth(1, 0, 0, 0).BorderColor(a.pal.border).Children(func() {
			ui.Text(c, strings.ToUpper(locales.GroupCommits())).FontSize(11).FontWeight(600).
				LetterSpacing(0.4).TextColor(a.pal.muted).Height(24).Padding(4, 10).Shrink(0)
			ctx.scmList(c)
			// This sits on the history's top edge and does not move with either list.
			a.splitter(c, edgeTop, func(delta float32) {
				a.window.ScmChangesRatio = clamp((changes.Bounds().H+delta)/height, minimum/height, 1-minimum/height)
			}).Label(locales.ScmResizeChanges())
		})
	})
}

// ideaScmTabsView is the single-repository sidebar: the branch, the tabs,
// and the tab shown.
func (a *app) ideaScmTabsView(c *ui.Context, ctx *gitContext) {
	changes := ctx.changesContext()
	changes.scm.section = scmChanges
	ctx.scm.section = scmHistory
	ctx.scm.pickCommit = true
	if ctx.git.repo == nil {
		ctx.scmActivity(c)
		if ctx.git.looked {
			a.scmNoRepo(c)
		}
		return
	}
	ui.Column(c.Key("scm-tabs")).Grow(1).MinHeight(0).Children(func() {
		ctx.scmActivity(c)
		ctx.scmBranchRow(c)
		a.ideaScmTabBar(c)
		if a.window.ScmTab == "history" {
			a.ideaScmHistoryTab(c, ctx)
			return
		}
		a.ideaScmChangesTab(c, changes)
	})
}

// ideaScmTabBar is the row of tabs: the changes, and the history of the
// branch, with the button that lists their files flat or in a tree.
func (a *app) ideaScmTabBar(c *ui.Context) {
	p := a.pal
	row := ui.Row(c).Height(30).Shrink(0).Padding(0, 10, 0, 10).Gap(4).AlignItems(ui.Center)
	history := a.window.ScmTab == "history"
	row.Children(func() {
		a.ideaScmTab(c, locales.ScmTabChanges(), "", !history)
		a.ideaScmTab(c, locales.ScmTabHistory(), "history", history)
		ui.Spacer(c)
		tree := a.settings.ScmTree
		label := locales.ScmViewAsTree()
		icon := iconListTree
		if tree {
			label = locales.ScmViewAsList()
			icon = iconList
		}
		b := ui.ButtonBase(c.Key("scm:tree")).Size(24, 24).Radius(4).Justify(ui.Center).AlignItems(ui.Center).
			Label(label).Tooltip(label)
		col := p.muted
		if b.Hovered() {
			b.Background(p.hover)
			col = p.text
		}
		b.Transition(hoverFade)
		pressPose(b)
		b.Children(func() { ui.Icon(c, icon).FontSize(14).TextColor(col) })
		if b.Clicked() {
			a.post(func() {
				a.settings.ScmTree = !a.settings.ScmTree
				a.settings.Changed()
			})
		}
	})
}

// ideaScmTab is one of the tabs, lit while it shows.
func (a *app) ideaScmTab(c *ui.Context, label, tab string, on bool) {
	p := a.pal
	b := ui.ButtonBase(c.Key("scm-tab:"+tab)).Height(24).Padding(0, 10).Radius(5).Justify(ui.Center).
		AlignItems(ui.Center).Label(label).Tooltip(label)
	col := p.muted
	switch {
	case on:
		b.Background(p.stripeHi())
		col = p.text
	case b.Hovered():
		b.Background(p.hover)
		col = p.text
	}
	b.Transition(hoverFade)
	pressPose(b)
	b.Children(func() {
		weight := 500
		if on {
			weight = 600
		}
		ui.Text(c, label).FontSize(12).FontWeight(weight).TextColor(col).SingleLine()
	})
	if b.Clicked() && !on {
		a.post(func() { a.setIdeaScmTab(tab) })
	}
}

// setIdeaScmTab shows the tab named, "" for the changes.
func (a *app) setIdeaScmTab(tab string) {
	if a.window.ScmTab == tab {
		return
	}
	a.window.ScmTab = tab
	a.settings.Changed()
}

// ideaScmChangesTab is the changes tab: the files changed in two groups,
// those changed and those Git does not track, or what no changes reads.
func (a *app) ideaScmChangesTab(c *ui.Context, ctx *gitContext) {
	if st := ctx.git.status; st == nil || len(st.Entries) == 0 {
		ui.Text(c, locales.DiffNoChanges()).FontSize(12).TextColor(a.pal.muted).Padding(8, 14, 12, 14)
		return
	}
	ctx.scmList(c)
}

// ideaScmHistoryTab is the history tab: the commits of the branch above,
// and the files of the commit chosen below, parted by a splitter that
// remembers where it was put.
func (a *app) ideaScmHistoryTab(c *ui.Context, ctx *gitContext) {
	body := ui.Column(c.Key("history-tab")).Grow(1).MinHeight(0)
	body.Children(func() {
		height := body.Bounds().H
		if height <= 0 {
			_, height = c.Size()
			height = max(height-160, 1)
		}
		ratio := a.window.ScmHistoryRatio
		// Keep both panes reachable when a saved layout opens in a smaller window.
		minimum := min(float32(80), height/3)
		files := ui.Column(c.Key("history-files-pane")).Shrink(0).MinHeight(0).
			BorderWidth(1, 0, 0, 0).BorderColor(a.pal.border)
		if ratio > 0 {
			files.Height(clamp(height*ratio, minimum, height-minimum))
		} else {
			// Until dragged, fit the files to their content, up to half the tab.
			files.MaxHeight(height / 2)
		}
		ui.Column(c.Key("history-commits-pane")).Grow(1).MinHeight(0).Children(func() {
			if len(ctx.git.history) == 0 && !ctx.git.loadingHistory {
				ui.Text(c, locales.PanelNoCommits()).FontSize(12).TextColor(a.pal.muted).Padding(8, 14, 12, 14)
			}
			ctx.scmList(c)
		})
		files.Children(func() {
			a.ideaScmCommitFilesPane(c, ctx)
			// This sits on the files' top edge and does not move with either list.
			a.splitter(c, edgeTop, func(delta float32) {
				a.window.ScmHistoryRatio = clamp((files.Bounds().H-delta)/height, minimum/height, 1-minimum/height)
			}).Label(locales.ScmResizeHistory())
		})
	})
}

// selectedCommit returns the commit of the history the list chooses, nil
// for none.
func (a *gitContext) selectedCommit() *git.Commit {
	rows := a.scmRows()
	if a.scm.row < 0 || a.scm.row >= len(rows) {
		return nil
	}
	return rows[a.scm.row].commit
}

// ideaScmCommitFilesPane is the pane below the commits: the files the
// commit chosen changed, flat or in a tree, each opening its diff, or
// what no commit chosen reads.
func (a *app) ideaScmCommitFilesPane(c *ui.Context, ctx *gitContext) {
	p := a.pal
	s := ctx.scm
	cm := ctx.selectedCommit()
	hash := ""
	if cm != nil {
		hash = cm.Hash
	}
	if s.commit != hash {
		s.commit, s.frow, s.marked = hash, -1, ""
	}
	ui.Column(c.Key("commit-files-pane")).Grow(1).MinHeight(0).Children(func() {
		ui.Row(c).Height(24).Shrink(0).Padding(4, 10, 4, 10).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.DiffCommitFiles()).FontSize(11).FontWeight(600).TextColor(p.muted).SingleLine().Shrink(1)
			if cm != nil {
				ui.Text(c, cm.Subject).FontSize(11).TextColor(p.faint).SingleLine().Shrink(1)
				ui.Spacer(c)
				ui.Text(c, cm.Short()).FontSize(10.5).Font(a.font.family).TextColor(p.faint).Shrink(0)
			}
		})
		if cm == nil {
			ui.Text(c, locales.ScmChooseCommit()).FontSize(12).TextColor(p.muted).Padding(6, 14, 12, 14)
			return
		}
		ctx.readCommitFiles(*cm)
		rows := ctx.commitFileRows(nil, cm, -1)
		if len(rows) == 0 {
			return
		}
		// The file whose diff the window shows marks its row, as a click
		// of it would, while the list has not the keyboard: switching
		// tabs moves the mark with the tab. It marks once for each file,
		// so that the pane still scrolls while the tab stands.
		if t := a.activeTab(); t != nil && t.diff != nil && t.diff.only != nil && t.diff.commit != nil && t.diff.commit.hash == hash && s.marked != t.diff.only.path {
			if k := scmFileRowAt(rows, t.diff.only.path); k >= 0 && !s.files.FocusWithin(c) {
				s.marked = t.diff.only.path
				s.frow = k
				s.files.ScrollIntoView(k)
			}
		}
		var action func()
		s.files.Selected = &s.frow
		s.files.Key = func(i int) any {
			if i >= len(rows) {
				return i
			}
			return rows[i].key
		}
		s.files.Label = func(i int) string {
			switch r := rows[i]; {
			case r.note != "":
				return r.note
			case r.dir != "":
				return r.name
			}
			return filepath.Base(rows[i].e.Path)
		}
		out := ui.List(c.Key("history-files-list"), &s.files, len(rows), func(i int) {
			a.ideaScmHistoryFileRow(c, ctx, rows[i], &action)
		}).Grow(1).Padding(0, 6, 8, 6).Label(locales.DiffCommitFiles())
		if action != nil {
			action()
		}
		if r, ok := scmFileRow(rows, s.frow); ok && out.Submitted() {
			a.post(func() { ctx.showCommitFileDiff(*r.under, r.e.Path, true) })
		}
	})
}

// scmFileRow returns the file row of the files pane at i, if it is one.
func scmFileRow(rows []scmRow, i int) (scmRow, bool) {
	if i < 0 || i >= len(rows) {
		return scmRow{}, false
	}
	r := rows[i]
	return r, r.under != nil && r.dir == "" && r.note == ""
}

// scmFileRowAt returns the row of a file list that lists a path, -1 when
// none does: a file of the changes, or one of a commit's files.
func scmFileRowAt(rows []scmRow, path string) int {
	for i, r := range rows {
		if r.e.Path == path && r.dir == "" && r.note == "" && (r.file() || r.under != nil) {
			return i
		}
	}
	return -1
}

// ideaScmHistoryFileRow is a row of the pane below the commits: a note
// while the files are read or could not be, a folder of the tree, or a
// file, which a click shows the commit's changes of in a tab of its own.
func (a *app) ideaScmHistoryFileRow(c *ui.Context, ctx *gitContext, r scmRow, action *func()) {
	p := a.pal
	s := ctx.scm
	tree := a.settings.ScmTree && r.note == ""
	indent := float32(14)
	switch {
	case r.dir != "":
		indent = treeIndent(r.depth)
	case tree:
		indent = treeIndent(r.depth) + 16
	}
	row := ui.Row(c).Grow(1).Gap(6).AlignItems(ui.Center).Height(scmRowHeight).Padding(0, 0, 0, indent)
	if tree {
		a.scmGuides(row, r.depth)
	}
	hovered := row.Hovered()
	clicked := row.Clicked()
	if r.dir == "" && r.note == "" {
		row.Tooltip(ctx.git.repo.Rel(r.e.Path))
	}
	row.Children(func() {
		switch {
		case r.note != "":
			ui.Text(c, r.note).FontSize(12).TextColor(p.faint).SingleLine().Shrink(1)
		case r.dir != "":
			closed := s.closedDirs[r.key]
			folder := iconFolderOpen
			if closed {
				folder = iconFolder
			}
			chevron(c, !closed).FontSize(12).TextColor(p.muted)
			ui.Icon(c, folder).FontSize(14).TextColor(p.accent).Margin(0, 2, 0, 0)
			ui.Text(c, r.name).FontSize(13).TextColor(p.text).SingleLine().Shrink(1)
		default:
			a.commitFileLabel(c, r.e, tree, ctx.git.repo.Rel(r.e.Path))
			if hovered && r.e.X != 'D' && !r.e.Submodule() {
				if a.smallButton(c, iconOpenFile, openLabel(r.e)) {
					*action = func() { a.post(func() { a.openPath(r.e.Path, true) }) }
				}
			}
		}
	})
	if clicked && *action == nil {
		switch {
		case r.note != "":
		case r.dir != "":
			*action = func() { ctx.toggleDir(r) }
		default:
			cm := *r.under
			path := r.e.Path
			*action = func() { ctx.showCommitFileDiff(cm, path, true) }
		}
	}
}

// ideaViewGroups returns the files of each group of the review, by path:
// those changed, and those Git does not track. They are worked out once
// for each status read.
func (a *gitContext) ideaViewGroups() [2][]git.Entry {
	g := a.git
	if g.viewOf != g.status || g.status == nil {
		g.view, g.viewOf = ideaViewStatus(g.status), g.status
	}
	return g.view
}

// ideaViewStatus returns the files of a status in the two groups of the
// review, by path, each group's slice clipped, so that appending to it
// copies. A file changed shows once, as it differs from HEAD, whatever
// the index holds of it.
func ideaViewStatus(st *git.Status) (out [2][]git.Entry) {
	if st == nil {
		return out
	}
	for _, e := range st.Entries {
		if e.Untracked() {
			out[1] = append(out[1], e)
		} else {
			out[0] = append(out[0], e)
		}
	}
	for i, es := range out {
		slices.SortFunc(es, func(x, y git.Entry) int { return strings.Compare(x.Path, y.Path) })
		out[i] = slices.Clip(es)
	}
	return out
}

// ideaScmRows is the rows of the review: the changes in two groups, or
// the last commits of the branch, as the section shows. They are made
// again only when the status, the groups closed or the history change.
func (a *gitContext) ideaScmRows() []scmRow {
	s := a.scm
	g := a.git
	tree := a.app.settings.ScmTree
	if s.rows != nil && s.rowsOf == g.status && s.rowsCollapsed == s.collapsed && s.rowsHistory == g.historyGen &&
		s.rowsDirs == s.dirsGen && s.rowsTree == tree && s.rowsSection == s.section {
		return s.rows
	}
	var rows []scmRow
	if s.section == scmHistory {
		for i := range g.history {
			rows = append(rows, scmRow{group: groupCommits, commit: &g.history[i], at: i, key: "commit:" + g.history[i].Hash})
		}
		if len(g.history) >= max(g.historyN, historyPage) {
			rows = append(rows, scmRow{group: groupCommits, more: true, key: "commits:more"})
		}
	} else {
		groups := a.ideaViewGroups()
		for i, es := range groups {
			group := scmGroup(int(groupChanged) + i)
			if len(es) == 0 {
				continue
			}
			rows = append(rows, scmRow{group: group, header: true, count: len(es), key: fmt.Sprintf("group:%d", group)})
			if s.collapsed[group] {
				continue
			}
			if tree && a.git.repo != nil {
				rows = treeRows(rows, group, es, a.git.repo.Root, s.closedDirs)
				continue
			}
			for _, e := range es {
				rows = append(rows, scmRow{group: group, e: e, key: fmt.Sprintf("%d:%s", group, e.Path)})
			}
		}
	}
	s.rowsSection = s.section
	s.rows, s.rowsOf, s.rowsCollapsed, s.rowsHistory = rows, g.status, s.collapsed, g.historyGen
	s.rowsDirs, s.rowsTree = s.dirsGen, tree
	s.rowsGen++
	// A refresh or a collapsed folder must not leave invisible files chosen.
	if s.selection.Len() > 0 {
		visible := make(map[string]bool, len(rows))
		for _, r := range rows {
			visible[r.key] = true
		}
		for key := range s.selection.All() {
			if !visible[key] {
				s.selection.Remove(key)
			}
		}
	}
	if s.rows == nil {
		s.rows = []scmRow{}
	}
	return s.rows
}

// ideaScmList is the review's list: the rows without the panels' and the
// commit box's parts, filling the tab of the changes.
func (a *gitContext) ideaScmList(c *ui.Context) {
	p := a.app.pal
	rows := a.scmRows()
	s := a.scm
	a.scmAppear(c, rows)
	if len(rows) == 0 {
		return
	}
	s.list.Selected = &s.row
	s.list.Header = func(i int) bool { return i < len(rows) && rows[i].header }
	s.list.Key = func(i int) any {
		if i >= len(rows) {
			return i
		}
		return rows[i].key
	}
	s.list.Label = func(i int) string {
		switch r := rows[i]; {
		case r.header:
			return ""
		case r.note != "":
			return r.note
		case r.dir != "":
			return r.name
		case r.commit != nil:
			return r.commit.Subject
		case r.more:
			return locales.ScmShowMoreCommits()
		}
		return filepath.Base(rows[i].e.Path)
	}
	base := c.Theme()
	quiet := *base
	quiet.Accent, quiet.AccentText, quiet.SurfaceHover = p.active, p.text, p.hover
	if s.row >= 0 && s.row < len(rows) && rows[s.row].choice() != "" && !s.selection.Has(rows[s.row].key) {
		quiet.Accent = p.chrome
	}
	c.SetTheme(&quiet)
	var action func()
	var out ui.Element
	buildList := func() {
		out = ui.List(c.Key("scm"), &s.list, len(rows), func(i int) {
			switch r := rows[i]; {
			case r.header:
				a.scmHeader(c, r, &action)
			case r.commit != nil:
				a.scmCommit(c, r, &action)
			case r.more:
				a.scmMore(c, &action)
			case r.dir != "":
				a.scmFolder(c, r, &action)
			default:
				a.scmFile(c, r, &action)
			}
		}).Grow(1).Padding(0, 6, 8, 6)
		out.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputScroll {
				s.scrolledAt = ev.Time
			}
			return a.scmInput(ev, rows)
		})
		if s.section == scmChanges {
			out.Fill()
		}
	}
	buildList()
	c.SetTheme(base)
	if action != nil {
		action()
	}
	a.scmListInput(out, rows, s.list.ScrollIntoView)
}

// ideaScmFileMenu is the menu of a changed file's row, as the review
// reads it: its changes, the file, and where it is.
func (a *gitContext) ideaScmFileMenu(m *ui.Menu, r scmRow, action *func()) {
	e := r.e
	if m.Item(locales.CmdGitOpenChanges()).Chosen() {
		*action = func() { a.openChange(r, true) }
	}
	if m.Item(openLabel(e)).Disabled(e.Letter() == 'D').Chosen() {
		*action = func() { a.app.openPath(e.Path, true) }
	}
	m.Separator()
	if m.Item(locales.ScmRevealInExplorer()).Chosen() {
		*action = func() { a.app.showExplorer(); a.app.revealInTree(e.Path) }
	}
	if m.Item(locales.CopyPath()).Chosen() {
		a.app.services.WriteClipboard(e.Path)
	}
}

// ideaScmMenu is the menu of the view's actions, as the review reads:
// the changes and the history it shows, and what of them to open.
func (a *gitContext) ideaScmMenu(m *ui.Menu) {
	g := a.git
	if m.Item(locales.CmdGitOpenAllChanges()).Disabled(g.status == nil || len(g.status.Entries) == 0).Chosen() {
		a.app.post(func() { a.openChangesTab(true) })
	}
	m.Separator()
	if m.Item(locales.ScmViewAsTree()).Checked(a.app.settings.ScmTree).Chosen() {
		a.app.post(func() {
			a.app.settings.ScmTree = !a.app.settings.ScmTree
			a.app.settings.Changed()
		})
	}
	if m.Item(locales.ScmShowAllBranches()).Checked(a.app.settings.ScmAllBranches).Chosen() {
		a.app.post(a.toggleAllBranches)
	}
	if g.ghOK {
		m.Separator()
		if pr := a.currentPR(); pr != nil {
			if m.Item(locales.PrOpenChanges()).Chosen() {
				a.app.post(func() { a.openPullRequest(pr.Number) })
			}
			if m.Item(locales.PrShowChecks()).Disabled(pr.Checks == git.ChecksNone).Chosen() {
				a.app.post(a.openChecks)
			}
		}
		if m.Item(locales.CmdGitOpenPullRequest()).Chosen() {
			a.app.post(a.openPRPicker)
		}
	}
	m.Separator()
	if m.Item(locales.Refresh()).Chosen() {
		a.app.post(func() {
			a.git.refsGen++
			a.gitChanged()
		})
	}
}

// ideaScmCommitMenu is the menu of a commit of the history, as the review
// reads it: its changes, what of it to copy, and the tools that read it
// without moving anything.
func (a *gitContext) ideaScmCommitMenu(m *ui.Menu, cm *git.Commit, action *func()) {
	if m.Item(locales.CmdGitOpenChanges()).Chosen() {
		*action = func() { a.showCommit(*cm, true) }
	}
	m.Separator()
	if m.Item(locales.CopyCommitHash()).Chosen() {
		a.app.services.WriteClipboard(cm.Hash)
	}
	if m.Item(locales.ScmCopyCommitMessage()).Chosen() {
		msg := cm.Subject
		if cm.Body != "" {
			msg += "\n\n" + cm.Body
		}
		a.app.services.WriteClipboard(msg)
	}
	head := a.git.status != nil && a.git.status.Head == cm.Hash
	a.commitToolsMenu(m, *cm, head, action)
}

// ideaScmBranchRow is the row at the top of the review: the work tree and
// the branch checked out, which a click switches, with how far it is
// ahead of and behind its upstream, which the review reads and does not
// move.
func (a *gitContext) ideaScmBranchRow(c *ui.Context) {
	p := a.app.pal
	row := ui.Row(c).Height(30).Padding(0, 8, 0, 8).Gap(6).AlignItems(ui.Center)
	row.Children(func() {
		a.scmWorktreeButton(c, false)
		a.scmBranchButton(c, false)
		if st := a.git.status; st != nil && st.Upstream != "" && (st.Behind > 0 || st.Ahead > 0) {
			ui.Text(c, fmt.Sprintf("%d↓ %d↑", st.Behind, st.Ahead)).FontSize(11).Font(a.app.font.family).
				TextColor(p.muted).Shrink(0)
		}
	})
}

// ideaChangesContext keeps the changes of the review in a state of their
// own, apart from the history's: each tab keeps its list, its choice and
// its folders closed. The canonical scmState is the history's, which panel
// commands and reads use.
func (a *gitContext) ideaChangesContext() *gitContext {
	if a.changesUI == nil {
		a.changesUI = &scmState{section: scmChanges}
	}
	view := *a
	view.scm = a.changesUI
	return &view
}

// scmAppear notes the rows of the list with the tracker its rows fade in
// by, once for each set of rows made, whether any of them shows now. The
// review lays its rows out anew as its section and its tree change, which
// upstream's own list tracks as its rows come.
func (a *gitContext) scmAppear(c *ui.Context, rows []scmRow) {
	s := a.scm
	if s.appearGen == s.rowsGen {
		return
	}
	scope := [2]int{int(s.rowsSection), 0}
	if s.rowsTree {
		scope[1] = 1
	}
	s.appear.note(len(rows), func(i int) string { return rows[i].key }, c.Now(), scope != s.appearScope)
	s.appearGen, s.appearScope = s.rowsGen, scope
}

// showFileDiff shows one file's changes in a tab of its own, as the
// review's source control opens them, tied to the work tree's root.
func (a *gitContext) showFileDiff(target diffTarget, focus bool) {
	if a.git.repo != nil {
		a.app.showFileDiff(target, focus, a.git.repo.Root)
	}
}

// showCommitFileDiff shows a commit's changes of one file in a tab of its
// own, as the history's files open them.
func (a *gitContext) showCommitFileDiff(cm git.Commit, path string, focus bool) *diffView {
	if a.git.repo != nil {
		return a.app.showCommitFileDiff(cm, path, focus, a.git.repo.Root)
	}
	return nil
}

// ideaScmCommit is the row of a commit of the history: its lanes of the
// graph, who made it, its branches and tags, its subject, and how long
// ago it was made. A click chooses its row, which the history pane of the
// review answers with the commit's files below it; Cmd and Shift choose
// more commits with it.
func (a *gitContext) ideaScmCommit(c *ui.Context, r scmRow, action *func()) {
	p := a.app.pal
	cm := r.commit
	g := a.git
	unpushed := g.unpushed[cm.Hash]
	head := g.status != nil && g.status.Head == cm.Hash
	badges := refBadges(cm.Refs)
	prs := a.prHeadsAt(cm.Hash)
	tip := fmt.Sprintf("%s\n%s · %s · %s", cm.Subject, cm.Author, ago(cm.Time, time.Now()), cm.Short())
	if unpushed {
		tip += locales.ScmNotPushed()
	}
	if len(cm.Parents) > 1 {
		tip += locales.ScmMerge()
	}
	if len(badges) > 0 {
		names := make([]string, len(badges))
		for i, b := range badges {
			names[i] = b.label()
		}
		tip += "\n" + strings.Join(names, ", ")
	}
	for _, pr := range prs {
		tip += "\n" + prHeadTip(pr)
	}
	indent := float32(6)
	row := ui.Row(c).Grow(1).Gap(6).AlignItems(ui.Center).Height(scmRowHeight).Padding(0, 4, 0, indent)
	if wait := scmScrollQuiet - c.Now().Sub(a.scm.scrolledAt); wait > 0 {
		c.After(wait)
	} else {
		row.Tooltip(tip)
	}
	a.scmFade(c, row, r.key)
	if a.scm.selection.Has(r.key) {
		row.Background(p.active)
	}
	clicked := row.Clicked()
	row.ContextMenu(func(m *ui.Menu) { a.scmCommitMenu(m, cm, head, action) })
	graph := a.historyGraph()
	var gr *graphRow
	if r.at >= 0 && r.at < len(graph) {
		gr = &graph[r.at]
	}
	lanes := min(graphLanes(graph), graphMaxLanes)
	row.Children(func() {
		ui.Box(c).Size(graphLaneW*float32(lanes-1)+12, 22).Shrink(0).Draw(func(pt *ui.Painter, b ui.Rect) {
			if gr != nil {
				a.app.paintGraphRow(pt, b, gr, cm, head)
			}
		})
		author := avatarColor(p, cm.Email+cm.Author)
		ui.Box(c).Size(15, 15).Shrink(0).Draw(func(pt *ui.Painter, b ui.Rect) {
			pt.Fill(b, author.Alpha(0.22), b.W/2)
			paintInitials(pt, b, cm.Author, 7, author)
		})
		lane := p.accent
		if gr != nil {
			lane = graphColor(p, gr.color)
		}
		// The row's lead, before its badges: its indent, the graph and
		// the author.
		lead := indent + 15 + 6
		lead += graphLaneW*float32(lanes-1) + 12 + 6
		// The pull requests whose head it is go first, then its refs.
		n := len(prs) + len(badges)
		shown, badgeW := a.app.badgeRoom(n, indent-6, lead)
		for i := range n {
			if i == shown && n > shown {
				ui.Text(c, fmt.Sprintf("+%d", n-i)).FontSize(10.5).TextColor(p.muted).Padding(0, 4).
					Height(16).Radius(4).Background(p.hover).Shrink(0)
				break
			}
			if i < len(prs) {
				a.prHeadChip(c, cm.Hash, prs[i], lane, badgeW, action)
				continue
			}
			a.app.refBadge(c, badges[i-len(prs)], lane, badgeW)
		}
		col := p.text
		switch {
		case len(cm.Parents) > 1:
			col = p.muted
		case !unpushed && !head:
			col = mix(p.text, p.muted, 0.35)
		}
		ui.Text(c, cm.Subject).FontSize(12.5).TextColor(col).SingleLine().Shrink(1).MinWidth(24)
		ui.Spacer(c)
		if unpushed {
			ui.Icon(c, iconArrowUp).FontSize(11).TextColor(p.accent).Shrink(0)
		}
		ui.Text(c, shortAgo(cm.Time, time.Now())).FontSize(11).TextColor(p.faint).Shrink(0).Padding(0, 2, 0, 0)
	})
	if clicked && *action == nil {
		mods := row.ClickModifiers()
		chosen := *cm
		*action = func() {
			for i, row := range a.scmRows() {
				if row.key == r.key {
					a.selectScmRow(i, mods)
					break
				}
			}
			if mods&(ui.Cmd|ui.Shift) == 0 && !a.scm.pickCommit {
				a.previewCommit(chosen)
			}
		}
	}
}
