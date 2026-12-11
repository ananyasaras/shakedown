package stats

import (
	"math"
	"testing"
)

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("%s = %.6f, want %.6f", what, got, want)
	}
}

func TestClopperPearson(t *testing.T) {
	lo, hi := ClopperPearson(0, 10, 0.95)
	near(t, "0/10 lo", lo, 0)
	near(t, "0/10 hi", hi, 1-math.Pow(0.025, 0.1)) // closed form for k = 0
	lo, hi = ClopperPearson(10, 10, 0.95)
	near(t, "10/10 lo", lo, math.Pow(0.025, 0.1))
	near(t, "10/10 hi", hi, 1)
	lo, hi = ClopperPearson(5, 10, 0.95) // published table value
	near(t, "5/10 lo", lo, 0.187086)
	near(t, "5/10 hi", hi, 0.812914)
}

func TestMcNemarTwoSided(t *testing.T) {
	near(t, "5 vs 0", McNemarTwoSided(5, 0), 2.0/32)
	near(t, "0 vs 5", McNemarTwoSided(0, 5), 2.0/32)
	near(t, "balanced", McNemarTwoSided(3, 3), 1)
}

func TestMcNemarOneSided(t *testing.T) {
	near(t, "5 vs 0", McNemarOneSided(5, 0), 1.0/32)
	near(t, "8 vs 2", McNemarOneSided(8, 2), (45.0+10+1)/1024)
	near(t, "no discordant pairs", McNemarOneSided(0, 0), 1)
}
