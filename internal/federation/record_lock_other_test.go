//go:build !windows

package federation

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What an existing lock file answers here.
var contendedCreationError error = fs.ErrExist

// A permission error is no contention where this builds: the write is
// refused after one creation, without a wait.
func TestRecordLockPermissionIsNotContention(t *testing.T) {
	if recordLockContended(fs.ErrPermission) || recordLockContended(&os.PathError{Op: "open", Err: fs.ErrPermission}) {
		t.Fatal("permission taken for contention")
	}
	if !recordLockContended(&os.PathError{Op: "open", Err: fs.ErrExist}) {
		t.Fatal("an existing lock file is not contention")
	}
	calls := 0
	open := func(path string) (*os.File, error) {
		calls++
		return nil, &os.PathError{Op: "open", Path: path, Err: fs.ErrPermission}
	}
	problem := acquireRecordLock(filepath.Join(t.TempDir(), "x.lock"), time.Minute, open)
	if problem == nil || problem.Reason != "the lock file could not be created" || calls != 1 {
		t.Fatalf("%v %d", problem, calls)
	}
}
