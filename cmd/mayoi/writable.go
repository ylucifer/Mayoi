package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. A project opens read-only, for reading and
// review, until its own .mayoi/settings.json turns Writable on, and
// the switch at the right of the main toolbar turns it.

import (
	"github.com/egoist/mygo/ui"

	"mayoi/locales"
)

// writable is what lets the person edit the files of this project by
// hand. Git and the terminal are not the person's hand: they work as
// they do, so a review that fails may be undone through Git alone.
func (a *app) writable() bool {
	return a.prefs().Writable
}

// unwritable are the commands that write by the hand's choice, which a
// project that is not writable does not take. The ones of reading and
// review, as showing a diff or finding, are not here.
var unwritable = map[string]bool{
	"file.new":     true,
	"file.saveAs":  true,
	"file.rename":  true,
	"edit.undo":    true,
	"edit.redo":    true,
	"edit.cut":     true,
	"edit.replace": true,
}

// guardWritable reports whether the project is read-only, telling so
// when it is, for the actions that are explicit about writing: the
// replacements and the tree's making, naming and dropping of files.
func (a *app) guardWritable() bool {
	if a.writable() {
		return false
	}
	a.tell(note{message: locales.ReadOnlyHint()})
	return true
}

// toggleWritable turns the project's writability over. The switch is
// the project's own, so it writes the project's .mayoi/settings.json;
// a project with no file of its own, a remote one, writes the person's.
func (a *app) toggleWritable() {
	on := !a.prefs().Writable
	if fp := a.folderPrefs; fp != nil {
		p := *a.prefs()
		p.Writable = on
		if err := fp.f.Set("writable", p.Raw("writable")); err != nil {
			a.fail("%s", locales.FailSave(fp.f.Path, err.Error()))
			return
		}
		a.folderPrefsChanged()
	} else {
		a.settings.Prefs.Writable = on
		a.settings.Changed()
	}
	// The switch says what the project is now, the same words its
	// tooltip keeps.
	note := note{message: locales.WritableOff()}
	if on {
		note.message = locales.WritableOn()
	}
	a.tell(note)
}

// writableButton is the switch at the right of the main toolbar, as
// IDEA shows a file's permission with: a lock while the project is
// read-only, a pencil while it is writable, lit while it is.
func (a *app) writableButton(c *ui.Context) {
	p := a.pal
	on := a.writable()
	icon, tip := iconLock, locales.WritableOff()
	if on {
		icon, tip = iconPencil, locales.WritableOn()
	}
	b := ui.ButtonBase(c.Key("toolbar:writable")).Size(32, 32).Radius(6).
		Justify(ui.Center).AlignItems(ui.Center).Label(tip).Tooltip(tip)
	col := p.muted
	switch {
	case on:
		b.Background(p.active)
		col = p.text
	case b.Pressed(), b.Hovered():
		b.Background(p.hover)
		col = p.text
	}
	b.Transition(hoverFade)
	pressPose(b)
	b.Children(func() { ui.Icon(c, icon).FontSize(16).TextColor(col) })
	if b.Clicked() {
		a.toggleWritable()
	}
}
