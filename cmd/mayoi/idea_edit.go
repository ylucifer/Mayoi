package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. The IDEA look's rebinds of the editor's own keys
// live here, called from the prelude of editorKey in editing.go, whose
// switch stays as upstream has it.

import "github.com/egoist/mygo/ui"

// ideaEditorKey rebinds the editor's keys as IDEA's keymaps have them,
// ok when it takes the key:
//
//   - Shift+Enter opens a line below the caret's, as IDEA's does;
//   - Ctrl+D / ⌘D copies the lines of the selection down, as IDEA's
//     Duplicate Line does;
//   - Alt+Shift+Up/Down moves the lines of the selection, as IDEA's;
//   - Ctrl+Y deletes the lines of the selection, as IDEA's Windows
//     keymap has it, where upstream's would redo.
func ideaEditorKey(ev ui.InputEvent) (func(d *editor), bool) {
	m := ev.Mods
	switch {
	case ev.Key == ui.KeyEnter && m == ui.Shift:
		return func(d *editor) { insertLine(d, false) }, true
	case ev.Key == ui.KeyD && m == ui.Cmd:
		return func(d *editor) { copyLines(d, true) }, true
	case (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown) && m == ui.Alt|ui.Shift:
		return func(d *editor) { moveLines(d, ev.Key == ui.KeyDown) }, true
	case ev.Key == ui.KeyY && m == ui.Ctrl && ui.Cmd == ui.Ctrl:
		return deleteLines, true
	}
	return nil, false
}
