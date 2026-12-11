package experiment

import (
	"strings"
	"testing"

	"github.com/ananyasaras/shakedown/internal/classify"
)

func TestCompareVerdicts(t *testing.T) {
	// pairs builds n pairs with the given outcomes before and after.
	var results []Result
	pairs := func(n int, before, after classify.Outcome) {
		for range n {
			p := len(results) / 2
			results = append(results, Result{Pair: p, Arm: Before, Outcome: before}, Result{Pair: p, Arm: After, Outcome: after})
		}
	}
	for _, tt := range []struct {
		name          string
		before, after int // pairs failing only in that arm; 10 more pass in both
		want          Verdict
		says          string
	}{
		{"fixed", 8, 0, FewerAfter, "less frequent after the change"},
		{"too few to tell", 4, 0, NotShown, "No difference shown"},
		{"worse", 0, 8, MoreAfter, "MORE frequent"},
		{"old build never failed", 0, 0, NeverSeen, "says nothing about the change"},
	} {
		results = nil
		pairs(tt.before, classify.Match, classify.Pass)
		pairs(tt.after, classify.Pass, classify.Match)
		pairs(10, classify.Pass, classify.Pass)
		c := Compare(Config{AfterBinary: "x"}, results)
		if c.Verdict != tt.want || !strings.Contains(c.Conclusion(), tt.says) {
			t.Errorf("%s: verdict %q, %q", tt.name, c.Verdict, c.Conclusion())
		}
	}
}
