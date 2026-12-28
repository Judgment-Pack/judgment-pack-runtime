//go:build !windows

package federation

import (
	"errors"
	"io/fs"
)

// recordLockContended says whether a failed creation of the lock file means
// another verifier holds it. Where this builds, only an existing file does: a
// permission error is a refusal, not a wait.
func recordLockContended(err error) bool {
	return errors.Is(err, fs.ErrExist)
}
