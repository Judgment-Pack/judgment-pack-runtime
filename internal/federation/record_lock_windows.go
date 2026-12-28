//go:build windows

package federation

import (
	"errors"
	"io/fs"
	"syscall"
)

// errorSharingViolation is ERROR_SHARING_VIOLATION (32), which package
// syscall does not name.
const errorSharingViolation syscall.Errno = 32

// recordLockContended says whether a failed creation of the lock file means
// another verifier holds it or is removing it. An existing file does. So do
// the two answers Windows gives while the file is still there in another
// form: ERROR_ACCESS_DENIED, for a file whose delete is pending until the
// handle that removes it is closed, and ERROR_SHARING_VIOLATION, for one
// another handle has open without sharing. Neither is "exists", and both
// pass once that verifier is done. A denial that does not pass ends with the
// wait, and is then reported as a lock file that could not be created.
func recordLockContended(err error) bool {
	if errors.Is(err, fs.ErrExist) {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == syscall.ERROR_ACCESS_DENIED || errno == errorSharingViolation
	}
	return false
}
