//go:build windows

package federation

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"testing"
)

// What a lock file whose delete is pending answers on Windows.
var contendedCreationError error = syscall.ERROR_ACCESS_DENIED

func TestRecordLockContendedOnWindows(t *testing.T) {
	for _, row := range []struct {
		name string
		err  error
		want bool
	}{
		{"exists", fs.ErrExist, true},
		{"file exists", syscall.ERROR_FILE_EXISTS, true},
		{"access denied", syscall.ERROR_ACCESS_DENIED, true},
		{"sharing violation", errorSharingViolation, true},
		{"access denied in a path error", &os.PathError{Op: "open", Path: "x.lock", Err: syscall.ERROR_ACCESS_DENIED}, true},
		{"sharing violation wrapped", fmt.Errorf("create: %w", &os.PathError{Op: "open", Path: "x.lock", Err: errorSharingViolation}), true},
		{"path not found", syscall.ERROR_PATH_NOT_FOUND, false},
		{"plain error", errors.New("other"), false},
	} {
		if got := recordLockContended(row.err); got != row.want {
			t.Errorf("%s: %v, want %v", row.name, got, row.want)
		}
	}
}
