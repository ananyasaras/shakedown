package classify

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

var (
	digits    = regexp.MustCompile(`\d+`)
	addresses = regexp.MustCompile(`0x[0-9a-f]+`)
	// framing is what `-test.v=test2json` writes around report lines. It is
	// invisible in a terminal but breaks matching from the start of a line.
	framing = strings.NewReplacer("\x16", "", "\x0f", "", "\x0e", "")
)

// Failure is the first thing in a log that says why a test failed.
type Failure struct {
	Kind    Kind
	File    string // source file: of the assertion, or the first race frame
	Message string // assertion or crash text
}

// Kind is how a Go test failed.
type Kind string

const (
	Assertion Kind = "assertion" // t.Error, t.Fatal
	Crash     Kind = "crash"     // panic or runtime fatal error
	Race      Kind = "data race" // the race detector
)

var (
	// failureLine is how testing prints t.Error and t.Fatal output.
	failureLine = regexp.MustCompile(`^\s*([\w.-]+_test\.go):\d+: (.*)$`)
	// reportLine marks the start of the next block of go test output.
	reportLine = regexp.MustCompile(`^\s*(=== |--- |FAIL\b|PASS\b|ok\s)`)
	crashStart = regexp.MustCompile(`^\s*((?:panic|fatal error): .*?)(?: \[recovered[^\]]*\])?$`)
	raceFrame  = regexp.MustCompile(`^\s+(\S+\.go):\d+(?: \+0x[0-9a-f]+)?$`)
)

// FirstFailure finds the first assertion, crash or data race in a test log.
// An assertion's continuation lines are joined by single spaces.
func FirstFailure(log string) (Failure, bool) {
	var f Failure
	var parts []string
	for line := range strings.Lines(framing.Replace(log)) {
		line = strings.TrimRight(line, "\r\n")
		assertion := failureLine.FindStringSubmatch(line)
		if f.Kind == "" {
			if assertion != nil {
				f, parts = Failure{Kind: Assertion, File: assertion[1]}, []string{assertion[2]}
			} else if m := crashStart.FindStringSubmatch(line); m != nil {
				return Failure{Kind: Crash, Message: m[1]}, true
			} else if strings.TrimSpace(line) == "WARNING: DATA RACE" {
				f = Failure{Kind: Race, Message: "WARNING: DATA RACE"}
			}
			continue
		}
		if f.Kind == Race {
			// The first frame outside the Go installation names the code.
			if m := raceFrame.FindStringSubmatch(line); m != nil && !strings.Contains(m[1], "/src/runtime/") {
				f.File = path.Base(m[1])
				return f, true
			}
			continue
		}
		if assertion != nil || reportLine.MatchString(line) || strings.TrimSpace(line) == "" {
			break
		}
		parts = append(parts, line)
	}
	if f.Kind == Assertion {
		f.Message = strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
	}
	return f, f.Kind != ""
}

// Signature turns a pasted failure log into a regexp for the same failure.
//
// Line numbers and every other number are generalised, and any run of white
// space matches any other, because pasted logs are often re-wrapped. It is a
// starting point: read it before trusting it, since two different failures
// that differ only in a number will both match. A data race signature only
// names the first source file involved, so it is the coarsest of the three.
func Signature(log string) (string, error) {
	f, ok := FirstFailure(log)
	if !ok {
		return "", errors.New("no assertion (`name_test.go:LINE: message`), panic, fatal error or data race found in the log")
	}
	switch f.Kind {
	case Race:
		if f.File == "" {
			return "WARNING: DATA RACE", nil
		}
		return `(?s)WARNING: DATA RACE.*?\b` + regexp.QuoteMeta(f.File) + `:\d+`, nil
	case Crash:
		return generalise(f.Message), nil
	}
	return regexp.QuoteMeta(f.File) + `:\d+:\s+` + generalise(f.Message), nil
}

// generalise quotes a message, loosening numbers and white space.
func generalise(message string) string {
	words := strings.Fields(message)
	for i, w := range words {
		words[i] = digits.ReplaceAllString(addresses.ReplaceAllString(regexp.QuoteMeta(w), "ADDRESS"), `\d+`)
		words[i] = strings.ReplaceAll(words[i], "ADDRESS", `0x[0-9a-f]+`)
	}
	return strings.Join(words, `\s+`)
}
