package main

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"mayoi/internal/git"
	"mayoi/locales"
)

// The source control sidebar of the review: two tabs, the changes of the
// work tree and the history of the branch. The changes list their files
// flat or in a tree, and the history lists the commits of the branch with
// the files of the one chosen below them. Nothing here moves the work
// tree: commits are made elsewhere, and the review reads.

// scmTabsView is the single-repository sidebar: the branch, the tabs, and
// the tab shown.
func (a *app) scmTabsView(c *ui.Context, ctx *gitContext) {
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
		a.scmTabBar(c)
		if a.window.ScmTab == "history" {
			a.scmHistoryTab(c, ctx)
			return
		}
		a.scmChangesTab(c, changes)
	})
}

// scmTabBar is the row of tabs: the changes, and the history of the
// branch, with the button that lists their files flat or in a tree.
func (a *app) scmTabBar(c *ui.Context) {
	p := a.pal
	row := ui.Row(c).Height(30).Shrink(0).Padding(0, 10, 0, 10).Gap(4).AlignItems(ui.Center)
	history := a.window.ScmTab == "history"
	row.Children(func() {
		a.scmTab(c, locales.ScmTabChanges(), "", !history)
		a.scmTab(c, locales.ScmTabHistory(), "history", history)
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

// scmTab is one of the tabs, lit while it shows.
func (a *app) scmTab(c *ui.Context, label, tab string, on bool) {
	p := a.pal
	b := ui.ButtonBase(c.Key("scm-tab:" + tab)).Height(24).Padding(0, 10).Radius(5).Justify(ui.Center).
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
		a.post(func() { a.setScmTab(tab) })
	}
}

// setScmTab shows the tab named, "" for the changes.
func (a *app) setScmTab(tab string) {
	if a.window.ScmTab == tab {
		return
	}
	a.window.ScmTab = tab
	a.settings.Changed()
}

// scmChangesTab is the changes tab: the files changed in two groups,
// those changed and those Git does not track, or what no changes reads.
func (a *app) scmChangesTab(c *ui.Context, ctx *gitContext) {
	if st := ctx.git.status; st == nil || len(st.Entries) == 0 {
		ui.Text(c, locales.DiffNoChanges()).FontSize(12).TextColor(a.pal.muted).Padding(8, 14, 12, 14)
		return
	}
	ctx.scmList(c)
}

// scmHistoryTab is the history tab: the commits of the branch above, and
// the files of the commit chosen below, parted by a splitter that
// remembers where it was put.
func (a *app) scmHistoryTab(c *ui.Context, ctx *gitContext) {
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
			a.scmCommitFilesPane(c, ctx)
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

// scmCommitFilesPane is the pane below the commits: the files the commit
// chosen changed, flat or in a tree, each opening its diff, or what no
// commit chosen reads.
func (a *app) scmCommitFilesPane(c *ui.Context, ctx *gitContext) {
	p := a.pal
	s := ctx.scm
	cm := ctx.selectedCommit()
	hash := ""
	if cm != nil {
		hash = cm.Hash
	}
	if s.commit != hash {
		s.commit, s.frow = hash, -1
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
			a.scmHistoryFileRow(c, ctx, rows[i], &action)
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

// scmHistoryFileRow is a row of the pane below the commits: a note while
// the files are read or could not be, a folder of the tree, or a file,
// which a click shows the commit's changes of in a tab of its own.
func (a *app) scmHistoryFileRow(c *ui.Context, ctx *gitContext, r scmRow, action *func()) {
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
