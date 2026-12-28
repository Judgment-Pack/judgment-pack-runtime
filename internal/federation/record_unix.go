//go:build unix

package federation

import "os"

// recordModesChecked: on unix a record directory or file that its group or
// other users can write is refused.
const recordModesChecked = true

// SyncDirectory flushes the directory, so a rename into it is durable: the
// rename of a record over the last before the lock is reported accepted, and
// of a file jpack writes by a temporary file and a rename.
func SyncDirectory(dir string) error {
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
