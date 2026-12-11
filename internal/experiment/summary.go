package experiment

import (
	"fmt"

	"github.com/ananyasaras/shakedown/internal/classify"
	"github.com/ananyasaras/shakedown/internal/stats"
)

// Verdict is what an experiment as a whole showed.
type Verdict string

const (
	MoreUnderStress Verdict = "more-under-stress" // one-sided p < alpha
	LessUnderStress Verdict = "less-under-stress" // two-sided p < alpha, other direction
	NotShown        Verdict = "no-difference-shown"
	NeverSeen       Verdict = "never-seen"
	Unusable        Verdict = "unusable" // no valid pair to compare
)

const alpha = 0.05

// ArmSummary counts one arm's outcomes.
type ArmSummary struct {
	Runs      int     `json:"runs"`
	Pass      int     `json:"pass"`
	Match     int     `json:"match"`
	Other     int     `json:"other"`
	Timeout   int     `json:"timeout"`
	Invalid   int     `json:"invalid"`
	Throttled int     `json:"throttled"`
	RateLow   float64 `json:"match_rate_low"` // 95% Clopper-Pearson
	RateHigh  float64 `json:"match_rate_high"`
}

// Valid is the number of runs that say something about the test.
func (a ArmSummary) Valid() int { return a.Runs - a.Invalid }

// Summary is the machine-readable result of an experiment.
type Summary struct {
	Test         string     `json:"test"`
	Stress       string     `json:"stress"`
	Baseline     ArmSummary `json:"baseline"`
	Stressed     ArmSummary `json:"stressed"`
	ValidPairs   int        `json:"valid_pairs"`
	OnlyStressed int        `json:"pairs_matching_only_stressed"`
	OnlyBaseline int        `json:"pairs_matching_only_baseline"`
	POneSided    float64    `json:"p_one_sided"`
	PTwoSided    float64    `json:"p_two_sided"`
	Verdict      Verdict    `json:"verdict"`
	Warnings     []string   `json:"warnings"`
}

// tally is what both kinds of experiment count.
type tally struct {
	first, second                     ArmSummary
	validPairs, onlyFirst, onlySecond int
}

func count(results []Result, first, second string) (t tally) {
	pairs := map[int]map[string]classify.Outcome{}
	for _, r := range results {
		a := &t.first
		if r.Arm == second {
			a = &t.second
		}
		a.Runs++
		switch r.Outcome {
		case classify.Pass:
			a.Pass++
		case classify.Match:
			a.Match++
		case classify.Other:
			a.Other++
		case classify.Timeout:
			a.Timeout++
		default:
			a.Invalid++
		}
		if r.CPUStat["nr_throttled"] > 0 {
			a.Throttled++
		}
		if pairs[r.Pair] == nil {
			pairs[r.Pair] = map[string]classify.Outcome{}
		}
		pairs[r.Pair][r.Arm] = r.Outcome
	}
	// Invalid runs say nothing about the test, so they leave the rate.
	for _, a := range []*ArmSummary{&t.first, &t.second} {
		a.RateLow, a.RateHigh = stats.ClopperPearson(a.Match, a.Valid(), 0.95)
	}
	for _, p := range pairs {
		x, okX := p[first]
		y, okY := p[second]
		if !okX || !okY || x == classify.Invalid || y == classify.Invalid {
			continue
		}
		t.validPairs++
		xm, ym := x == classify.Match, y == classify.Match
		switch {
		case xm && !ym:
			t.onlyFirst++
		case ym && !xm:
			t.onlySecond++
		}
	}
	return t
}

// Summarize counts the results of a stress experiment and decides what they
// show. Use Compare for a comparison of two builds.
func Summarize(cfg Config, results []Result) Summary {
	t := count(results, Baseline, Stressed)
	s := Summary{Test: cfg.Test, Stress: cfg.StressDescription(),
		Baseline: t.first, Stressed: t.second,
		ValidPairs: t.validPairs, OnlyStressed: t.onlySecond, OnlyBaseline: t.onlyFirst}
	s.POneSided = stats.McNemarOneSided(s.OnlyStressed, s.OnlyBaseline)
	s.PTwoSided = stats.McNemarTwoSided(s.OnlyStressed, s.OnlyBaseline)

	switch {
	case s.ValidPairs == 0:
		s.Verdict = Unusable
	case s.Baseline.Match+s.Stressed.Match == 0:
		s.Verdict = NeverSeen
	case s.POneSided < alpha:
		s.Verdict = MoreUnderStress
	case s.PTwoSided < alpha && s.OnlyBaseline > s.OnlyStressed:
		s.Verdict = LessUnderStress
	default:
		s.Verdict = NotShown
	}
	s.Warnings = warnings(cfg, s.Baseline, s.Stressed)
	return s
}

// warnings lists reasons for caution. second is stressed in either kind of
// experiment, so its throttling shows whether a quota took effect.
func warnings(cfg Config, first, second ArmSummary) []string {
	list := []string{}
	add := func(format string, args ...any) { list = append(list, fmt.Sprintf(format, args...)) }
	if n := first.Invalid + second.Invalid; n > 0 {
		add("%d run(s) gave no verdict (invalid). Read their logs before relying on anything here.", n)
	}
	if n := first.Other + second.Other; n > 0 {
		add("%d run(s) failed in a way the signature does not match: a second problem, or a signature that is too narrow.", n)
	}
	if n := first.Timeout + second.Timeout; n > 0 {
		add("%d run(s) were killed at the %v timeout and are not counted as the signature (see -test-timeout).", n, cfg.Timeout)
	}
	if cfg.Quota > 0 && second.Runs > 0 {
		switch {
		case second.Throttled == 0:
			add("The CPU quota never took effect, so the runs were not under pressure. Lower -cpus or raise -count.")
		case 2*second.Throttled < second.Runs:
			add("The CPU quota throttled only %d of %d runs that had it. Lower -cpus or raise -count.", second.Throttled, second.Runs)
		}
	}
	return list
}

// Conclusion says the verdict in words, without claiming more than the data.
func (s Summary) Conclusion() string {
	rates := fmt.Sprintf("%d/%d without stress, %d/%d with it",
		s.Baseline.Match, s.Baseline.Valid(), s.Stressed.Match, s.Stressed.Valid())
	switch s.Verdict {
	case Unusable:
		return "No pair of runs gave usable verdicts, so there is nothing to compare."
	case NeverSeen:
		return fmt.Sprintf("The signature was never seen (%s). This does not show the failure is unrelated to load.", rates)
	case MoreUnderStress:
		return fmt.Sprintf("The failure was more frequent under this stress: %s (p = %.3g). "+
			"If you chose this setting after trying others, confirm it with a new run.", rates, s.POneSided)
	case LessUnderStress:
		return fmt.Sprintf("The failure was LESS frequent under this stress: %s (two-sided p = %.3g).", rates, s.PTwoSided)
	}
	text := fmt.Sprintf("No difference shown: %s (p = %.3g).", rates, s.POneSided)
	if s.Baseline.Match == 0 {
		// With none at baseline, p = 0.5^k, which first drops below 0.05 at k = 5.
		text += " The failure was reproduced under stress, but at least 5 such runs (and none without stress) are needed to show an increase."
	}
	return text
}
