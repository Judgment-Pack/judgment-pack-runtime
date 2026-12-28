//go:build unix

package federation

import (
	"os"
	"syscall"
)

// recordModesChecked: on unix a record directory or file that its group or
// other users can write is refused.
const recordModesChecked = true

// syncDirectory flushes the directory, so the rename of a record over the
// last is durable before the lock is reported accepted.
func syncDirectory(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = d.Sync()
	if closeErr := d.Close(); err == nil {
		err = closeErr
	}
	return err
}

// OpenDirectoryForSync opens dir so that a caller replacing a file in it by
// a rename can flush the directory after the rename with the handle's Sync.
// It is opened before the rename, so that whether the directory can be
// flushed is known before the file is replaced: a directory that cannot be
// opened for reading (mode 0300, say) gives an error, and the caller decides
// what that means for its write. The open does not wait: a path that is a
// FIFO, which a plain open for reading would wait on until a writer came,
// is opened at once, and the caller's write then fails as it does for any
// path that is not a directory.
func OpenDirectoryForSync(dir string) (*os.File, error) {
	return os.OpenFile(dir, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
