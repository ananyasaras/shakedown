// Package budget is a deliberately fragile test, the smallest model of the
// failures Shakedown looks for: CPU work that must finish inside a real-time
// budget.
package budget

import (
	"testing"
	"time"
)

// rounds fixes the amount of work: about 40 CPU-ms on a 2020s desktop core.
// It is a count, not a duration. Waiting on the clock would let time spent
// frozen by a quota count as work, and the quota would then change nothing.
const rounds = 40_000_000

var sink uint64

func work() {
	x := sink
	for i := range rounds {
		x = x*6364136223846793005 + uint64(i)
	}
	sink = x
}

func TestFinishesWithinBudget(t *testing.T) {
	start := time.Now()
	work()
	if took := time.Since(start); took > 250*time.Millisecond {
		t.Fatalf("work took %v, budget 250ms", took)
	}
}
