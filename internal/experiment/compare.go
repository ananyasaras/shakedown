package experiment

import (
	"fmt"
	"strings"

	"github.com/ananyasaras/shakedown/internal/stats"
)

// Arm names of a comparison of two builds under the same conditions.
const (
	Before = "before"
	After  = "after"
)

// Comparing reports whether the arms are two builds, not two conditions.
func (c Config) Comparing() bool { return c.AfterBinary != "" }

// arms are the two arm names, the reference one first.
func (c Config) arms() [2]string {
	if c.Comparing() {
		return [2]string{Before, After}
	}
	return [2]string{Baseline, Stressed}
}

// stressed reports whether runs of this arm get the quota and competitors.
func (c Config) stressed(arm string) bool { return c.Comparing() || arm == Stressed }

// build is the binary an arm runs and the directory it runs in.
func (c Config) build(arm string) (binary, dir string) {
	if arm == After {
		return c.AfterBinary, c.AfterDir
	}
	return c.Binary, c.Dir
}

// Verdicts of a comparison. NotShown, NeverSeen and Unusable are shared with
// stress experiments.
const (
	FewerAfter Verdict = "fewer-after" // one-sided p < alpha
	MoreAfter  Verdict = "more-after"  // two-sided p < alpha, other direction
)

// Comparison is the machine-readable result of comparing two builds.
type Comparison struct {
	Test       string     `json:"test"`
	Conditions string     `json:"conditions"` // applied to both builds
	Before     ArmSummary `json:"before"`
	After      ArmSummary `json:"after"`
	ValidPairs int        `json:"valid_pairs"`
	OnlyBefore int        `json:"pairs_matching_only_before"`
	OnlyAfter  int        `json:"pairs_matching_only_after"`
	POneSided  float64    `json:"p_one_sided"` // that before fails more often
	PTwoSided  float64    `json:"p_two_sided"`
	Verdict    Verdict    `json:"verdict"`
	Warnings   []string   `json:"warnings"`
}

// Compare counts the results of two builds and decides what they show.
func Compare(cfg Config, results []Result) Comparison {
	t := count(results, Before, After)
	c := Comparison{
		Test: cfg.Test, Conditions: cfg.conditions(),
		Before: t.first, After: t.second,
		ValidPairs: t.validPairs, OnlyBefore: t.onlyFirst, OnlyAfter: t.onlySecond,
		POneSided: stats.McNemarOneSided(t.onlyFirst, t.onlySecond),
		PTwoSided: stats.McNemarTwoSided(t.onlyFirst, t.onlySecond),
	}
	switch {
	case c.ValidPairs == 0:
		c.Verdict = Unusable
	case c.Before.Match+c.After.Match == 0:
		c.Verdict = NeverSeen
	case c.POneSided < alpha:
		c.Verdict = FewerAfter
	case c.PTwoSided < alpha && c.OnlyAfter > c.OnlyBefore:
		c.Verdict = MoreAfter
	default:
		c.Verdict = NotShown
	}
	c.Warnings = warnings(cfg, c.Before, c.After)
	return c
}

// Conclusion says the verdict in words, without claiming more than the data.
func (c Comparison) Conclusion() string {
	rates := fmt.Sprintf("%d/%d before, %d/%d after", c.Before.Match, c.Before.Valid(), c.After.Match, c.After.Valid())
	switch c.Verdict {
	case Unusable:
		return "No pair of runs gave usable verdicts, so there is nothing to compare."
	case NeverSeen:
		return fmt.Sprintf("The signature was never seen (%s), so this says nothing about the change. "+
			"Find conditions under which the old build fails first.", rates)
	case FewerAfter:
		// Zero failures is not a rate of zero: say what is still compatible.
		return fmt.Sprintf("The failure was less frequent after the change: %s (p = %.3g). "+
			"This does not prove it is gone: the data allow a rate after the change of up to %.1f%% (95%% interval).",
			rates, c.POneSided, 100*c.After.RateHigh)
	case MoreAfter:
		return fmt.Sprintf("The failure was MORE frequent after the change: %s (two-sided p = %.3g).", rates, c.PTwoSided)
	}
	return fmt.Sprintf("No difference shown between the builds: %s (p = %.3g).", rates, c.POneSided)
}

func compareReport(cfg Config, results []Result) string {
	c := Compare(cfg, results)
	var b strings.Builder
	header(&b, cfg, c.Conclusion(), c.Warnings)
	fmt.Fprintf(&b, "- Conditions for both builds: %s, GOMAXPROCS=%d\n", c.Conditions, cfg.GOMAXPROCS)
	plan(&b, cfg)
	fmt.Fprintf(&b, "- Binary SHA-256 before: `%s`\n- Binary SHA-256 after: `%s`\n\n", cfg.BinarySHA256, cfg.AfterSHA256)
	table(&b, cfg, results, c.Before, c.After)
	fmt.Fprintf(&b, "\nValid pairs: %d. Signature seen only before: %d; only after: %d.\n", c.ValidPairs, c.OnlyBefore, c.OnlyAfter)
	fmt.Fprintf(&b, "Exact McNemar test, one-sided (before > after): p = %.3g; two-sided: p = %.3g\n", c.POneSided, c.PTwoSided)
	return b.String()
}
