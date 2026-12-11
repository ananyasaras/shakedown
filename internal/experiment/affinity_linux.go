package experiment

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// cpuMask is the kernel's CPU bitmap, enough for 1024 CPUs.
type cpuMask [16]uint64

func schedAffinity(trap uintptr, m *cpuMask) error {
	// pid 0 means the calling thread.
	_, _, errno := syscall.RawSyscall(trap, 0, unsafe.Sizeof(*m), uintptr(unsafe.Pointer(m)))
	if errno != 0 {
		return errno
	}
	return nil
}

// pinned runs start with the calling thread restricted to n CPUs, so that
// processes started inside it inherit the restriction. n <= 0 does nothing.
func pinned(n int, start func() error) (err error) {
	if n <= 0 {
		return start()
	}
	// Affinity belongs to a thread, so the goroutine must stay on this one.
	runtime.LockOSThread()
	var old, want cpuMask
	if err := schedAffinity(syscall.SYS_SCHED_GETAFFINITY, &old); err != nil {
		runtime.UnlockOSThread()
		return err
	}
	left := n
	for i := 0; i < len(old)*64 && left > 0; i++ {
		if old[i/64]&(1<<(i%64)) != 0 {
			want[i/64] |= 1 << (i % 64)
			left--
		}
	}
	if left > 0 {
		runtime.UnlockOSThread()
		return fmt.Errorf("asked to pin to %d CPUs, only %d available", n, n-left)
	}
	if err := schedAffinity(syscall.SYS_SCHED_SETAFFINITY, &want); err != nil {
		runtime.UnlockOSThread()
		return err
	}
	defer func() {
		// If the old mask cannot be restored, keep the thread locked: Go then
		// discards it instead of reusing a restricted thread elsewhere.
		if e := schedAffinity(syscall.SYS_SCHED_SETAFFINITY, &old); e != nil {
			err = fmt.Errorf("restore affinity: %w", e)
			return
		}
		runtime.UnlockOSThread()
	}()
	return start()
}

// allowedCPUs reads the CPU list the kernel reports for a process.
func allowedCPUs(pid int) (string, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(line, "Cpus_allowed_list:"); ok {
			return strings.TrimSpace(v), nil
		}
	}
	return "", fmt.Errorf("no Cpus_allowed_list for process %d", pid)
}
