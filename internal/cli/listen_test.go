package cli

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Listen takes the socket over a file a crashed app left, and says why
// when what it left cannot be removed.
func TestListenLeftover(t *testing.T) {
	dir, err := os.MkdirTemp("", "cli")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := SocketPath(dir)
	if err := os.WriteFile(sock, []byte("left"), 0o600); err != nil {
		t.Fatal(err)
	}
	ln, err := Listen(sock)
	if err != nil {
		t.Fatalf("leftover file: %v", err)
	}
	ln.Close()

	stuck := filepath.Join(dir, "stuck.sock")
	if err := os.Mkdir(stuck, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stuck, "held"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(stuck); err == nil || !strings.Contains(err.Error(), "crashed app") {
		t.Errorf("stuck: %v", err)
	}
}
