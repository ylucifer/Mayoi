package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It holds the shortcuts the IDEA look gives the
// commands, as data rather than code, which docs/IDEA_PLAN.md §4.2 and
// §6.2 tell: platformAccel reads them, and the command list of
// commands.go keeps upstream's, read only where the look has none.

// ideaAccelsMac are the shortcuts of commands under the IDEA look on
// macOS, as OpenIDEA's intellij-macos.ts has IDEA's keymap: a command
// named with "" takes none, as IDEA leaves indent and outdent to Tab and
// Shift+Tab, which frees ⌘[ and ⌘] for Back and Forward.
var ideaAccelsMac = map[string]string{
	"sel.indent":          "",
	"sel.outdent":         "",
	"edit.replace":        "CmdOrCtrl+R",
	"edit.replaceInFiles": "Shift+CmdOrCtrl+R",
	"go.back":             "CmdOrCtrl+[",
	"go.forward":          "CmdOrCtrl+]",
	"file.copyPath":       "CmdOrCtrl+Shift+C",
	"git.commit":          "CmdOrCtrl+K",
	"git.pull":            "CmdOrCtrl+T",
}

// ideaAccelsWin are the shortcuts of commands under the IDEA look on
// Windows and Linux, as OpenIDEA's intellij-windows.ts has IDEA's Windows
// keymap.
var ideaAccelsWin = map[string]string{
	"file.newWindow":      "",
	"file.new":            "Alt+Insert",
	"file.openRecent":     "Ctrl+E",
	"file.close":          "Ctrl+F4",
	"edit.replace":        "Ctrl+R",
	"edit.replaceInFiles": "Ctrl+Shift+R",
	"sel.deleteLine":      "Ctrl+Y",
	"go.quickOpen":        "Ctrl+Shift+N",
	"go.commands":         "Ctrl+Shift+A",
	"go.back":             "Ctrl+Alt+Left",
	"go.forward":          "Ctrl+Alt+Right",
	"view.terminal":       "Alt+F12",
	"git.commit":          "Ctrl+K",
	"git.pull":            "Ctrl+T",
	"file.copyPath":       "Ctrl+Shift+C",
}

// ideaAccel is a command's accelerator under the IDEA look, ok when the
// look has one of its own, as "" when it takes upstream's away.
func ideaAccel(id string) (accel string, ok bool) {
	if !ideaLayout {
		return "", false
	}
	if macKeys() {
		accel, ok = ideaAccelsMac[id]
		return accel, ok
	}
	accel, ok = ideaAccelsWin[id]
	return accel, ok
}

// ideaViewKeys are the keys of the commands the view takes itself, under
// the IDEA look: the palette and the settings show them, and ideaEditorKey
// takes them in the editor. Upstream's viewKeys stands where the look has
// none.
var ideaViewKeys = map[string]string{
	"sel.moveUp":   "Alt+Shift+Up",
	"sel.moveDown": "Alt+Shift+Down",
	// IDEA copies a line below with ⌘D and has no key for copying one
	// above: the look takes ⌥⇧↑ from Copy Line Up for Move Line Up.
	"sel.copyUp":   "",
	"sel.copyDown": "CmdOrCtrl+D",
}

// viewAccel is a key of a command the view takes itself, the IDEA look's
// when it has one.
func viewAccel(id string) string {
	if ideaLayout {
		if k, ok := ideaViewKeys[id]; ok {
			return k
		}
	}
	return viewKeys[id]
}
