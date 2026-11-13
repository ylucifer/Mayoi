//go:build !windows

package main

// hideConsole does nothing: a program the Finder, the Dock or a
// double-click starts elsewhere is never given a console of its own to
// close.
func hideConsole() {}
