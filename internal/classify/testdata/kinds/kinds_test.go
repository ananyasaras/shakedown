// Package kinds fails in each way a Go test can, so that the classifier is
// tested against real output instead of output someone typed from memory.
package kinds

import (
	"os"
	"sync"
	"testing"
	"time"
)

func TestAssert(t *testing.T) { t.Fatalf("value = %d, want %d", 1, 2) }

func TestPanic(t *testing.T) {
	var m map[string]int
	m["boom"] = 1
}

func TestPanicOtherGoroutine(t *testing.T) {
	go func() { panic("worker 7 exploded") }()
	time.Sleep(time.Second)
}

func TestPanicInSubtest(t *testing.T) {
	t.Run("sub", func(t *testing.T) { panic("sub exploded") })
}

func TestExit(t *testing.T) { os.Exit(1) }

func TestHang(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	time.Sleep(time.Hour)
}

func TestRace(t *testing.T) {
	var n int
	var wg sync.WaitGroup
	wg.Add(2) // not wg.Go, which needs Go 1.25
	go func() { n++; wg.Done() }()
	go func() { n++; wg.Done() }()
	wg.Wait()
}

func TestSubFail(t *testing.T) {
	t.Run("a", func(t *testing.T) {})
	t.Run("b", func(t *testing.T) { t.Error("subtest b broke") })
}

func TestPass(t *testing.T) { t.Log("value = 1, want 2") }

func TestFatalError(t *testing.T) {
	var mu sync.Mutex
	mu.Unlock() // not recoverable: the runtime throws instead of panicking
}
