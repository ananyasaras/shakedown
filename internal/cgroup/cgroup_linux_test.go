package cgroup

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

const childEnv = "SHAKEDOWN_CGROUP_TEST"

var parent *Parent

// TestMain re-runs the tests inside a delegated systemd scope, so that a plain
// `go test ./...` exercises real cgroups where the machine allows it.
func TestMain(m *testing.M) {
	switch os.Getenv(childEnv) {
	case "spin": // burn CPU for a while, then exit
		for start := time.Now(); time.Since(start) < 500*time.Millisecond; {
		}
		os.Exit(0)
	case "scope":
		var err error
		if parent, err = Setup(); err != nil {
			fmt.Fprintln(os.Stderr, "cgroup setup:", err)
			os.Exit(1)
		}
	default:
		if exec.Command("systemd-run", "--user", "--scope", "--quiet", "--", "true").Run() == nil {
			cmd := exec.Command("systemd-run", append([]string{"--user", "--scope", "--quiet", "--collect",
				"--property=Delegate=yes", "--", os.Args[0]}, os.Args[1:]...)...)
			cmd.Env = append(os.Environ(), childEnv+"=scope")
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func TestCPUMax(t *testing.T) {
	if got := CPUMax(0, 100*time.Millisecond); got != "max 100000" {
		t.Errorf("unlimited = %q", got)
	}
	if got := CPUMax(10*time.Millisecond, 100*time.Millisecond); got != "10000 100000" {
		t.Errorf("0.1 CPU = %q", got)
	}
}

func TestGroupLimitsAndRemoves(t *testing.T) {
	if parent == nil {
		t.Skip("no systemd user scope available")
	}
	for _, tc := range []struct {
		name      string
		quota     time.Duration
		throttled bool
	}{
		{name: "unlimited"},
		{name: "limited", quota: 10 * time.Millisecond, throttled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := parent.New(tc.name, tc.quota, 100*time.Millisecond)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0])
			cmd.Env = []string{childEnv + "=spin", "GOMAXPROCS=1"}
			cmd.SysProcAttr = &syscall.SysProcAttr{}
			g.Attach(cmd.SysProcAttr)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			if _, err := g.Verify(cmd.Process.Pid); err != nil {
				t.Error(err)
			}
			if _, err := g.Verify(os.Getpid()); err == nil {
				t.Error("Verify accepted a process outside the group")
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			stat, err := g.Stat()
			if err != nil {
				t.Fatal(err)
			}
			if got := stat["nr_throttled"] > 0; got != tc.throttled {
				t.Errorf("throttled = %v, want %v (%v)", got, tc.throttled, stat)
			}
			if err := g.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(g.dir); !os.IsNotExist(err) {
				t.Errorf("group directory remains: %v", err)
			}
		})
	}
}

func TestCloseKillsSurvivors(t *testing.T) {
	if parent == nil {
		t.Skip("no systemd user scope available")
	}
	g, err := parent.New("survivor", 0, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "60")
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	g.Attach(cmd.SysProcAttr)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := g.Close(); err == nil {
		t.Log("removed")
	} else {
		t.Error(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Error("process survived Close")
	}
}
