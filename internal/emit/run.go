package emit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RunOptions are the conditions of one emitter run.
type RunOptions struct {
	// Root is the repository root, the run's working directory. It must be
	// an absolute path with no symbolic link in it (see RealRoot).
	Root string
	// Timeout is the wall-clock limit; zero is DefaultTimeout.
	Timeout time.Duration
	// Environ is the host's environment, where PATH and the manifest's env
	// names are looked up; nil is os.Environ(). Nothing else of it reaches
	// the emitter.
	Environ []string
	// Override replaces a variable of the emitter's environment after it is
	// formed. It is for the conformance harness's determinism check (HOME,
	// LANG, TZ, SOURCE_DATE_EPOCH; RFC 0036 §5), never for the host.
	Override map[string]string
	// Stderr, when not nil, receives the first MaxStderrBytes of the
	// emitter's standard error after it exits (--emitter-stderr). Otherwise
	// standard error is counted and discarded.
	Stderr io.Writer
}

// RunResult is the outcome of one run: the validated response, or the
// diagnostics that refuse it.
type RunResult struct {
	// Response is the validated response, nil when the run failed.
	Response *Response
	// ResponseBytes are the bytes of a validated response, as read.
	ResponseBytes []byte
	// StderrBytes counts what the emitter wrote to standard error.
	StderrBytes int64
	// EmitterDiagnostics are those of the response, when it could be read.
	EmitterDiagnostics []EmitterDiagnostic
	// Diagnostics are the host's: EMIT-ENV-UNSET warnings, and EMIT-PROCESS
	// or EMIT-RESPONSE when the run failed, or EMIT-INTERRUPTED when ctx was
	// cancelled (jpack was interrupted) before the emitter finished. A
	// response that does not parse, read once the emitter exited 0 and the
	// run's kill was sent for the interrupt, is EMIT-RESPONSE and
	// EMIT-INTERRUPTED.
	Diagnostics []Diagnostic
	// Started says whether the emitter's process was started. A run that
	// fails before it (command[0] not found, no HOME) is EMIT-PROCESS too;
	// the conformance harness counts only started runs as the emitter's.
	Started bool
}

// afterWait is called once the emitter and its group have ended, before the
// run's outcome is decided; a test replaces it to interrupt the run there.
var afterWait = func() {}

// beforeKill is called when the run's context has ended, just before the
// kill is sent to the emitter's group; a test replaces it to have the
// emitter exit by itself there, as it can before Wait has noticed.
var beforeKill = func() {}

// waitDelay bounds how long a run waits, once the emitter has exited or been
// killed, for standard output and standard error to close.
var waitDelay = 2 * time.Second

// groupWait bounds how long a run waits, once what is left of the emitter's
// process group has been killed, for the group to be gone before its HOME is
// removed.
var groupWait = 2 * time.Second

// hostGOOS is the operating system the emitter runs on; a test sets it to
// form a Windows environment elsewhere.
var hostGOOS = runtime.GOOS

// windowsHomes are the variables a program on Windows finds its home and its
// application data by, where HOME is not read: Go's os.UserHomeDir reads
// USERPROFILE, os.UserConfigDir APPDATA and os.UserCacheDir LOCALAPPDATA.
// windowsTemps are those it finds its temporary directory by (os.TempDir).
var (
	windowsHomes = []string{"USERPROFILE", "APPDATA", "LOCALAPPDATA"}
	windowsTemps = []string{"TEMP", "TMP"}
)

// Run runs one emitter on one request and validates its response: the run
// step of `jpack emit`, which the conformance harness reuses. The emitter
// gets an environment of only PATH (its absolute directories), HOME (a fresh empty directory, removed
// afterwards), LANG=C.UTF-8, on Windows USERPROFILE, APPDATA and LOCALAPPDATA
// (HOME) and TEMP and TMP (a directory in HOME), and the manifest's env
// names that are set, which win over those; the
// repository root as its working directory; and the request on standard
// input. It runs in a process group of its own, which is killed when the time
// limit passes or standard output passes MaxResponseBytes, and once the
// emitter has exited. A process the emitter starts in a session of its own
// (setsid) escapes the group; the emitter is bounded by its environment, its
// time and its output, and is not sandboxed. No value of an env variable is
// reported, only the names of those that were unset.
func Run(ctx context.Context, m *Manifest, requestVersion string, request []byte, opts RunOptions) RunResult {
	var result RunResult
	processFailure := func(location Location) RunResult {
		result.Diagnostics = append(result.Diagnostics, diagnostic("EMIT-PROCESS", location))
		return result
	}
	environ := opts.Environ
	if environ == nil {
		environ = os.Environ()
	}
	lookup := func(name string) (string, bool) {
		// The last setting wins, as a process reading its environment sees;
		// Windows names variables without regard to case ("Path").
		value, found := "", false
		for _, item := range environ {
			if key, v, ok := strings.Cut(item, "="); ok && (key == name || runtime.GOOS == "windows" && strings.EqualFold(key, name)) {
				value, found = v, true
			}
		}
		return value, found
	}
	program, ok := resolveProgram(m.Command[0], opts.Root, lookup)
	if !ok {
		return processFailure(Location{Document: DocumentManifest, Pointer: "/command/0"})
	}
	home, err := os.MkdirTemp("", "jpack-emit-home-")
	if err != nil {
		return processFailure(Location{Document: DocumentManifest, Pointer: "/command"})
	}
	defer removeHome(home)

	env := map[string]string{"HOME": home, "LANG": "C.UTF-8"}
	order := []string{"PATH", "HOME", "LANG"}
	if hostGOOS == "windows" {
		// Windows programs find their home, application data and temporary
		// directory by these names, not HOME: each is the fresh HOME (TEMP
		// and TMP a directory in it), so nothing of the host's is passed.
		if err := os.Mkdir(filepath.Join(home, "tmp"), 0o700); err != nil {
			return processFailure(Location{Document: DocumentManifest, Pointer: "/command"})
		}
		for _, name := range windowsHomes {
			env[name] = home
			order = append(order, name)
		}
		for _, name := range windowsTemps {
			env[name] = filepath.Join(home, "tmp")
			order = append(order, name)
		}
	}
	if path, ok := lookup("PATH"); ok {
		// Only absolute directories, as command[0] is looked up: an empty or
		// relative entry would have the emitter's own lookups search the
		// repository.
		var dirs []string
		for _, dir := range filepath.SplitList(path) {
			if dir != "" && filepath.IsAbs(dir) {
				dirs = append(dirs, dir)
			}
		}
		env["PATH"] = strings.Join(dirs, string(os.PathListSeparator))
	}
	for i, name := range m.Env {
		value, ok := lookup(name)
		if !ok {
			result.Diagnostics = append(result.Diagnostics, diagnostic("EMIT-ENV-UNSET", Location{Document: DocumentManifest, Pointer: "/env/" + strconv.Itoa(i), Variable: name}))
			continue
		}
		// A name the manifest lists (upper case, as the manifest admits
		// them) wins over one the host set, as one setting.
		if _, set := env[name]; !set {
			order = append(order, name)
		}
		env[name] = value
	}
	overrides := make([]string, 0, len(opts.Override))
	for name := range opts.Override {
		overrides = append(overrides, name)
	}
	slices.Sort(overrides)
	for _, name := range overrides {
		if _, listed := env[name]; !listed {
			order = append(order, name)
		}
		env[name] = opts.Override[name]
	}
	var childEnv []string
	for _, name := range order {
		if value, ok := env[name]; ok {
			childEnv = append(childEnv, name+"="+value)
		}
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	runCtx, overflow, stop := runContext(ctx, timeout)
	defer stop()
	stdout := &capture{limit: maxResponseBytes, overflow: overflow}
	stderr := &capture{limit: maxStderrBytes}
	cmd := exec.CommandContext(runCtx, program, m.Command[1:]...)
	cmd.Args[0] = m.Command[0]
	cmd.Dir = opts.Root
	cmd.Env = childEnv
	cmd.Stdin = bytes.NewReader(request)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = waitDelay
	ownProcessGroup(cmd)
	markInherited()
	// killSent records that the run's context ended and the kill reached
	// the group. exec calls Cancel at most once, and Wait returns only after
	// it has. It is not alone what ended the emitter: exec can call Cancel
	// after the emitter has exited by itself, before Wait has noticed.
	// interruptKill records, as the kill is sent, that it reached the group
	// and was sent for the caller's interrupt, not at the time limit or the
	// output bound.
	killSent, interruptKill := false, false
	cmd.Cancel = func() error {
		beforeKill()
		err := killProcessGroup(cmd.Process)
		killSent = err == nil
		interruptKill = killSent && interruptCause(runCtx)
		return err
	}
	if err = cmd.Start(); err == nil {
		result.Started = true
		err = cmd.Wait()
	}
	// Whatever the emitter started and left running is in its process group,
	// which is ended once the emitter has exited, whether or not it still
	// holds the emitter's output open. A child that leaves the group (setsid)
	// is out of reach.
	endProcessGroup(cmd.Process)
	// HOME is removed (deferred above) only once the group is gone, or the
	// wait is over, so that nothing of the group writes into it afterwards.
	waitProcessGroup(cmd.Process, groupWait)
	afterWait()
	result.StderrBytes = stderr.total
	if opts.Stderr != nil {
		_, _ = opts.Stderr.Write(stderr.kept())
	}
	// What ended the emitter decides, not whether ctx is done by now: an
	// interrupt that comes once the emitter has ended changes nothing.
	exitedZero := cmd.ProcessState != nil && cmd.ProcessState.Success()
	byInterrupt := killSent && interruptCause(runCtx)
	switch {
	case stdout.overflowed():
		result.Diagnostics = append(result.Diagnostics, diagnostic("EMIT-RESPONSE", Location{Document: DocumentResponse}))
		return result
	case exitedZero && (err == nil || byInterrupt):
		// The emitter exited 0 by itself; an interrupt that came after
		// reached only what it left in its group. Its response is read.
	case interrupted(killSent, cmd.ProcessState, runCtx) || !result.Started && ctx.Err() != nil && errors.Is(err, ctx.Err()):
		// jpack was interrupted, and ended the emitter, or never started
		// it.
		result.Diagnostics = append(result.Diagnostics, diagnostic("EMIT-INTERRUPTED", Location{Document: DocumentManifest, Pointer: "/command"}))
		return result
	case err != nil:
		// The emitter failed to start, exited non-zero, or was killed at
		// its time limit (err is then the deadline).
		return processFailure(Location{Document: DocumentManifest, Pointer: "/command"})
	}
	data := stdout.kept()
	response, findings := ParseResponse(data, requestVersion, request, m)
	if response != nil {
		result.EmitterDiagnostics = response.Diagnostics
	}
	if len(findings) > 0 {
		result.Diagnostics = append(result.Diagnostics, findings...)
		if interruptKill {
			// The emitter exited 0, and the run's own kill, sent for the
			// interrupt, then ended what was left of its group: a response
			// that does not parse may be one the kill cut, so the interrupt
			// is reported with it (#478). One the emitter wrote malformed
			// itself, in the same moment, is reported under both codes.
			result.Diagnostics = append(result.Diagnostics, diagnostic("EMIT-INTERRUPTED", Location{Document: DocumentManifest, Pointer: "/command"}))
		}
		return result
	}
	result.Response = response
	result.ResponseBytes = data
	return result
}

// The causes that end a run's context other than ctx: the time limit and
// the output bound. Whatever else ends it is ctx's own cause, an interrupt
// or a cause the caller set.
var (
	errTimeLimit   = errors.New("the emitter's time limit was reached")
	errOutputBound = errors.New("the emitter's output passed its bound")
)

// runContext is the context one emitter run is killed by: done when ctx is,
// at the time limit (errTimeLimit), or when overflow is called
// (errOutputBound), whichever comes first. Its cause is the first one and
// does not change after.
func runContext(ctx context.Context, timeout time.Duration) (run context.Context, overflow, stop func()) {
	limited, stopLimit := context.WithTimeoutCause(ctx, timeout, errTimeLimit)
	run, cancel := context.WithCancelCause(limited)
	return run, func() { cancel(errOutputBound) }, func() { cancel(nil); stopLimit() }
}

// interruptCause says whether runCtx was first ended by ctx, the run's
// caller, rather than by the time limit or the output bound.
func interruptCause(runCtx context.Context) bool {
	if runCtx.Err() == nil {
		return false
	}
	cause := context.Cause(runCtx)
	return !errors.Is(cause, errTimeLimit) && !errors.Is(cause, errOutputBound)
}

// interrupted says whether jpack's interrupt ended the emitter: the kill was
// sent, the wait status is the kill's, not the emitter's own exit (exec can
// send the kill once the emitter has exited, before Wait has noticed), and
// the run's context was first ended by the caller.
func interrupted(killSent bool, state *os.ProcessState, runCtx context.Context) bool {
	return killSent && state != nil && endedByKill(state) && interruptCause(runCtx)
}

// removeHome removes the emitter's HOME. An emitter may have taken the
// owner's bits from a directory in it, which RemoveAll then cannot list or
// empty, so when the first removal fails every directory left is given back
// the owner's bits and the removal is tried once more. The walk does not
// follow a symbolic link.
func removeHome(home string) {
	if os.RemoveAll(home) == nil {
		return
	}
	_ = filepath.WalkDir(home, func(full string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			_ = os.Chmod(full, 0o700)
		}
		return nil
	})
	_ = os.RemoveAll(home)
}

// resolveProgram finds command's first item: a name with no "/" on the host's
// PATH, absolute directories only, as the emitter is given it; or a path
// relative to the repository root that, with its links resolved, stays inside
// it. It never resolves a name against the working directory.
func resolveProgram(name, root string, lookup func(string) (string, bool)) (string, bool) {
	if !strings.Contains(name, "/") {
		// Windows has no executable bit: a program there is a regular file
		// whose name ends in one of PATHEXT's extensions, which may be left
		// off the name.
		names := []string{name}
		if runtime.GOOS == "windows" {
			extensions, ok := lookup("PATHEXT")
			if !ok {
				extensions = ".COM;.EXE;.BAT;.CMD"
			}
			names = names[:0]
			for _, extension := range filepath.SplitList(extensions) {
				if extension == "" {
					continue
				}
				if strings.HasSuffix(strings.ToLower(name), strings.ToLower(extension)) {
					names = append(names, name)
				}
				names = append(names, name+extension)
			}
		}
		path, _ := lookup("PATH")
		for _, dir := range filepath.SplitList(path) {
			if dir == "" || !filepath.IsAbs(dir) {
				continue
			}
			for _, candidate := range names {
				candidate = filepath.Join(dir, candidate)
				if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && (runtime.GOOS == "windows" || info.Mode().Perm()&0o111 != 0) {
					return candidate, true
				}
			}
		}
		return "", false
	}
	candidate := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(name, "./")))
	real, err := filepath.EvalSymlinks(candidate)
	if err != nil || !within(root, real) {
		return "", false
	}
	info, err := os.Stat(real)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return real, true
}

// within says whether path is root or below it; both are cleaned absolute
// paths.
func within(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

// RealRoot returns the absolute repository root with its symbolic links
// resolved, the form RunOptions.Root and the host take. The resolved root
// must itself read as a directory, not through a link: on Windows a junction
// survives EvalSymlinks and reads as irregular (linkLike), and a walk from it
// would never go below it, so owned files on disk would go unseen.
func RealRoot(root string) (string, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		// On Windows a junction among the ancestors can fail EvalSymlinks
		// itself (Go reads it as irregular, not a directory): the refusal
		// then names the junction, not the resolution's error.
		if dir, found := reparseAncestor(absolute); found {
			return "", fmt.Errorf("%w: %s", ErrRootReparse, dir)
		}
		return "", err
	}
	info, err := rootLstat(real)
	if err != nil {
		return "", err
	}
	if !rootIsDirectory(info.Mode()) {
		return "", errors.New("emit: the repository root is not a directory, or is a junction or other reparse point")
	}
	// EvalSymlinks resolves symbolic links but leaves a Windows junction or
	// other reparse point among the root's ancestors, through which the
	// host's walk and writes would fail partway. Such a root is refused, not
	// resolved.
	for dir := real; filepath.Dir(dir) != dir; {
		dir = filepath.Dir(dir)
		info, err := rootLstat(dir)
		if err != nil {
			return "", err
		}
		if linkLike(info.Mode()) {
			return "", fmt.Errorf("%w: %s", ErrRootReparse, dir)
		}
	}
	return real, nil
}

// reparseAncestor finds, from the volume root down, the first ancestor of the
// absolute path that is a junction or another reparse point (irregular). A
// symbolic link is not one: EvalSymlinks follows it, so it is not why the
// resolution failed (macOS's /var is such a link). It stops at the first
// ancestor it cannot read.
func reparseAncestor(absolute string) (string, bool) {
	var ancestors []string
	for dir := absolute; filepath.Dir(dir) != dir; {
		dir = filepath.Dir(dir)
		ancestors = append(ancestors, dir)
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		info, err := rootLstat(ancestors[i])
		if err != nil {
			return "", false
		}
		if info.Mode()&fs.ModeIrregular != 0 {
			return ancestors[i], true
		}
	}
	return "", false
}

// ErrRootReparse is RealRoot's refusal of a root whose path passes through a
// junction or other reparse point.
var ErrRootReparse = errors.New("emit: the repository root's path passes through a junction or other reparse point")

// rootLstat is os.Lstat; a test replaces it.
var rootLstat = os.Lstat

// rootIsDirectory says whether a root's own mode, not followed, is a
// directory's.
func rootIsDirectory(mode fs.FileMode) bool { return mode.IsDir() && !linkLike(mode) }

// linkLike says whether a mode is a symbolic link's, or irregular, as Go
// reads a Windows junction and other reparse points: either may lead out of
// the tree, so neither is walked through.
func linkLike(mode fs.FileMode) bool { return mode&(fs.ModeSymlink|fs.ModeIrregular) != 0 }

// capture keeps the first limit bytes written to it and counts the rest.
// Past the limit it calls overflow once, when set.
type capture struct {
	mu       sync.Mutex
	limit    int
	buffer   []byte
	total    int64
	overflow func()
	over     bool
}

func (c *capture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total += int64(len(p))
	if room := c.limit - len(c.buffer); room > 0 {
		c.buffer = append(c.buffer, p[:min(room, len(p))]...)
	}
	if c.total > int64(c.limit) && !c.over {
		c.over = true
		if c.overflow != nil {
			c.overflow()
		}
	}
	return len(p), nil
}

func (c *capture) kept() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buffer
}

func (c *capture) overflowed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.over
}
