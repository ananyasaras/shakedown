package experiment

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/ananyasaras/shakedown/internal/cgroup"
	"github.com/ananyasaras/shakedown/internal/classify"
)

const fakeTest = "TestFake"

// TestMain lets this test binary double as the "test binary under study": the
// harness starts it with FAKE_MODE set and it behaves accordingly.
func TestMain(m *testing.M) {
	if os.Getenv("FAKE_MODE") != "" && len(os.Args) > 1 && os.Args[1] == "-test.list" {
		fmt.Println("some TestMain noise")
		fmt.Println(fakeTest)
		os.Exit(0)
	}
	switch os.Getenv("FAKE_MODE") {
	case "":
		os.Exit(m.Run())
	case "fail-unless-after":
		if strings.HasSuffix(os.Args[0], "after.test") {
			fmt.Printf("=== RUN   %[1]s\n--- PASS: %[1]s (0.00s)\nPASS\n", fakeTest)
			os.Exit(0)
		}
		fmt.Printf("=== RUN   %[1]s\n    x_test.go:1: target message\n--- FAIL: %[1]s (0.00s)\nFAIL\n", fakeTest)
		os.Exit(1)
	case "pass":
		fmt.Printf("=== RUN   %[1]s\n--- PASS: %[1]s (0.00s)\nPASS\n", fakeTest)
		os.Exit(0)
	case "fail":
		fmt.Printf("=== RUN   %[1]s\n    x_test.go:1: target message\n--- FAIL: %[1]s (0.00s)\nFAIL\n", fakeTest)
		os.Exit(1)
	case "hang":
		time.Sleep(time.Hour)
	}
	os.Exit(3)
}

// fakeSandbox records what the harness asked for without touching cgroups.
type fakeSandbox struct {
	quotas              []time.Duration
	closed              int
	verifyErr, closeErr error
	wrongMax            bool
}

type fakeGroup struct {
	s      *fakeSandbox
	quota  time.Duration
	period time.Duration
	// Written by the harness goroutine, read by the one that handles timeouts.
	pid atomic.Int64
}

func (s *fakeSandbox) New(_ string, quota, period time.Duration) (Group, error) {
	s.quotas = append(s.quotas, quota)
	return &fakeGroup{s: s, quota: quota, period: period}, nil
}
func (g *fakeGroup) Attach(*syscall.SysProcAttr) {}
func (g *fakeGroup) Verify(pid int) (string, error) {
	g.pid.Store(int64(pid))
	return "fake", g.s.verifyErr
}
func (g *fakeGroup) Max() (string, error) {
	if g.s.wrongMax {
		return "max 100000", nil
	}
	return cgroup.CPUMax(g.quota, g.period), nil
}
func (g *fakeGroup) Stat() (map[string]int64, error) { return map[string]int64{}, nil }

// Kill must never send to pid 0: that signals the caller's whole process group.
// If the pid is not known yet, exec's WaitDelay still kills the child.
func (g *fakeGroup) Kill() error {
	if pid := g.pid.Load(); pid > 0 {
		// Like cgroup.kill, succeed when there is nothing left to kill.
		if err := syscall.Kill(int(pid), syscall.SIGKILL); !errors.Is(err, syscall.ESRCH) {
			return err
		}
	}
	return nil
}
func (g *fakeGroup) Close() error { g.s.closed++; return g.s.closeErr }

func config(t *testing.T, mode string) (Config, string) {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Config{
		Binary: bin, Dir: ".", Package: "x", Test: fakeTest, Signature: "target message",
		Quota: 10 * time.Millisecond, Period: 100 * time.Millisecond,
		Pairs: 3, Timeout: 20 * time.Second, Seed: 1,
		Env: []string{"FAKE_MODE=" + mode},
	}, filepath.Join(t.TempDir(), "out")
}

func TestRunRecordsEveryTrial(t *testing.T) {
	for mode, want := range map[string]classify.Outcome{"pass": classify.Pass, "fail": classify.Match} {
		t.Run(mode, func(t *testing.T) {
			cfg, out := config(t, mode)
			s := &fakeSandbox{}
			if _, err := Run(context.Background(), s, cfg, out, nil); err != nil {
				t.Fatal(err)
			}
			saved, st, results, err := Load(out)
			if err != nil {
				t.Fatal(err)
			}
			if len(saved.BinarySHA256) != 64 || !strings.Contains(Report(saved, results), saved.BinarySHA256) {
				t.Errorf("binary hash %q missing from saved config or report", saved.BinarySHA256)
			}
			if st.State != Complete || len(results) != 6 || s.closed != 6 {
				t.Fatalf("status %+v, %d results, %d groups closed", st, len(results), s.closed)
			}
			diag, err := Diagnose(out, saved, results)
			if err != nil {
				t.Fatal(err)
			}
			wantLine := "Nothing: every run passed."
			if want == classify.Match {
				wantLine = "target message"
			}
			if !strings.Contains(diag, wantLine) || !strings.Contains(diag, "CPUQuota=10%") {
				t.Errorf("diagnostics:\n%s", diag)
			}
			arms := map[string]int{}
			for i, r := range results {
				arms[fmt.Sprint(r.Pair, r.Arm)]++
				if r.Outcome != want || r.Position != i%2 {
					t.Errorf("result %d: outcome %q position %d", i, r.Outcome, r.Position)
				}
				if (s.quotas[i] != 0) != (r.Arm == Stressed) {
					t.Errorf("result %d: %s arm got quota %v", i, r.Arm, s.quotas[i])
				}
				if _, err := os.Stat(filepath.Join(out, r.Log)); err != nil {
					t.Error(err)
				}
			}
			if len(arms) != 6 {
				t.Errorf("want each pair to have both arms, got %v", arms)
			}
		})
	}
}

func TestRunTimeout(t *testing.T) {
	cfg, out := config(t, "hang")
	// Far shorter than a process takes to start: only the trials may time out.
	cfg.Pairs, cfg.Timeout = 1, time.Millisecond
	results, err := Run(context.Background(), &fakeSandbox{}, cfg, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Outcome != classify.Timeout {
			t.Errorf("outcome %q, want timeout", r.Outcome)
		}
	}
}

func TestRunInterruptedIsNotComplete(t *testing.T) {
	cfg, out := config(t, "pass")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := Run(ctx, &fakeSandbox{}, cfg, out, func(Result) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want canceled", err)
	}
	_, st, results, err := Load(out)
	if err == nil || st.State != Aborted || len(results) != 1 {
		t.Fatalf("Load: state %q, %d results, err %v", st.State, len(results), err)
	}
}

func TestRunStopsOnUntrustworthyCgroup(t *testing.T) {
	boom := errors.New("boom")
	for name, s := range map[string]*fakeSandbox{
		"membership": {verifyErr: boom},
		"cleanup":    {closeErr: boom},
		"cpu.max":    {wrongMax: true},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, out := config(t, "pass")
			cfg.Seed = 3
			results, err := Run(context.Background(), s, cfg, out, nil)
			if err == nil || len(results) == cfg.Pairs*2 {
				t.Fatalf("Run = %d results, err %v", len(results), err)
			}
			if _, _, _, err := Load(out); err == nil || strings.Contains(err.Error(), "no such file") {
				t.Fatalf("Load err = %v, want incomplete", err)
			}
		})
	}
}

func TestRunContention(t *testing.T) {
	cfg, out := config(t, "pass")
	cfg.Pairs, cfg.Pin, cfg.Quota, cfg.Hogs = 1, 1, 0, 2
	// A competitor that would outlive the test unless the harness stops it.
	cfg.HogCommand = []string{"/bin/sleep", "60"}
	s := &fakeSandbox{}
	start := time.Now()
	results, err := Run(context.Background(), s, cfg, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Outcome != classify.Pass || r.CPUs == "" || strings.ContainsAny(r.CPUs, ",-") {
			t.Errorf("%s: outcome %q on CPUs %q, want pass on one CPU", r.Arm, r.Outcome, r.CPUs)
		}
	}
	if len(results) != 2 || time.Since(start) > 30*time.Second {
		t.Errorf("%d results; competitors were not stopped promptly", len(results))
	}
}

func TestPinnedRestoresAffinity(t *testing.T) {
	runtime.LockOSThread() // compare the same thread before and after
	defer runtime.UnlockOSThread()
	var before, after cpuMask
	if err := schedAffinity(syscall.SYS_SCHED_GETAFFINITY, &before); err != nil {
		t.Fatal(err)
	}
	if err := pinned(1, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := schedAffinity(syscall.SYS_SCHED_GETAFFINITY, &after); err != nil || after != before {
		t.Errorf("affinity %v -> %v, %v", before[0], after[0], err)
	}
	if err := pinned(4096, func() error { return nil }); err == nil {
		t.Error("pinned(4096): want error")
	}
}

func TestRunRejectsUnknownTestBeforeAnyTrial(t *testing.T) {
	cfg, out := config(t, "pass")
	cfg.Test = "TestTypo"
	s := &fakeSandbox{}
	if _, err := Run(context.Background(), s, cfg, out, nil); err == nil || !strings.Contains(err.Error(), "no test named") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(out); len(s.quotas) != 0 || !os.IsNotExist(err) {
		t.Errorf("trials ran or %s was created (%v)", out, err)
	}
}

func TestRunPattern(t *testing.T) {
	for name, want := range map[string]string{
		"TestA":          "^TestA$",
		"Test/Sub_(1.5)": `^Test$/^Sub_\(1\.5\)$`,
	} {
		if got := RunPattern(name); got != want {
			t.Errorf("RunPattern(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRunComparesTwoBuilds(t *testing.T) {
	cfg, out := config(t, "fail-unless-after")
	cfg.Pairs = 6
	// The same executable under another name stands for the fixed build.
	cfg.AfterBinary = filepath.Join(t.TempDir(), "after.test")
	if err := os.Symlink(cfg.Binary, cfg.AfterBinary); err != nil {
		t.Fatal(err)
	}
	sandbox := &fakeSandbox{}
	if _, err := Run(context.Background(), sandbox, cfg, out, nil); err != nil {
		t.Fatal(err)
	}
	for _, q := range sandbox.quotas {
		if q != cfg.Quota {
			t.Errorf("quota %v: both builds must run under %v", q, cfg.Quota)
		}
	}
	saved, _, results, err := Load(out)
	if err != nil {
		t.Fatal(err)
	}
	c := Compare(saved, results)
	if c.Before.Match != 6 || c.After.Match != 0 || c.OnlyBefore != 6 || c.Verdict != FewerAfter {
		t.Errorf("comparison = %+v", c)
	}
	report := Report(saved, results)
	for _, want := range []string{"less frequent after the change: 6/6 before, 0/6 after", "does not prove it is gone",
		"| before | 6 |", "| after | 6 |", "Conditions for both builds"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// Run scripts name nested directories such as results/mtgo/primary, which need
// not exist: with a prebuilt binary nothing else creates them.
func TestRunCreatesMissingParents(t *testing.T) {
	cfg, out := config(t, "pass")
	out = filepath.Join(out, "new", "run")
	if _, err := Run(context.Background(), &fakeSandbox{}, cfg, out, nil); err != nil {
		t.Fatal(err)
	}
}

func TestRunRefusesExistingDirectory(t *testing.T) {
	cfg, _ := config(t, "pass")
	if _, err := Run(context.Background(), &fakeSandbox{}, cfg, t.TempDir(), nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("err = %v, want exists", err)
	}
}
