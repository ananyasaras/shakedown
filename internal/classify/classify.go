// Package classify decides what one test execution showed.
package classify

import (
	"bufio"
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// Outcome is the class of one execution.
type Outcome string

const (
	Pass    Outcome = "pass"
	Match   Outcome = "match"   // the target test failed with the target signature
	Other   Outcome = "other"   // the target test failed some other way
	Timeout Outcome = "timeout" // the harness killed the run
	Invalid Outcome = "invalid" // no trustworthy verdict: crash, test not run, skipped
)

var crashLine = regexp.MustCompile(`(?m)^(panic|fatal error): `)

// Event is the subset of `go test -json` output that matters here.
type Event struct {
	Action string
	Test   string
	Output string
}

// Classify reads test2json events for one execution of the named test.
//
// Only output belonging to the test or its subtests is searched, so the same
// message printed by a different test never counts as a match.
func Classify(events []byte, test string, signature *regexp.Regexp, exitCode int, timedOut bool) (Outcome, string) {
	if timedOut {
		return Timeout, ""
	}
	var out strings.Builder
	verdict := ""
	s := bufio.NewScanner(bytes.NewReader(events))
	s.Buffer(nil, 16<<20)
	for s.Scan() {
		var e Event
		if json.Unmarshal(s.Bytes(), &e) != nil {
			continue
		}
		if e.Test != test && !strings.HasPrefix(e.Test, test+"/") {
			continue
		}
		out.WriteString(e.Output)
		// With -test.count=N there is one verdict per repetition: any failure
		// wins, so a later pass cannot hide it.
		if e.Test == test && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") && verdict != "fail" {
			verdict = e.Action
		}
	}
	if s.Err() != nil {
		return Invalid, out.String()
	}
	text := out.String()
	switch {
	// A panic or runtime fatal error ends the process with status 2 and leaves
	// no verdict for the test. It is still a failure of this test when the
	// crash report was printed while the test was running.
	case exitCode == 2 && crashLine.MatchString(framing.Replace(text)):
		if signature.MatchString(framing.Replace(text)) {
			return Match, text
		}
		return Other, text
	case verdict == "pass" && exitCode == 0:
		return Pass, text
	case verdict == "fail" && exitCode == 1:
		if signature.MatchString(text) {
			return Match, text
		}
		return Other, text
	}
	return Invalid, text
}
