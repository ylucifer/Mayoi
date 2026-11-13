package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// hideConsole closes the console Windows gives a program that starts
// without one, which a development build double-clicked in the Explorer
// shows: Mayoi is a windowed app, and a release build, a GUI executable,
// is never given one. A console the terminal Mayoi was started from, the
// mayoi command's too, is shared with it and stays, for what Mayoi says
// there.
func hideConsole() {
	if commandLine() {
		return
	}
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	if hwnd, _, _ := kernel32.NewProc("GetConsoleWindow").Call(); hwnd == 0 {
		return
	}
	// The console is Mayoi's own when it is the only process attached to
	// it, as the Explorer's double-click makes it; one a terminal made has
	// the shell attached too.
	var ids [2]uint32
	if n, _, _ := kernel32.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids))); n != 1 {
		return
	}
	kernel32.NewProc("FreeConsole").Call()
}
