package experiment

import (
	"strings"
	"testing"
	"time"

	"github.com/ananyasaras/shakedown/internal/classify"
)

// pairsOf builds results from outcome pairs written as "baseline stressed",
// using p=pass m=match o=other i=invalid t=timeout.
func pairsOf(throttled bool, counts map[string]int) []Result {
	outcome := map[byte]classify.Outcome{'p': classify.Pass, 'm': classify.Match, 'o': classify.Other, 'i': classify.Invalid, 't': classify.Timeout}
	var out []Result
	pair := 0
	for code, n := range counts {
		for range n {
			stat := map[string]int64{}
			if throttled {
				stat["nr_throttled"] = 1
			}
			out = append(out,
				Result{Pair: pair, Arm: Baseline, Outcome: outcome[code[0]], CPUStat: map[string]int64{}},
				Result{Pair: pair, Arm: Stressed, Outcome: outcome[code[1]], CPUStat: stat})
			pair++
		}
	}
	return out
}

func TestSummarizeVerdictsAndWarnings(t *testing.T) {
	cfg := Config{Test: "TestX", Quota: 10 * time.Millisecond, Period: 100 * time.Millisecond, Timeout: time.Minute}
	for _, tc := range []struct {
		name      string
		counts    map[string]int
		throttled bool
		verdict   Verdict
		says      string // required in the conclusion or a warning
	}{
		{name: "more", counts: map[string]int{"pm": 5, "pp": 5}, throttled: true, verdict: MoreUnderStress, says: "confirm it"},
		{name: "four is not enough", counts: map[string]int{"pm": 4, "pp": 6}, throttled: true, verdict: NotShown, says: "at least 5"},
		{name: "less", counts: map[string]int{"mp": 8, "pp": 2}, throttled: true, verdict: LessUnderStress, says: "LESS"},
		{name: "common either way", counts: map[string]int{"mm": 5, "mp": 3, "pm": 3}, throttled: true, verdict: NotShown, says: "No difference"},
		{name: "never", counts: map[string]int{"pp": 10}, throttled: true, verdict: NeverSeen, says: "never seen"},
		{name: "quota never bound", counts: map[string]int{"pp": 10}, verdict: NeverSeen, says: "never took effect"},
		{name: "other failures", counts: map[string]int{"po": 3}, throttled: true, verdict: NeverSeen, says: "does not match"},
		{name: "timeouts", counts: map[string]int{"pt": 3}, throttled: true, verdict: NeverSeen, says: "-test-timeout"},
		{name: "all invalid", counts: map[string]int{"ii": 3}, throttled: true, verdict: Unusable, says: "no verdict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Summarize(cfg, pairsOf(tc.throttled, tc.counts))
			if s.Verdict != tc.verdict {
				t.Errorf("verdict %q, want %q (%+v)", s.Verdict, tc.verdict, s)
			}
			if text := s.Conclusion() + strings.Join(s.Warnings, "\n"); !strings.Contains(text, tc.says) {
				t.Errorf("text lacks %q:\n%s", tc.says, text)
			}
		})
	}
}
