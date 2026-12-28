//go:build unix

package cli

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// makeFIFO makes a FIFO in a fresh directory and returns its path.
func makeFIFO(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A replaced file whose directory path is a FIFO fails at once, as it did
// before the directory was opened for its flush: the open must not wait for
// a writer that never comes.
func TestReplaceFileDoesNotWaitOnAFIFOInPlaceOfTheDirectory(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "ff")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- replaceFile(filepath.Join(fifo, "summary.json"), []byte("new\n")) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a file was reported written under a FIFO")
		}
	case <-time.After(5 * time.Second):
		// Free the goroutine: a writer lets the waiting open return.
		if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		t.Fatal("replaceFile waited on a FIFO in place of its directory")
	}
}
