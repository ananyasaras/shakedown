package experiment

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/ananyasaras/shakedown/internal/classify"
)

var numbers = regexp.MustCompile(`\d+`)

// Diagnose lists what the non-passing runs in dir actually said, and how to
// run the stressed condition by hand.
func Diagnose(dir string, cfg Config, results []Result) (string, error) {
	type key struct{ arm, outcome, message string }
	count := map[key]int{}
	example := map[key]string{}
	readLog, err := logReader(dir)
	if err != nil {
		return "", err
	}
	for _, r := range results {
		if r.Outcome == classify.Pass {
			continue
		}
		log, err := readLog(r.Log)
		if err != nil {
			return "", err
		}
		message := "(no assertion, panic or race report)"
		if f, ok := classify.FirstFailure(string(log)); ok {
			message = f.Message
			if f.Kind == classify.Race {
				message += " involving " + f.File
			}
		}
		// Group messages that differ only in numbers.
		k := key{r.Arm, string(r.Outcome), numbers.ReplaceAllString(message, "N")}
		count[k]++
		if example[k] == "" {
			example[k] = r.Log
		}
	}
	keys := make([]key, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key) int {
		if d := count[b] - count[a]; d != 0 {
			return d
		}
		return strings.Compare(a.arm+a.outcome+a.message, b.arm+b.outcome+b.message)
	})

	var s strings.Builder
	s.WriteString("\n## What failed\n\n")
	if len(keys) == 0 {
		s.WriteString("Nothing: every run passed.\n")
	}
	for _, k := range keys {
		fmt.Fprintf(&s, "- %d x %s/%s (e.g. `%s`)\n\n      %s\n\n", count[k], k.arm, k.outcome, example[k], k.message)
	}
	if cfg.Hogs > 0 || cfg.Comparing() {
		// The competitors, or the second build, need the harness, so repeat it with a new -out.
		s.WriteString("\n## Reproduce\n\nRun the same command again with a new -out; config.json lists every setting.\n")
		return s.String(), nil
	}
	s.WriteString("\n## Reproduce by hand (stressed condition, 20 runs)\n\n")
	pin := ""
	if cfg.Pin > 0 {
		pin = fmt.Sprintf("taskset -c 0-%d ", cfg.Pin-1)
	}
	// Values are not saved: take them from the shell that runs this.
	vars := ""
	for _, name := range cfg.ExtraEnvNames {
		vars += fmt.Sprintf("%s=\"$%s\" ", name, name)
	}
	fmt.Fprintf(&s, "    cd %s\n    for i in $(seq 20); do\n      %sGOMAXPROCS=%d %ssystemd-run --user --scope --quiet -p CPUQuota=%g%% -p CPUQuotaPeriodSec=%dms -- \\\n        %s -test.run=%s -test.count=%d\n    done\n",
		shellQuote(cfg.Dir), vars, cfg.GOMAXPROCS, pin, 100*float64(cfg.Quota)/float64(cfg.Period),
		cfg.Period.Milliseconds(), shellQuote(cfg.Binary), shellQuote(RunPattern(cfg.Test)), cfg.Repeats())
	return s.String(), nil
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
