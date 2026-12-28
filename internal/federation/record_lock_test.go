package federation

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A creation that answers "another verifier holds it" once, in the form this
// platform gives, waits and then takes the lock; the record is written.
func TestRecordWaitsOutAContendedLockCreation(t *testing.T) {
	store := NewRecordStore(filepath.Join(t.TempDir(), "records"))
	_, lock, _ := store.paths(recordID)
	if err := os.MkdirAll(store.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	open := func(path string) (*os.File, error) {
		calls++
		if calls == 1 {
			return nil, &os.PathError{Op: "open", Path: path, Err: contendedCreationError}
		}
		return createRecordLock(path)
	}
	if problem := acquireRecordLock(lock, time.Minute, open); problem != nil {
		t.Fatalf("%v", problem)
	}
	if calls != 2 {
		t.Fatalf("%d creations", calls)
	}
	if _, err := os.Lstat(lock); err != nil {
		t.Fatal("the lock file is not there")
	}
}

// An error that is no contention ends the wait at once, on every platform.
func TestRecordLockCreationOtherErrorFailsAtOnce(t *testing.T) {
	calls := 0
	open := func(path string) (*os.File, error) {
		calls++
		return nil, &os.PathError{Op: "open", Path: path, Err: errors.New("disk on fire")}
	}
	problem := acquireRecordLock(filepath.Join(t.TempDir(), "x.lock"), time.Minute, open)
	if problem == nil || problem.Reason != "the lock file could not be created" || calls != 1 {
		t.Fatalf("%v %d", problem, calls)
	}
}
