package experiment

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ananyasaras/shakedown/internal/classify"
)

// StressDescription says in words how the stressed arm differs.
func (c Config) StressDescription() string {
	return c.describe("both arms")
}

// conditions describes what both builds of a comparison run under.
func (c Config) conditions() string {
	if c.Quota == 0 && c.Hogs == 0 && c.Pin == 0 {
		return "no CPU pressure"
	}
	return c.describe("each build")
}

func (c Config) describe(pinned string) string {
	var parts []string
	if c.Quota > 0 {
		parts = append(parts, fmt.Sprintf("%.3g CPUs (`cpu.max` = %v of every %v)", float64(c.Quota)/float64(c.Period), c.Quota, c.Period))
	}
	if c.Hogs > 0 {
		parts = append(parts, fmt.Sprintf("%d competing busy processes", c.Hogs))
	}
	s := strings.Join(parts, " and ")
	if c.Pin > 0 {
		s = strings.TrimPrefix(s+fmt.Sprintf("; %s restricted to %d CPUs", pinned, c.Pin), "; ")
	}
	return s
}

// testCPU is the test's own CPU time. Results from before it was recorded
// have only the cgroup total, which is the same thing without competitors.
func (r Result) testCPU() float64 {
	if r.TestCPUMS > 0 {
		return r.TestCPUMS
	}
	return float64(r.CPUStat["usage_usec"]) / 1000
}

// competitorCPU is the median CPU time others used in trials that had them.
func competitorCPU(cfg Config, results []Result) float64 {
	var v []float64
	for _, r := range results {
		if cfg.stressed(r.Arm) {
			v = append(v, float64(r.CPUStat["usage_usec"])/1000-r.TestCPUMS)
		}
	}
	return median(v)
}

// Load reads a result directory written by Run.
func Load(dir string) (cfg Config, st Status, results []Result, err error) {
	for path, v := range map[string]any{"config.json": &cfg, "status.json": &st} {
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			return cfg, st, nil, err
		}
		if err := json.Unmarshal(b, v); err != nil {
			return cfg, st, nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	f, err := os.Open(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return cfg, st, nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for {
		var r Result
		if err := dec.Decode(&r); err == io.EOF {
			break
		} else if err != nil {
			return cfg, st, nil, fmt.Errorf("results.jsonl: %w", err)
		}
		results = append(results, r)
	}
	if st.State != Complete || len(results) != st.Planned {
		return cfg, st, results, fmt.Errorf("%s is not a complete experiment (state %q, %d of %d trials)", dir, st.State, len(results), st.Planned)
	}
	return cfg, st, results, nil
}

// Report renders results as Markdown.
func Report(cfg Config, results []Result) string {
	if cfg.Comparing() {
		return compareReport(cfg, results)
	}
	s := Summarize(cfg, results)
	var b strings.Builder
	header(&b, cfg, s.Conclusion(), s.Warnings)
	fmt.Fprintf(&b, "- Stress: %s, GOMAXPROCS=%d in both arms\n", s.Stress, cfg.GOMAXPROCS)
	plan(&b, cfg)
	fmt.Fprintf(&b, "- Binary SHA-256: `%s`\n\n", cfg.BinarySHA256)
	table(&b, cfg, results, s.Baseline, s.Stressed)
	fmt.Fprintf(&b, "\nValid pairs: %d. Signature seen only under stress: %d; only at baseline: %d.\n", s.ValidPairs, s.OnlyStressed, s.OnlyBaseline)
	fmt.Fprintf(&b, "Exact McNemar test, one-sided (stress > baseline): p = %.3g; two-sided: p = %.3g\n", s.POneSided, s.PTwoSided)
	return b.String()
}

func header(b *strings.Builder, cfg Config, conclusion string, warnings []string) {
	fmt.Fprintf(b, "# Shakedown report: %s\n\n", cfg.Test)
	fmt.Fprintf(b, "**%s**\n\n", conclusion)
	for _, w := range warnings {
		fmt.Fprintf(b, "> Warning: %s\n", w)
	}
	if len(warnings) > 0 {
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "- Package: `%s`\n", cfg.Package)
	fmt.Fprintf(b, "- Signature: `%s`\n", cfg.Signature)
}

func plan(b *strings.Builder, cfg Config) {
	fmt.Fprintf(b, "- Planned pairs: %d, seed %d, timeout %v\n", cfg.Pairs, cfg.Seed, cfg.Timeout)
	fmt.Fprintf(b, "- Each trial runs the test %d time(s); one failure fails the trial\n", cfg.Repeats())
}

// table is one row per arm, in the order of cfg.arms.
func table(b *strings.Builder, cfg Config, results []Result, first, second ArmSummary) {
	b.WriteString("| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for i, arm := range cfg.arms() {
		a := [2]ArmSummary{first, second}[i]
		var wall, cpu []float64
		for _, r := range results {
			if r.Arm == arm {
				wall = append(wall, r.WallMS)
				cpu = append(cpu, r.testCPU())
			}
		}
		fmt.Fprintf(b, "| %s | %d | %d | %d | %d | %d | %d | %d/%d (%.1f%%-%.1f%%) | %.0f | %.1f | %d/%d |\n",
			arm, a.Runs, a.Pass, a.Match, a.Other, a.Timeout, a.Invalid,
			a.Match, a.Valid(), 100*a.RateLow, 100*a.RateHigh, median(wall), median(cpu), a.Throttled, a.Runs)
	}
	if cfg.Hogs > 0 {
		which := "stressed trial"
		if cfg.Comparing() {
			which = "trial" // every trial has them
		}
		fmt.Fprintf(b, "\nCompeting processes used a median %.0f CPU ms per %s.\n", competitorCPU(cfg, results), which)
	}
}

// SweepRow is one line of a sweep summary.
func SweepRow(cfg Config, results []Result) string {
	match, runs := map[string]int{}, map[string]int{}
	throttled := 0
	for _, r := range results {
		if r.Outcome != classify.Invalid {
			runs[r.Arm]++
		}
		if r.Outcome == classify.Match {
			match[r.Arm]++
		}
		if r.Arm == Stressed && r.CPUStat["nr_throttled"] > 0 {
			throttled++
		}
	}
	cpus := "none"
	if cfg.Quota > 0 {
		cpus = fmt.Sprint(float64(cfg.Quota) / float64(cfg.Period))
	}
	return fmt.Sprintf("| %s | %v | %d/%d | %d/%d | %d/%d |\n", cpus, cfg.Period,
		match[Baseline], runs[Baseline], match[Stressed], runs[Stressed], throttled, cfg.Pairs)
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	slices.Sort(v)
	m := len(v) / 2
	if len(v)%2 == 1 {
		return v[m]
	}
	return (v[m-1] + v[m]) / 2
}
