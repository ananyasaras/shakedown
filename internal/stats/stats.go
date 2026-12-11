// Package stats has the few exact tests Shakedown reports.
package stats

import "math"

// binomPMF is P(X = k) for X ~ Binomial(n, p), computed in log space so that
// large n does not overflow.
func binomPMF(k, n int, p float64) float64 {
	switch {
	case p <= 0:
		if k == 0 {
			return 1
		}
		return 0
	case p >= 1:
		if k == n {
			return 1
		}
		return 0
	}
	return math.Exp(logChoose(n, k) + float64(k)*math.Log(p) + float64(n-k)*math.Log1p(-p))
}

func logChoose(n, k int) float64 {
	a, _ := math.Lgamma(float64(n + 1))
	b, _ := math.Lgamma(float64(k + 1))
	c, _ := math.Lgamma(float64(n - k + 1))
	return a - b - c
}

// upperTail is P(X >= k).
func upperTail(k, n int, p float64) float64 {
	sum := 0.0
	for i := k; i <= n; i++ {
		sum += binomPMF(i, n, p)
	}
	return min(sum, 1)
}

// ClopperPearson returns the exact confidence interval, at level conf, for a
// failure probability after k failures in n runs.
func ClopperPearson(k, n int, conf float64) (lo, hi float64) {
	if n == 0 {
		return 0, 1
	}
	alpha := (1 - conf) / 2
	// solve finds p with f(p) = target for increasing f, by bisection.
	solve := func(f func(float64) float64, target float64) float64 {
		a, b := 0.0, 1.0
		for range 60 {
			mid := (a + b) / 2
			if f(mid) < target {
				a = mid
			} else {
				b = mid
			}
		}
		return (a + b) / 2
	}
	if k > 0 {
		lo = solve(func(p float64) float64 { return upperTail(k, n, p) }, alpha)
	}
	hi = 1
	if k < n {
		hi = solve(func(p float64) float64 { return upperTail(k+1, n, p) }, 1-alpha)
	}
	return lo, hi
}

// McNemarTwoSided tests for a difference in either direction.
func McNemarTwoSided(onlyStress, onlyBase int) float64 {
	return min(1, 2*min(McNemarOneSided(onlyStress, onlyBase), McNemarOneSided(onlyBase, onlyStress)))
}

// McNemarOneSided is the exact paired test of "stress causes more failures".
//
// onlyStress counts pairs where just the stressed run failed, onlyBase pairs
// where just the baseline failed. Pairs that agree carry no information about
// the direction. With no real effect each discordant pair is a fair coin.
func McNemarOneSided(onlyStress, onlyBase int) float64 {
	n := onlyStress + onlyBase
	if n == 0 {
		return 1
	}
	return upperTail(onlyStress, n, 0.5)
}
