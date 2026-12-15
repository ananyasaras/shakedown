// Package experiment runs paired baseline/stressed trials of one test.
package experiment

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ananyasaras/shakedown/internal/cgroup"
	"github.com/ananyasaras/shakedown/internal/classify"
)

// Arm names.
const (
	Baseline = "baseline"
	Stressed = "stressed"
)

// Config describes an experiment. It is saved next to the results.
type Config struct {
	Binary     string        `json:"binary"`  // compiled with `go test -c`
	Dir        string        `json:"dir"`     // package directory to run it in
	Package    string        `json:"package"` // import path, for test2json
	Test       string        `json:"test"`
	Signature  string        `json:"signature"`
	Quota      time.Duration `json:"quota_ns"` // CPU time per period when stressed
	Period     time.Duration `json:"period_ns"`
	GOMAXPROCS int           `json:"gomaxprocs"` // pinned in both arms
	Pairs      int           `json:"pairs"`
	Count      int           `json:"count"` // test repetitions per trial (0 means 1)
	Timeout    time.Duration `json:"timeout_ns"`
	// TestTimeout is passed as -test.timeout. Zero means a backstop of twice
	// Timeout; below Timeout, a hang ends in Go's own "test timed out" panic,
	// which a signature can match.
	TestTimeout time.Duration `json:"test_timeout_ns,omitempty"`
	Seed        uint64        `json:"seed"`
	Env         []string      `json:"env"` // the test environment, apart from ExtraEnv
	// ExtraEnv holds the caller's variables. Their values may be secrets, so
	// only the names are saved.
	ExtraEnv      []string `json:"-"`
	ExtraEnvNames []string `json:"extra_env_names,omitempty"`

	// Contention stress. Pin restricts BOTH arms to that many CPUs; Hogs busy
	// processes compete with the test on them in the stressed arm only.
	Pin        int      `json:"pin,omitempty"`
	Hogs       int      `json:"hogs,omitempty"`
	HogCommand []string `json:"hog_command,omitempty"`

	// A second build to compare with Binary. If set, the arms are "before" and
	// "after", and both run under the conditions above.
	AfterBinary string `json:"after_binary,omitempty"`
	AfterDir    string `json:"after_dir,omitempty"`
	AfterSHA256 string `json:"after_binary_sha256,omitempty"`

	// Provenance, filled in by the caller and Run.
	BinarySHA256 string            `json:"binary_sha256"`
	Host         map[string]string `json:"host,omitempty"`
}

// testEnv is the whole environment of the test under study.
func (c Config) testEnv() []string { return slices.Concat(c.Env, c.ExtraEnv) }

// Repeats is the number of times each trial runs the test.
func (c Config) Repeats() int { return max(c.Count, 1) }

// hogWarmup lets the competing processes get going before the test starts.
const hogWarmup = 50 * time.Millisecond

func (c Config) testTimeout() time.Duration {
	if c.TestTimeout > 0 {
		return c.TestTimeout
	}
	return 2 * c.Timeout
}

// Group is the cgroup of one trial.
type Group interface {
	Attach(*syscall.SysProcAttr)
	Verify(pid int) (string, error)
	Max() (string, error)
	Stat() (map[string]int64, error)
	Kill() error
	Close() error
}

// Sandbox makes trial cgroups. The real one is a delegated cgroup; tests use
// a fake.
type Sandbox interface {
	New(name string, quota, period time.Duration) (Group, error)
}

// CgroupSandbox adapts a delegated cgroup to Sandbox.
type CgroupSandbox struct{ Parent *cgroup.Parent }

// New implements Sandbox.
func (c CgroupSandbox) New(name string, quota, period time.Duration) (Group, error) {
	g, err := c.Parent.New(name, quota, period)
	if err != nil {
		return nil, err // not a typed nil inside a non-nil interface
	}
	return g, nil
}

// Status values in status.json.
const (
	Running  = "running" // also what a killed harness leaves behind
	Complete = "complete"
	Aborted  = "aborted"
)

// Status says whether the results in a directory are a whole experiment.
type Status struct {
	State    string `json:"state"`
	Planned  int    `json:"planned_trials"`
	Recorded int    `json:"recorded_trials"`
	Error    string `json:"error,omitempty"`
}

// Result is one execution.
type Result struct {
	Pair     int              `json:"pair"`
	Position int              `json:"position"` // 0 if run first within the pair
	Arm      string           `json:"arm"`
	Outcome  classify.Outcome `json:"outcome"`
	ExitCode int              `json:"exit_code"`
	Start    time.Time        `json:"start"`
	WallMS   float64          `json:"wall_ms"`
	CPUMax   string           `json:"cpu_max"` // as read back from the kernel
	CPUStat  map[string]int64 `json:"cpu_stat"`
	Cgroup   string           `json:"cgroup"` // from /proc/<pid>/cgroup
	CPUs     string           `json:"cpus_allowed,omitempty"`
	// TestCPUMS is the test process's own CPU time. cpu.stat also counts the
	// competing processes, so the difference shows how much they ran.
	TestCPUMS float64 `json:"test_cpu_ms"`
	Log       string  `json:"log"` // raw output, relative to the result directory
}

// Run executes cfg.Pairs pairs one trial at a time and writes config.json,
// status.json, results.jsonl and logs/ into outDir, which must not already
// exist. status.json says "complete" only if every planned trial was recorded.
func Run(ctx context.Context, sandbox Sandbox, cfg Config, outDir string, progress func(Result)) (all []Result, err error) {
	sig, err := regexp.Compile(cfg.Signature)
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}
	if cfg.Comparing() && cfg.AfterDir == "" {
		cfg.AfterDir = cfg.Dir
	}
	for _, arm := range cfg.arms() {
		binary, dir := cfg.build(arm)
		bin, err := os.ReadFile(binary)
		if err != nil {
			return nil, err
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(bin)); arm == After {
			cfg.AfterSHA256 = sum
		} else {
			cfg.BinarySHA256 = sum
		}
		check := cfg
		check.Binary, check.Dir = binary, dir
		if err := checkTestExists(ctx, check); err != nil {
			return nil, err
		}
	}
	// Refuse to reuse a directory: old and new trials must never mix.
	if err := os.MkdirAll(filepath.Dir(outDir), 0o755); err != nil {
		return nil, err
	}
	if err := os.Mkdir(outDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.Mkdir(filepath.Join(outDir, "logs"), 0o755); err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(outDir, "config.json"), cfg); err != nil {
		return nil, err
	}
	status := Status{State: Running, Planned: 2 * cfg.Pairs}
	statusPath := filepath.Join(outDir, "status.json")
	if err := writeJSON(statusPath, status); err != nil {
		return nil, err
	}
	defer func() {
		status.State, status.Recorded = Complete, len(all)
		if err != nil {
			status.State, status.Error = Aborted, err.Error()
		}
		err = errors.Join(err, writeJSON(statusPath, status))
	}()
	f, err := os.Create(filepath.Join(outDir, "results.jsonl"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	enc := json.NewEncoder(f)

	// Random order within each pair, so that neither arm always goes first.
	rng := rand.New(rand.NewPCG(cfg.Seed, 0))
	for pair := range cfg.Pairs {
		arms := cfg.arms()
		if rng.IntN(2) == 1 {
			arms[0], arms[1] = arms[1], arms[0]
		}
		for pos, arm := range arms {
			if err := ctx.Err(); err != nil {
				return all, err
			}
			r, err := trial(ctx, sandbox, cfg, sig, outDir, pair, arm)
			if err != nil {
				return all, fmt.Errorf("pair %d %s: %w", pair, arm, err)
			}
			r.Position = pos
			// Flush each trial, so a crash loses at most the one in flight.
			if err := errors.Join(enc.Encode(r), f.Sync()); err != nil {
				return all, err
			}
			all = append(all, r)
			if progress != nil {
				progress(r)
			}
		}
	}
	return all, nil
}

// RunPattern is the -test.run value selecting exactly the named test. go test
// matches each /-separated level separately, so each is anchored by itself.
func RunPattern(test string) string {
	levels := strings.Split(test, "/")
	for i, l := range levels {
		levels[i] = "^" + regexp.QuoteMeta(l) + "$"
	}
	return strings.Join(levels, "/")
}

// checkTestExists fails before any trial if the binary has no such test,
// which would otherwise show up only as a column of invalid runs.
func checkTestExists(ctx context.Context, cfg Config) error {
	// Not the per-trial timeout alone: that may be deliberately short, to catch
	// hangs, and must not kill the check before the experiment starts.
	ctx, cancel := context.WithTimeout(ctx, max(cfg.Timeout, time.Minute))
	defer cancel()
	// Subtests exist only while their parent runs, so they cannot be listed:
	// the test has to be run once to see them.
	subtest := strings.Contains(cfg.Test, "/")
	args := []string{"-test.list", "^" + regexp.QuoteMeta(cfg.Test) + "$"}
	want := cfg.Test
	if subtest {
		args = []string{"-test.run", RunPattern(cfg.Test), "-test.v", "-test.count=1"}
		want = "=== RUN   " + cfg.Test
	}
	cmd := exec.CommandContext(ctx, cfg.Binary, args...)
	cmd.Dir, cmd.Env = cfg.Dir, cfg.testEnv()
	out, err := cmd.Output()
	// A failing subtest still proves that it exists.
	var exit *exec.ExitError
	if err != nil && !(subtest && errors.As(err, &exit)) {
		return fmt.Errorf("look for the test in %s: %w", cfg.Binary, err)
	}
	// TestMain may print its own lines, so look for the exact line.
	if !slices.Contains(strings.Split(string(out), "\n"), want) {
		return fmt.Errorf("no test named %q in %s (names are case-sensitive; write subtests as Parent/sub)", cfg.Test, cfg.Binary)
	}
	return nil
}

// writeJSON replaces path atomically: readers see the old file or the new one.
func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func trial(ctx context.Context, sandbox Sandbox, cfg Config, sig *regexp.Regexp, outDir string, pair int, arm string) (r Result, err error) {
	r = Result{Pair: pair, Arm: arm, Log: fmt.Sprintf("logs/%04d-%s.log", pair, arm)}
	var quota time.Duration
	if cfg.stressed(arm) {
		quota = cfg.Quota
	}
	g, err := sandbox.New(fmt.Sprintf("trial-%d-%s", pair, arm), quota, cfg.Period)
	if err != nil {
		return r, err
	}
	// A group that cannot be removed may still hold processes that would
	// disturb later trials, so it stops the experiment.
	defer func() { err = errors.Join(err, g.Close()) }()
	if r.CPUMax, err = g.Max(); err != nil {
		return r, err
	}
	if want := cgroup.CPUMax(quota, cfg.Period); r.CPUMax != want {
		return r, fmt.Errorf("cpu.max is %q, want %q", r.CPUMax, want)
	}

	if cfg.stressed(arm) && cfg.Hogs > 0 {
		// Deferred after g.Close above, so it runs first: kill, then reap.
		var hogs []*exec.Cmd
		defer func() {
			err = errors.Join(err, g.Kill())
			for _, h := range hogs {
				h.Process.Kill() // in case the group kill missed it
				h.Wait()         // killed on purpose; its exit status says nothing
			}
		}()
		for range cfg.Hogs {
			h := exec.Command(cfg.HogCommand[0], cfg.HogCommand[1:]...)
			h.Env = cfg.Env
			h.SysProcAttr = &syscall.SysProcAttr{}
			g.Attach(h.SysProcAttr)
			if err := pinned(cfg.Pin, h.Start); err != nil {
				return r, fmt.Errorf("start competing process: %w", err)
			}
			hogs = append(hogs, h)
		}
		time.Sleep(hogWarmup)
	}

	tctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	var out bytes.Buffer
	binary, dir := cfg.build(arm)
	cmd := exec.CommandContext(tctx, binary,
		"-test.run="+RunPattern(cfg.Test), "-test.count="+strconv.Itoa(cfg.Repeats()), "-test.v=test2json",
		// By default a backstop in case the harness itself is killed.
		"-test.timeout="+cfg.testTimeout().String())
	cmd.Dir = dir
	cmd.Env = cfg.testEnv()
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	g.Attach(cmd.SysProcAttr)
	cmd.Cancel = g.Kill
	cmd.WaitDelay = 5 * time.Second

	r.Start = time.Now()
	if err := pinned(cfg.Pin, cmd.Start); err != nil {
		return r, err
	}
	// Before Wait: the process cannot have been reaped yet.
	member, verifyErr := g.Verify(cmd.Process.Pid)
	r.Cgroup = member
	if cfg.Pin > 0 {
		var cpuErr error
		r.CPUs, cpuErr = allowedCPUs(cmd.Process.Pid)
		verifyErr = errors.Join(verifyErr, cpuErr)
	}
	err = cmd.Wait()
	r.WallMS = float64(time.Since(r.Start).Microseconds()) / 1000
	timedOut := tctx.Err() != nil // read now, before any later work
	if ctx.Err() != nil {
		return r, ctx.Err() // interrupted by the user: not a test timeout
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) && !timedOut {
		return r, err // the harness failed, not the test
	}
	r.ExitCode = cmd.ProcessState.ExitCode()
	r.TestCPUMS = float64((cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()).Microseconds()) / 1000
	if err := os.WriteFile(filepath.Join(outDir, r.Log), out.Bytes(), 0o644); err != nil {
		return r, err
	}
	if verifyErr != nil {
		return r, verifyErr
	}
	if r.CPUStat, err = g.Stat(); err != nil {
		return r, err
	}

	// Convert after the run, so the converter costs the test no CPU quota.
	conv := exec.CommandContext(ctx, "go", "tool", "test2json", "-p", cfg.Package)
	conv.Stdin = bytes.NewReader(out.Bytes())
	events, err := conv.Output()
	if err != nil {
		return r, fmt.Errorf("test2json: %w", err)
	}
	r.Outcome, _ = classify.Classify(events, cfg.Test, sig, r.ExitCode, timedOut)
	return r, nil
}
