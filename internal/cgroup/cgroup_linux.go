// Package cgroup runs processes inside throwaway cgroup v2 groups.
//
// The caller must already be the only member of a delegated cgroup (for
// example a systemd user scope created with Delegate=yes).
package cgroup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const root = "/sys/fs/cgroup"

// Parent is a delegated cgroup in which trial cgroups are created.
type Parent struct{ dir string }

// Setup turns the current cgroup into a parent for trial cgroups.
//
// cgroup v2 forbids a group from both holding processes and handing
// controllers to children ("no internal processes"), so Setup first moves
// this process into a leaf child and only then enables the cpu controller.
func Setup() (*Parent, error) {
	data, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return nil, err
	}
	rel, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "0::")
	if !ok {
		return nil, fmt.Errorf("not a pure cgroup v2 system: %q", data)
	}
	dir := filepath.Join(root, rel)
	leaf := filepath.Join(dir, "harness")
	if err := os.Mkdir(leaf, 0o755); err != nil {
		return nil, fmt.Errorf("create harness cgroup (is %s delegated?): %w", dir, err)
	}
	if err := write(leaf, "cgroup.procs", strconv.Itoa(os.Getpid())); err != nil {
		return nil, err
	}
	if err := write(dir, "cgroup.subtree_control", "+cpu"); err != nil {
		return nil, fmt.Errorf("enable cpu controller: %w", err)
	}
	return &Parent{dir: dir}, nil
}

// Group is one trial's cgroup.
type Group struct {
	dir string
	fd  *os.File
}

// New creates a child cgroup limited to quota CPU time per period.
// A zero quota means unlimited.
func (p *Parent) New(name string, quota, period time.Duration) (*Group, error) {
	dir := filepath.Join(p.dir, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return nil, err
	}
	g := &Group{dir: dir}
	if err := write(dir, "cpu.max", CPUMax(quota, period)); err != nil {
		os.Remove(dir)
		return nil, err
	}
	fd, err := os.Open(dir)
	if err != nil {
		os.Remove(dir)
		return nil, err
	}
	g.fd = fd
	return g, nil
}

// CPUMax formats a cpu.max value. The kernel takes microseconds.
func CPUMax(quota, period time.Duration) string {
	q := "max"
	if quota > 0 {
		q = strconv.FormatInt(quota.Microseconds(), 10)
	}
	return q + " " + strconv.FormatInt(period.Microseconds(), 10)
}

// Attach makes a process start inside the group (clone3 CLONE_INTO_CGROUP),
// so it never runs a single instruction outside the limit.
func (g *Group) Attach(attr *syscall.SysProcAttr) {
	attr.UseCgroupFD = true
	attr.CgroupFD = int(g.fd.Fd())
}

// Verify checks that the kernel placed pid in this group and returns the
// group's path as /proc reports it. It works until the process is reaped,
// including after it has exited.
func (g *Group) Verify(pid int) (string, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		return "", err
	}
	got := strings.TrimPrefix(strings.TrimSpace(string(b)), "0::")
	if want := strings.TrimPrefix(g.dir, root); got != want {
		return got, fmt.Errorf("process %d is in cgroup %q, want %q", pid, got, want)
	}
	return got, nil
}

// Max returns the cpu.max value the kernel reports.
func (g *Group) Max() (string, error) {
	b, err := os.ReadFile(filepath.Join(g.dir, "cpu.max"))
	return strings.TrimSpace(string(b)), err
}

// Stat returns the counters in cpu.stat.
func (g *Group) Stat() (map[string]int64, error) {
	b, err := os.ReadFile(filepath.Join(g.dir, "cpu.stat"))
	if err != nil {
		return nil, err
	}
	m := map[string]int64{}
	for line := range strings.Lines(string(b)) {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		v, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("cpu.stat line %q: %w", line, err)
		}
		m[f[0]] = v
	}
	return m, nil
}

// Kill kills every process in the group, including grandchildren.
func (g *Group) Kill() error { return write(g.dir, "cgroup.kill", "1") }

// Close kills any leftovers and removes the group. Removal fails with EBUSY
// until the kernel has finished reaping, so it retries briefly.
func (g *Group) Close() error {
	g.fd.Close()
	if err := g.Kill(); err != nil {
		return err
	}
	var err error
	for range 100 {
		if err = os.Remove(g.dir); !errors.Is(err, syscall.EBUSY) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
	return err
}

func write(dir, file, value string) error {
	return os.WriteFile(filepath.Join(dir, file), []byte(value), 0o644)
}
