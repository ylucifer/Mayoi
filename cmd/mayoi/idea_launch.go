package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It starts the app the IDEA look's way, from the
// prelude of launch in main.go.

import "slices"

// ideaLaunch starts with the welcome page alone, the folders opened
// last listed on it, instead of the windows of the last session. The
// files the app was given open in the welcome window.
func (m *mayoi) ideaLaunch(files []string) {
	// None of the last session's work: its windows are let go as ones
	// that closed, keeping their folders' sessions, which the next
	// window to open one of the recent folders gets back.
	last := slices.Clone(m.s.Windows)
	m.openBlankWindow()
	for _, w := range last {
		m.s.Forget(w)
	}
	// The files it was given open in the welcome window.
	for _, p := range files {
		m.openFile(p)
	}
}
