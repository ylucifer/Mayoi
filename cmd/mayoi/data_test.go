package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The data folder beside the executable makes the app portable: it is the
// data folder when one is there, and none when there is none, or the name
// is a file's, not a folder's.
func TestPortableDataDir(t *testing.T) {
	root := t.TempDir()
	if dir := portableDataDir(filepath.Join(root, "Mayoi.exe")); dir != "" {
		t.Errorf("no data folder: got %q", dir)
	}
	data := filepath.Join(root, "data")
	os.MkdirAll(data, 0o755)
	if dir := portableDataDir(filepath.Join(root, "Mayoi.exe")); dir != data {
		t.Errorf("portable: got %q, want %q", dir, data)
	}
	os.RemoveAll(data)
	os.WriteFile(data, []byte("x"), 0o644)
	if dir := portableDataDir(filepath.Join(root, "Mayoi.exe")); dir != "" {
		t.Errorf("a file of the name: got %q", dir)
	}
}
