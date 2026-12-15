package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseLimits(t *testing.T) {
	got, err := parseLimits("0.1, 0.5", "10ms,100ms")
	if err != nil || len(got) != 4 || got[0] != (limit{time.Millisecond, 10 * time.Millisecond}) {
		t.Fatalf("parseLimits = %v, %v", got, err)
	}
	for _, bad := range [][2]string{{"0.001", "100ms"}, {"1", "2s"}, {"x", "100ms"}, {"1", "x"}, {"0.1,0.1", "100ms"}} {
		if _, err := parseLimits(bad[0], bad[1]); err == nil {
			t.Errorf("parseLimits(%q, %q): want error", bad[0], bad[1])
		}
	}
}

func TestCommandLine(t *testing.T) {
	for _, arg := range []string{"-h", "-version"} {
		if err := run([]string{arg}); err != nil {
			t.Errorf("%s: %v", arg, err)
		}
	}
	for _, args := range [][]string{
		{},
		{"reprot", "dir"}, // a mistyped subcommand must not start an experiment
		{"-test", "T", "-signature", "x", "-out", "o", "-hogs", "2"},
		{"-test", "T", "-signature", "x", "-out", "o", "-cpus", "none"},
	} {
		if err := run(args); err == nil {
			t.Errorf("run(%q): want an error", args)
		}
	}
}

// TestEndToEnd drives the real command against examples/budget: signature from
// a log, build, paired runs in real cgroups, report.
func TestEndToEnd(t *testing.T) {
	if testing.Short() || exec.Command("systemd-run", "--user", "--scope", "--quiet", "--", "true").Run() != nil {
		t.Skip("needs a systemd user session")
	}
	tmp := t.TempDir()
	tool := filepath.Join(tmp, "shakedown")
	if out, err := exec.Command("go", "build", "-o", tool, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	sign := exec.Command(tool, "signature")
	sign.Stdin = strings.NewReader("    budget_test.go:1: work took 900ms, budget 250ms\n")
	signature, err := sign.Output()
	if err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(tmp, "run")
	cmd := exec.Command(tool, "-dir", "../../examples/budget", "-test", "TestFinishesWithinBudget",
		"-signature", `budget_test\.go:\d+: work took .*, budget 250ms`,
		"-cpus", "0.05,1", "-pairs", "2", "-out", out)
	cmd.Env = append(os.Environ(), delegatedEnv+"=")
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("shakedown: %v\n%s", err, log)
	}
	summary, err := os.ReadFile(filepath.Join(out, "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| 0.05 | 100ms | 0/2 | 2/2 | 2/2 |", "| 1 | 100ms | 0/2 | 0/2 |"} {
		if !strings.Contains(string(summary), want) {
			t.Errorf("summary lacks %q:\n%s\n%s", want, summary, log)
		}
	}
	// With -bin nothing is built, so nothing else creates the parent of -out: a
	// sweep must do it, as a single run does.
	nested := exec.Command(tool, "-bin", out+".test", "-dir", "../../examples/budget", "-pkg", "example",
		"-test", "TestFinishesWithinBudget", "-signature", "work took", "-cpus", "0.5,1", "-pairs", "1",
		"-out", filepath.Join(tmp, "new", "sweep"))
	nested.Env = cmd.Env
	if msg, err := nested.CombinedOutput(); err != nil {
		t.Errorf("sweep into a missing directory: %v\n%s", err, msg)
	}
	// Two builds from two directories, under no pressure: "before" fails.
	for dir, body := range map[string]string{"v1": `t.Error("boom")`, "v2": ""} {
		path := filepath.Join(tmp, dir)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, content := range map[string]string{
			"go.mod":    "module example\n\ngo 1.27\n",
			"x_test.go": "package x\nimport \"testing\"\nfunc TestX(t *testing.T) {" + body + "}\n",
		} {
			if err := os.WriteFile(filepath.Join(path, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	compare := exec.Command(tool, "-dir", filepath.Join(tmp, "v1"), "-after-dir", filepath.Join(tmp, "v2"),
		"-test", "TestX", "-signature", "boom", "-cpus", "none", "-pairs", "5", "-out", filepath.Join(tmp, "compare"))
	compare.Env = cmd.Env
	if msg, err := compare.CombinedOutput(); err != nil || !strings.Contains(string(msg), "5/5 before, 0/5 after") {
		t.Errorf("comparison: %v\n%s", err, msg)
	}
	if b, err := os.ReadFile(filepath.Join(tmp, "compare", "summary.json")); err != nil || !strings.Contains(string(b), `"verdict": "fewer-after"`) {
		t.Errorf("summary.json: %v\n%s", err, b)
	}

	// A subtest by name: the failing one, not its passing sibling.
	for name, want := range map[string]string{"TestSubFail/b": "2/2 without stress", "TestSubFail/a": "never seen", "TestSubFail/zz": "no test named"} {
		sub := exec.Command(tool, "-dir", "../../internal/classify/testdata/kinds", "-test", name,
			"-signature", "subtest b broke", "-pairs", "2", "-out", filepath.Join(tmp, "sub-"+name[len(name)-1:]))
		sub.Env = cmd.Env
		if msg, _ := sub.CombinedOutput(); !strings.Contains(string(msg), want) {
			t.Errorf("%s: output lacks %q:\n%s", name, want, msg)
		}
	}

	// -hogs alone is pure contention: no quota may sneak in from the default.
	hogs := exec.Command(tool, "-dir", "../../examples/budget", "-test", "TestFinishesWithinBudget",
		"-signature", "work took", "-pin", "1", "-hogs", "1", "-pairs", "1", "-out", filepath.Join(tmp, "hogs"))
	hogs.Env = cmd.Env
	if msg, err := hogs.CombinedOutput(); err != nil ||
		!strings.Contains(string(msg), "Stress: 1 competing busy processes; both arms restricted to 1 CPUs") {
		t.Errorf("contention run: %v\n%s", err, msg)
	}

	// Running again into the same -out must not rebuild over the old binary.
	before, err := os.Stat(out + ".test")
	if err != nil {
		t.Fatal(err)
	}
	again := exec.Command(tool, cmd.Args[1:]...)
	again.Env = cmd.Env
	if msg, err := again.CombinedOutput(); err == nil || !strings.Contains(string(msg), "already exists") {
		t.Errorf("second run: err %v, output %s", err, msg)
	}
	if after, err := os.Stat(out + ".test"); err != nil || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("binary was rewritten: %v", err)
	}
	if !strings.HasPrefix(string(signature), `budget_test\.go:\d+:\s+work`) {
		t.Errorf("signature = %s", signature)
	}
}

func TestParseEnv(t *testing.T) {
	t.Setenv("FROM_SHELL", "s3cret")
	env, names, err := parseEnv([]string{"A=x=y", "EMPTY=", "FROM_SHELL"})
	if err != nil || !slices.Equal(env, []string{"A=x=y", "EMPTY=", "FROM_SHELL=s3cret"}) ||
		!slices.Equal(names, []string{"A", "EMPTY", "FROM_SHELL"}) {
		t.Fatalf("parseEnv = %q, %q, %v", env, names, err)
	}
	for _, bad := range [][]string{{"=x"}, {"PATH=/x"}, {"GOMAXPROCS=1"}, {"A=1", "A=2"}, {"SHAKEDOWN_UNSET_VARIABLE"}} {
		if _, _, err := parseEnv(bad); err == nil {
			t.Errorf("parseEnv(%q): want error", bad)
		}
	}
}

// TestEnvReachesTest checks that -env values reach the test and are not saved.
func TestEnvReachesTest(t *testing.T) {
	if testing.Short() || exec.Command("systemd-run", "--user", "--scope", "--quiet", "--", "true").Run() != nil {
		t.Skip("needs a systemd user session")
	}
	tmp := t.TempDir()
	tool := filepath.Join(tmp, "shakedown")
	if out, err := exec.Command("go", "build", "-o", tool, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	pkg := filepath.Join(tmp, "pkg")
	if err := os.Mkdir(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"go.mod": "module needsenv\n\ngo 1.24\n",
		"env_test.go": `package needsenv

import (
	"os"
	"testing"
)

func TestNeedsEnv(t *testing.T) {
	if os.Getenv("DIRECT") != "value-direct" || os.Getenv("COPIED") != "value-copied" {
		t.Fatal("variables missing")
	}
}
`,
	} {
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(tmp, "run")
	cmd := exec.Command(tool, "-dir", pkg, "-test", "TestNeedsEnv", "-signature", "variables missing",
		"-env", "DIRECT=value-direct", "-env", "COPIED", "-cpus", "1", "-pairs", "1", "-out", out)
	cmd.Env = append(os.Environ(), delegatedEnv+"=", "COPIED=value-copied")
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("shakedown: %v\n%s", err, log)
	}
	results, err := os.ReadFile(filepath.Join(out, "results.jsonl"))
	if err != nil || strings.Count(string(results), `"outcome":"pass"`) != 2 {
		t.Fatalf("want two passing runs: %v\n%s", err, results)
	}
	for _, file := range []string{"config.json", "report.md", "summary.json", "results.jsonl"} {
		b, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "value-") {
			t.Errorf("%s contains a variable's value", file)
		}
		if file == "config.json" && !strings.Contains(string(b), `"COPIED"`) {
			t.Errorf("config.json does not name the variables:\n%s", b)
		}
	}
}

func TestNoUserSessionIsExplained(t *testing.T) {
	if _, err := exec.LookPath("systemd-run"); err != nil {
		t.Skip("needs systemd-run")
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	err := reexec() // returns only on failure
	if err == nil || !strings.Contains(err.Error(), "enable-linger") {
		t.Errorf("reexec without a session: %v", err)
	}
}
