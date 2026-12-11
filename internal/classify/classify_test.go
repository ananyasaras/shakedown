package classify

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

const name = "TestTransferWriteResumeAndNextChunkBudget"

// ciLine is the failure from the Windows CI job, as quoted in delinoio/mono
// PR #3416 (line wrapping removed).
const ciLine = "    transfer_test.go:285: wrote 0 bytes in 2 requests with progress []: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded\n"

func events(t *testing.T, evs ...Event) []byte {
	t.Helper()
	var b []byte
	for _, e := range evs {
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b = append(append(b, line...), '\n')
	}
	return b
}

func TestClassify(t *testing.T) {
	raw, err := os.ReadFile("../../scripts/signatures/delinoio.txt")
	if err != nil {
		t.Fatal(err)
	}
	sig := regexp.MustCompile(strings.TrimSpace(string(raw)))
	failed := func(test, output string) []Event {
		return []Event{{"output", test, output}, {"fail", test, ""}}
	}
	for _, tc := range []struct {
		name     string
		events   []Event
		exit     int
		timedOut bool
		want     Outcome
	}{
		{name: "CI failure", events: failed(name, ciLine), exit: 1, want: Match},
		{name: "other line and counts", events: failed(name, strings.NewReplacer(":285:", ":363:", "in 2", "in 0").Replace(ciLine)), exit: 1, want: Match},
		{name: "outer deadline is another cause", events: failed(name, "transfer_test.go:363: wrote 0 bytes in 1 requests with progress []: context deadline exceeded\n"), exit: 1, want: Other},
		{name: "different assertion", events: failed(name, "transfer_test.go:367: first write and retry differ from the expected first chunk\n"), exit: 1, want: Other},
		{name: "message from another test", events: append(failed("TestOther", ciLine), failed(name, "boom\n")...), exit: 1, want: Other},
		{name: "pass", events: []Event{{"pass", name, ""}}, want: Pass},
		{name: "test never ran", exit: 0, want: Invalid},
		{name: "skip", events: []Event{{"skip", name, ""}}, want: Invalid},
		{name: "crash without verdict", events: []Event{{"output", name, ciLine}}, exit: 2, want: Invalid},
		{name: "panic after fail line", events: failed(name, ciLine), exit: 2, want: Invalid},
		{name: "failure then pass with -count", events: append(failed(name, ciLine), Event{"pass", name, ""}), exit: 1, want: Match},
		{name: "timeout wins", events: failed(name, ciLine), exit: -1, timedOut: true, want: Timeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := Classify(events(t, tc.events...), name, sig, tc.exit, tc.timedOut); got != tc.want {
				t.Errorf("Classify = %q, want %q", got, tc.want)
			}
		})
	}
}
