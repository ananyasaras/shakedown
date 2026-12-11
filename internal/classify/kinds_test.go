package classify

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The fixtures are real output, made by testdata/kinds/regenerate.sh.
var kinds = []struct {
	log, test string
	exit      int
	kind      Kind   // "" when there is nothing to build a signature from
	message   string // substring of the first failure
}{
	{log: "Assert", test: "TestAssert", exit: 1, kind: Assertion, message: "value = 1, want 2"},
	{log: "Panic", test: "TestPanic", exit: 2, kind: Crash, message: "assignment to entry in nil map"},
	{log: "PanicOtherGoroutine", test: "TestPanicOtherGoroutine", exit: 2, kind: Crash, message: "worker 7 exploded"},
	{log: "PanicInSubtest", test: "TestPanicInSubtest", exit: 2, kind: Crash, message: "sub exploded"},
	{log: "FatalError", test: "TestFatalError", exit: 2, kind: Crash, message: "unlock of unlocked mutex"},
	{log: "Hang", test: "TestHang", exit: 2, kind: Crash, message: "test timed out"},
	{log: "Race", test: "TestRace", exit: 1, kind: Race, message: "DATA RACE"},
	{log: "SubFail", test: "TestSubFail", exit: 1, kind: Assertion, message: "subtest b broke"},
	{log: "Exit", test: "TestExit", exit: 1},
}

func convert(t *testing.T, name string) (raw string, events []byte) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "kinds", name+".log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "tool", "test2json", "-p", "kinds")
	cmd.Stdin = strings.NewReader(string(b))
	events, err = cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(b), events
}

// TestRealOutput checks, for every way of failing, that the signature derived
// from a log matches that failure and none of the others.
func TestRealOutput(t *testing.T) {
	for _, from := range kinds {
		t.Run(from.log, func(t *testing.T) {
			raw, events := convert(t, from.log)
			signature, err := Signature(raw)
			if from.kind == "" {
				if err == nil {
					t.Fatalf("Signature = %q, want an error", signature)
				}
				if got, _ := Classify(events, from.test, regexp.MustCompile("."), from.exit, false); got != Invalid {
					t.Errorf("outcome %q, want invalid", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if f, _ := FirstFailure(raw); f.Kind != from.kind || !strings.Contains(f.Message, from.message) {
				t.Errorf("FirstFailure = %+v", f)
			}
			re := regexp.MustCompile(signature)
			if got, _ := Classify(events, from.test, re, from.exit, false); got != Match {
				t.Errorf("own signature %q: outcome %q, want match", signature, got)
			}
			for _, other := range kinds {
				if other.log == from.log {
					continue
				}
				_, events := convert(t, other.log)
				if got, _ := Classify(events, other.test, re, other.exit, false); got == Match {
					t.Errorf("signature %q also matches %s", signature, other.log)
				}
			}
		})
	}
}

func TestPassIsNotAMatch(t *testing.T) {
	_, events := convert(t, "Pass") // logs the text of TestAssert's failure
	if got, _ := Classify(events, "TestPass", regexp.MustCompile("value = 1, want 2"), 0, false); got != Pass {
		t.Errorf("outcome %q, want pass", got)
	}
}
