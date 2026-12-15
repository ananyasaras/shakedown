// Command shakedown checks whether a CPU limit makes a known test failure
// happen more often.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ananyasaras/shakedown/internal/cgroup"
	"github.com/ananyasaras/shakedown/internal/classify"
	"github.com/ananyasaras/shakedown/internal/experiment"
)

// delegatedEnv marks the copy of shakedown that already runs in its own scope.
const delegatedEnv = "SHAKEDOWN_DELEGATED"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "shakedown:", err)
		os.Exit(1)
	}
}

const usage = `shakedown tests whether CPU pressure makes a known Go test failure more frequent.

Usage:
  shakedown -dir PKGDIR -test NAME -signature REGEXP -out NEWDIR [flags]
  shakedown ... -after-dir PKGDIR2      compare two builds under the same conditions
  shakedown signature < failure.log    print a signature for the first failure
  shakedown report RESULTDIR           re-print a finished experiment
  shakedown -version                   print the version

Flags:
`

func run(args []string) error {
	// `shakedown hog DURATION` is the competing process: it only burns CPU,
	// and stops by itself in case nothing kills it.
	if len(args) == 2 && args[0] == "hog" {
		d, err := time.ParseDuration(args[1])
		if err != nil {
			return err
		}
		for start := time.Now(); time.Since(start) < d; {
		}
		return nil
	}
	if len(args) == 1 && (args[0] == "-version" || args[0] == "--version") {
		fmt.Printf("shakedown %s (%s)\n", version(), runtime.Version())
		return nil
	}
	// `shakedown report DIR` re-renders a finished experiment.
	if len(args) == 2 && args[0] == "report" {
		cfg, _, results, err := experiment.Load(args[1])
		if err != nil {
			return err
		}
		text, err := render(args[1], cfg, results)
		fmt.Print(text)
		return err
	}
	// `shakedown signature < ci.log` prints a regexp for the first failure.
	if len(args) == 1 && args[0] == "signature" {
		log, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		sig, err := classify.Signature(string(log))
		if err != nil {
			return err
		}
		fmt.Println(sig)
		return nil
	}
	fs := flag.NewFlagSet("shakedown", flag.ContinueOnError)
	var cfg experiment.Config
	var cpus, periods, out string
	fs.StringVar(&cfg.Binary, "bin", "", "test binary made by go test -c (default: build it from -dir)")
	fs.StringVar(&cfg.Dir, "dir", ".", "package directory to run the binary in")
	fs.StringVar(&cfg.Package, "pkg", "", "package import path (default: ask go list in -dir)")
	fs.StringVar(&cfg.AfterBinary, "after-bin", "", "second test binary: compare it with -bin under the same conditions")
	fs.StringVar(&cfg.AfterDir, "after-dir", "", "second package directory (default for -after-bin: -dir)")
	fs.StringVar(&cfg.Test, "test", "", "test name; Parent/sub selects a subtest")
	fs.StringVar(&cfg.Signature, "signature", "", "regexp identifying the target failure")
	fs.StringVar(&cpus, "cpus", "0.1", "CPU limit of the stressed arm; a comma list sweeps; none for no quota")
	fs.StringVar(&periods, "period", "100ms", "cgroup quota period; a comma list sweeps")
	fs.IntVar(&cfg.Pin, "pin", 0, "restrict both arms to this many CPUs (0: no restriction)")
	fs.IntVar(&cfg.Hogs, "hogs", 0, "competing busy processes in the stressed arm; needs -pin; no quota unless -cpus is given")
	fs.IntVar(&cfg.GOMAXPROCS, "gomaxprocs", 4, "GOMAXPROCS in both arms")
	fs.IntVar(&cfg.Pairs, "pairs", 10, "baseline/stressed pairs")
	fs.IntVar(&cfg.Count, "count", 1, "test repetitions per trial (-test.count)")
	fs.DurationVar(&cfg.Timeout, "timeout", time.Minute, "kill a run after this long")
	fs.DurationVar(&cfg.TestTimeout, "test-timeout", 0, "go test's own -test.timeout; set below -timeout to count hangs as \"panic: test timed out\"")
	fs.Uint64Var(&cfg.Seed, "seed", 1, "seed for the order within pairs")
	fs.StringVar(&out, "out", "", "new directory for results")
	var env []string
	fs.Func("env", "variable for the test: NAME=VALUE, or NAME to copy it from your shell; repeatable; only names are saved", func(s string) error {
		env = append(env, s)
		return nil
	})
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return nil // asking for help is not a failure
	} else if err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (see shakedown -h)", fs.Arg(0))
	}
	// Asking for competitors means contention: do not also apply the default
	// quota unless -cpus was given.
	cpusGiven := false
	fs.Visit(func(f *flag.Flag) { cpusGiven = cpusGiven || f.Name == "cpus" })
	if cfg.Hogs > 0 && !cpusGiven {
		cpus = "none"
	}
	if cfg.Test == "" || cfg.Signature == "" || out == "" {
		return errors.New("-test, -signature and -out are required")
	}
	if cfg.Hogs > 0 && cfg.Pin < 1 {
		return errors.New("-hogs needs -pin: without it the competitors just use other CPUs")
	}
	comparing := cfg.AfterBinary != "" || cfg.AfterDir != ""
	if cpus == "none" && cfg.Hogs < 1 && !comparing {
		return errors.New("-cpus none needs -hogs, or the two arms are identical")
	}
	limits, err := parseLimits(cpus, periods)
	if err != nil {
		return err
	}
	if comparing && len(limits) > 1 {
		return errors.New("a comparison takes one -cpus and one -period, not a sweep")
	}
	if cfg.Pairs < 1 || cfg.Count < 1 || cfg.GOMAXPROCS < 1 {
		return errors.New("need pairs >= 1, count >= 1, gomaxprocs >= 1")
	}
	cfg.Quota, cfg.Period = limits[0].quota, limits[0].period
	if cfg.ExtraEnv, cfg.ExtraEnvNames, err = parseEnv(env); err != nil {
		return err
	}

	if os.Getenv(delegatedEnv) == "" {
		return reexec()
	}

	if cfg.Dir, err = filepath.Abs(cfg.Dir); err != nil {
		return err
	}
	if cfg.Package == "" {
		list := exec.Command("go", "list", ".")
		list.Dir, list.Stderr = cfg.Dir, os.Stderr
		name, err := list.Output()
		if err != nil {
			return fmt.Errorf("go list in %s: %w", cfg.Dir, err)
		}
		cfg.Package = strings.TrimSpace(string(name))
	}
	// Refuse before building: the build writes next to -out, and must not
	// replace the binary that an earlier run in -out was recorded against.
	if err := mustNotExist(out); err != nil {
		return err
	}
	// Build once, before any quota exists, so every run uses the same bytes.
	if cfg.Binary, err = prepare(cfg.Binary, cfg.Dir, filepath.Clean(out)+".test"); err != nil {
		return err
	}
	if comparing {
		if cfg.AfterDir == "" {
			cfg.AfterDir = cfg.Dir
		} else if cfg.AfterDir, err = filepath.Abs(cfg.AfterDir); err != nil {
			return err
		}
		if cfg.AfterBinary, err = prepare(cfg.AfterBinary, cfg.AfterDir, filepath.Clean(out)+".after.test"); err != nil {
			return err
		}
	}
	// A small explicit environment: nothing from the caller's shell can
	// change the test without showing up in config.json.
	cfg.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"GOMAXPROCS=" + strconv.Itoa(cfg.GOMAXPROCS),
	}
	cfg.Host = host()
	if cfg.Hogs > 0 {
		self, err := os.Executable()
		if err != nil {
			return err
		}
		cfg.HogCommand = []string{self, "hog", (2 * cfg.Timeout).String()}
	}
	parent, err := cgroup.Setup()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	sandbox := experiment.CgroupSandbox{Parent: parent}
	if len(limits) == 1 {
		report, err := one(ctx, sandbox, cfg, out)
		fmt.Print("\n", report)
		return err
	}

	// A sweep is several ordinary experiments side by side.
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		return err
	}
	summary := sweepHeader
	for _, l := range limits {
		cfg.Quota, cfg.Period = l.quota, l.period
		name := fmt.Sprintf("cpus%g-period%v", float64(l.quota)/float64(l.period), l.period)
		fmt.Printf("\n== %s\n", name)
		if _, err := one(ctx, sandbox, cfg, filepath.Join(out, name)); err != nil {
			return err
		}
		saved, _, results, err := experiment.Load(filepath.Join(out, name))
		if err != nil {
			return err
		}
		summary += experiment.SweepRow(saved, results)
	}
	fmt.Print("\n", summary)
	return os.WriteFile(filepath.Join(out, "sweep.md"), []byte(summary), 0o644)
}

const sweepHeader = `# Sweep (EXPLORATORY)

Picking the best row after looking at all of them overstates the effect. Confirm the
chosen setting with a new run (new -seed, new -out) before claiming anything.

| CPUs | period | unlimited match | capped match | throttled runs |
|---|---|---|---|---|
`

// one runs a single experiment and saves its report.
func one(ctx context.Context, sandbox experiment.Sandbox, cfg experiment.Config, out string) (string, error) {
	done, total := 0, 2*cfg.Pairs
	_, err := experiment.Run(ctx, sandbox, cfg, out, func(r experiment.Result) {
		done++
		// The date and time make a pause (such as a sleeping laptop) visible.
		fmt.Printf("%s [%d/%d] pair %d %-8s %-7s %6.0fms throttled=%d\n", r.Start.Format("01-02 15:04:05"),
			done, total, r.Pair, r.Arm, r.Outcome, r.WallMS, r.CPUStat["nr_throttled"])
	})
	if err != nil {
		return "", err
	}
	// Reload from disk: the saved files, not memory, are the record.
	saved, _, results, err := experiment.Load(out)
	if err != nil {
		return "", err
	}
	report, err := render(out, saved, results)
	if err != nil {
		return "", err
	}
	var machine any
	if saved.Comparing() {
		machine = experiment.Compare(saved, results)
	} else {
		machine = experiment.Summarize(saved, results)
	}
	summary, err := json.MarshalIndent(machine, "", "  ")
	if err != nil {
		return "", err
	}
	return report, errors.Join(
		os.WriteFile(filepath.Join(out, "report.md"), []byte(report), 0o644),
		os.WriteFile(filepath.Join(out, "summary.json"), append(summary, '\n'), 0o644))
}

// prepare returns the absolute path of the test binary to run: the one given,
// or one built from dir at target.
func prepare(binary, dir, target string) (string, error) {
	if binary != "" {
		return filepath.Abs(binary)
	}
	if err := mustNotExist(target); err != nil {
		return "", err
	}
	target, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	compile := exec.Command("go", "test", "-c", "-o", target, ".")
	compile.Dir, compile.Stdout, compile.Stderr = dir, os.Stderr, os.Stderr
	if err := compile.Run(); err != nil {
		return "", fmt.Errorf("build test binary in %s: %w", dir, err)
	}
	return target, nil
}

func mustNotExist(path string) error {
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s already exists (results are never overwritten)", path)
	}
	return nil
}

// parseEnv resolves the -env arguments into NAME=VALUE entries and their names.
func parseEnv(args []string) (env, names []string, err error) {
	for _, arg := range args {
		name, value, given := strings.Cut(arg, "=")
		switch {
		case name == "":
			return nil, nil, errors.New("-env needs a variable name")
		case name == "PATH" || name == "HOME" || name == "GOMAXPROCS":
			return nil, nil, fmt.Errorf("-env %s: already set by shakedown (GOMAXPROCS: use -gomaxprocs)", name)
		case slices.Contains(names, name):
			return nil, nil, fmt.Errorf("-env %s given twice", name)
		}
		if !given {
			var ok bool
			if value, ok = os.LookupEnv(name); !ok {
				return nil, nil, fmt.Errorf("-env %s: not set in your shell", name)
			}
		}
		env, names = append(env, name+"="+value), append(names, name)
	}
	return env, names, nil
}

type limit struct{ quota, period time.Duration }

// parseLimits crosses the two comma lists and applies the kernel's bounds
// (quota >= 1ms, period <= 1s) to every combination before anything runs.
func parseLimits(cpus, periods string) ([]limit, error) {
	var out []limit
	for p := range strings.SplitSeq(periods, ",") {
		period, err := time.ParseDuration(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("-period: %w", err)
		}
		for c := range strings.SplitSeq(cpus, ",") {
			if strings.TrimSpace(c) == "none" {
				out = append(out, limit{period: period})
				continue
			}
			n, err := strconv.ParseFloat(strings.TrimSpace(c), 64)
			if err != nil {
				return nil, fmt.Errorf("-cpus: %w", err)
			}
			l := limit{quota: time.Duration(n * float64(period)), period: period}
			if l.quota < time.Millisecond || period > time.Second {
				return nil, fmt.Errorf("cpus=%g period=%v: need cpus*period >= 1ms and period <= 1s", n, period)
			}
			if slices.Contains(out, l) {
				return nil, fmt.Errorf("cpus=%g period=%v given twice", n, period)
			}
			out = append(out, l)
		}
	}
	return out, nil
}

// render is the summary table followed by diagnostics from the saved logs.
func render(dir string, cfg experiment.Config, results []experiment.Result) (string, error) {
	details, err := experiment.Diagnose(dir, cfg, results)
	return experiment.Report(cfg, results) + details, err
}

// version is the module version Go stamped into the binary: the tag for an
// installed release, or one derived from the commit for a build from a clone.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// host records the machine and toolchain.
func host() map[string]string {
	kernel, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	goVersion, _ := exec.Command("go", "version").Output()
	return map[string]string{
		"shakedown": version(),
		"kernel":    strings.TrimSpace(string(kernel)),
		"go":        strings.TrimSpace(string(goVersion)),
		"cpus":      strconv.Itoa(runtime.NumCPU()),
	}
}

// reexec restarts shakedown in a systemd user scope whose cgroup subtree it
// owns. No root needed.
func reexec() error {
	systemdRun, err := exec.LookPath("systemd-run")
	if err != nil {
		return fmt.Errorf("systemd-run is needed to get a delegated cgroup: %w", err)
	}
	// Try an empty scope first: after exec, systemd-run's own message would be
	// all the user sees, and it does not say what to do.
	if out, err := exec.Command(systemdRun, "--user", "--scope", "--quiet", "--collect", "--", "true").CombinedOutput(); err != nil {
		return noSessionError(string(out), err)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	argv := append([]string{"systemd-run", "--user", "--scope", "--quiet", "--collect",
		"--property=Delegate=yes", "--description=shakedown", "--", self}, os.Args[1:]...)
	return syscall.Exec(systemdRun, argv, append(os.Environ(), delegatedEnv+"=1"))
}

func noSessionError(output string, err error) error {
	return fmt.Errorf(`cannot start a systemd user scope: %s (%w)

shakedown needs cgroup v2 and a systemd user session. Test it with:
    systemd-run --user --scope -- true
  over SSH or as a service user:  sudo loginctl enable-linger "$USER"
                                  export XDG_RUNTIME_DIR=/run/user/$(id -u)
  on WSL2:  add "systemd=true" under [boot] in /etc/wsl.conf, then run "wsl --shutdown" in Windows
  in a container:  there is usually no systemd; run on the host or a virtual machine`,
		strings.TrimSpace(output), err)
}
