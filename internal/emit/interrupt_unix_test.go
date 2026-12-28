//go:build unix

package emit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/emit/emittest"
)

// sleepPids waits for the sleep emitter's pid file in root and returns the
// pids it holds, each ended when the test ends if it is still running.
func sleepPids(t *testing.T, root string) []int {
	t.Helper()
	path := filepath.Join(root, "pids.txt")
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.HasSuffix(string(data), "\n") {
			var pids []int
			for _, field := range strings.Fields(string(data)) {
				if pid, err := strconv.Atoi(field); err == nil && pid > 1 {
					pids = append(pids, pid)
				}
			}
			t.Cleanup(func() {
				for _, pid := range pids {
					if !gone(pid) {
						_ = syscall.Kill(pid, syscall.SIGKILL)
					}
				}
			})
			return pids
		}
		if time.Now().After(deadline) {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// An interrupt while the emitter runs ends it, and the run is refused with
// EMIT-INTERRUPTED, not EMIT-PROCESS: the emitter neither failed nor ran out
// of time. Of two environments, the second is not run, and the refusal is
// reported once, at /command.
func TestAnInterruptDuringTheRunIsNotAProcessFailure(t *testing.T) {
	root := testRepo(t)
	// The emitter writes its pid and its child's, relative to the root.
	m := mustManifest(t, manifestDoc([]string{"sleep", "pids.txt"}, map[string]any{"environments": "each"}))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	found := make(chan []int, 1)
	go func() {
		pids := sleepPids(t, root)
		cancel() // as an interrupt to jpack does
		found <- pids
	}()
	report := Emit(ctx, m, nil, Inputs{Registry: testRegistry(t)}, Options{Root: root, Timeout: time.Minute})
	if pids := <-found; len(pids) != 2 {
		t.Fatalf("pids %v, report: %s", pids, reportJSON(t, report))
	}
	if report.Outcome == OutcomeWritten || len(report.Runs) != 1 || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-INTERRUPTED@/command"}) {
		t.Fatalf("report: %s", reportJSON(t, report))
	}
}

// An emitter killed at its time limit is EMIT-PROCESS though an interrupt
// came before the outcome was decided: the limit ended it.
func TestAnInterruptAfterTheTimeLimitIsStillAProcessFailure(t *testing.T) {
	root := testRepo(t)
	ctx, runs := interruptAfterWait(t, false)
	m := mustManifest(t, manifestDoc([]string{"sleep", "pids.txt"}, map[string]any{"environments": "all"}))
	report := Emit(ctx, m, nil, Inputs{Registry: testRegistry(t)}, Options{Root: root, Timeout: 3 * time.Second})
	if pids := sleepPids(t, root); len(pids) != 2 {
		t.Fatalf("pids %v, report: %s", pids, reportJSON(t, report))
	}
	if *runs != 1 || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-PROCESS@/command"}) {
		t.Fatalf("runs %d, report: %s", *runs, reportJSON(t, report))
	}
}

// helperState runs this test binary as the emitter in mode and returns its
// wait status, after SIGKILL when kill is set.
func helperState(t *testing.T, kill bool, mode ...string) *os.ProcessState {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, append([]string{emittest.Switch}, mode...)...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if kill {
		_ = cmd.Process.Kill()
	}
	_ = cmd.Wait()
	return cmd.ProcessState
}

// What ended the emitter decides whether the run was interrupted: the wait
// status and the first cause that ended the run's context, not the kill
// alone. exec can send the kill once the emitter has exited by itself (here,
// 3) and before Wait has noticed; that emitter is EMIT-PROCESS. A cause that
// comes after the time limit or the output bound does not replace it.
func TestTheInterruptIsDecidedByTheWaitStatusAndTheFirstCause(t *testing.T) {
	killed := helperState(t, true, "sleep-child")
	exited := helperState(t, false, "exit", "3")
	if !endedByKill(killed) || endedByKill(exited) {
		t.Fatalf("killed %v, exited %v", killed, exited)
	}
	interruptedRun := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		run, _, stop := runContext(ctx, time.Minute)
		t.Cleanup(stop)
		cancel()
		return run
	}
	limitedRun := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		run, _, stop := runContext(ctx, time.Nanosecond)
		t.Cleanup(stop)
		<-run.Done()
		cancel()
		return run
	}
	boundedRun := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		run, overflow, stop := runContext(ctx, time.Minute)
		t.Cleanup(stop)
		overflow()
		cancel()
		return run
	}
	cases := map[string]struct {
		killSent bool
		state    *os.ProcessState
		run      context.Context
		want     bool
	}{
		"killed by the interrupt":         {true, killed, interruptedRun(), true},
		"exited before the kill was sent": {true, exited, interruptedRun(), false},
		"killed at the time limit":        {true, killed, limitedRun(), false},
		"killed at the output bound":      {true, killed, boundedRun(), false},
		"no kill sent":                    {false, killed, interruptedRun(), false},
		"no wait status":                  {true, nil, interruptedRun(), false},
	}
	for name, c := range cases {
		if got := interrupted(c.killSent, c.state, c.run); got != c.want {
			t.Errorf("%s: interrupted %v, want %v", name, got, c.want)
		}
	}
}

// cutByTheKill runs the cut emitter, under environments "all" (one run, the
// last) or "each" (two, the first of which is cut), with the run's kill sent
// for an interrupt once the emitter's leader has exited 0 by itself, as exec
// can send it before Wait has noticed the exit: the kill then ends only the
// group member that still holds standard output, which has written the start
// of a response (all of an empty one with whole). Each step is told by a
// FIFO in the repository that one side holds (emittest.Hold) and the other
// awaits (emittest.AwaitHold), held until the awaiting side is past it;
// nothing is killed but the emitter's group, by the run.
func cutByTheKill(t *testing.T, environments string, whole bool) *Report {
	t.Helper()
	root := testRepo(t)
	for _, name := range []string{"ready.fifo", "exit.fifo", "gone.fifo"} {
		if err := syscall.Mkfifo(filepath.Join(root, name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	kills := 0
	saved := beforeKill
	beforeKill = func() {
		kills++
		if kills > 1 {
			return
		}
		// The leader exits 0 once exit.fifo is held, which it stays until
		// the member holds gone.fifo, as it does once the leader has
		// exited. The bound only keeps a failing emitter from holding the
		// test.
		exit, err := emittest.Hold(filepath.Join(root, "exit.fifo"))
		if err != nil {
			t.Error(err)
			return
		}
		defer exit.Close()
		done := make(chan error, 1)
		go func() { done <- emittest.AwaitHold(filepath.Join(root, "gone.fifo")) }()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(30 * time.Second):
			t.Error("the emitter's leader did not exit at the interrupt")
		}
	}
	t.Cleanup(func() { beforeKill = saved })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		// The leader holds this until it exits, from once the member has
		// written.
		_ = emittest.AwaitHold(filepath.Join(root, "ready.fifo"))
		cancel() // as an interrupt to jpack does
	}()
	mode := []string{"cut", "exit.fifo", "gone.fifo", "ready.fifo"}
	if whole {
		mode = append(mode, "whole")
	}
	m := mustManifest(t, manifestDoc(mode, map[string]any{"environments": environments}))
	report := Emit(ctx, m, nil, Inputs{Registry: testRegistry(t)}, Options{Root: root, Timeout: time.Minute})
	if kills != 1 || len(report.Runs) != 1 {
		t.Fatalf("kills %d, report: %s", kills, reportJSON(t, report))
	}
	return report
}

// On the last environment, a response the run's own kill cut, sent for an
// interrupt once the emitter's leader had exited 0 by itself, is refused with
// EMIT-INTERRUPTED as well as the EMIT-RESPONSE of what was read, as on an
// earlier environment (#478).
func TestAResponseCutByTheInterruptsKillOnTheLastEnvironmentIsInterrupted(t *testing.T) {
	report := cutByTheKill(t, "all", false)
	if report.Outcome != OutcomeNotWritten || report.Exit() != ExitNotDone || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-INTERRUPTED@/command", "EMIT-RESPONSE@"}) {
		t.Fatalf("report: %s", reportJSON(t, report))
	}
}

// On an earlier environment the same cut is reported as it was: the
// response's EMIT-RESPONSE, and EMIT-INTERRUPTED once; the next environment
// does not run.
func TestAResponseCutByTheInterruptsKillOnAnEarlierEnvironmentIsInterrupted(t *testing.T) {
	report := cutByTheKill(t, "each", false)
	if report.Outcome != OutcomeNotWritten || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-INTERRUPTED@/command", "EMIT-RESPONSE@"}) {
		t.Fatalf("report: %s", reportJSON(t, report))
	}
}

// A whole response, read though the interrupt's kill ended what the leader
// left in its group, is kept: the run is refused with EMIT-INTERRUPTED alone,
// before its write.
func TestAWholeResponseBeforeTheInterruptsKillIsKept(t *testing.T) {
	report := cutByTheKill(t, "all", true)
	if report.Outcome != OutcomeNotWritten || report.Runs[0].ResponseDigest == "" || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-INTERRUPTED@/command"}) {
		t.Fatalf("report: %s", reportJSON(t, report))
	}
}

// A FIFO that is held tells its step to a side whose open comes after the
// holder's, and to one whose open is made again, as a blocked open is when
// a signal reaches it as its partner wakes it, on macOS (#508): each such
// open returns while the FIFO is held.
func TestAHeldFIFOIsSeenByAnOpenMadeAfterIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "step.fifo")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	held, err := emittest.Hold(path)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	done := make(chan error, 1)
	go func() {
		for range 2 {
			if err := emittest.AwaitHold(path); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("an open made after the FIFO was held did not return")
	}
}

// A response that does not parse, with no interrupt, is EMIT-RESPONSE alone.
func TestACutResponseWithNoInterruptIsAResponseFailure(t *testing.T) {
	report := echoHost(t, testRepo(t), `{"emitResponseVersion":"1.0.0","files":[`, false, nil)
	if report.Outcome != OutcomeNotWritten || !slices.Equal(codes(report.Diagnostics), []string{"EMIT-RESPONSE@"}) {
		t.Fatalf("report: %s", reportJSON(t, report))
	}
}
