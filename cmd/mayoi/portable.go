package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. It makes the app portable: its settings and
// window state travel in a data folder beside the executable, instead
// of the user profile's.

import (
	"os"
	"path/filepath"
)

// dataDirName is the name of the folder beside the executable that makes
// the app portable.
const dataDirName = "data"

// dataDir is the folder Mayoi keeps its settings and window state in:
// MAYOI_DATA_DIR when set, else the data folder beside the executable for
// a portable app, else Mayoi's own in the user profile.
func dataDir() string {
	if dir := os.Getenv("MAYOI_DATA_DIR"); dir != "" {
		return dir
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return portableDataDir(exe)
}

// portableDataDir is the data folder beside the executable exe, when it
// has one, else "". A folder of the name that is there already makes the
// app portable, so that an installed one keeps the user profile's.
func portableDataDir(exe string) string {
	dir := filepath.Join(filepath.Dir(exe), dataDirName)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return ""
}
