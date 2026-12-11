package classify

import (
	"regexp"
	"testing"
)

func TestSignatureFromWrappedCIPaste(t *testing.T) {
	// As it appears in the PR description: wrapped over three lines.
	pasted := "  ```\ntransfer_test.go:285: wrote 0 bytes in 2 requests with progress []:\ndeadline_exceeded: sandrun: file transfer retry budget expired: context\ndeadline exceeded\n\n  ```\n"
	got, err := Signature(pasted)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(got)
	// Our own run: different line number, one line.
	if !re.MatchString(ciLine) {
		t.Errorf("%q does not match the unwrapped line", got)
	}
	if re.MatchString("    transfer_test.go:363: wrote 0 bytes in 2 requests with progress []: context deadline exceeded\n") {
		t.Errorf("%q also matches the outer-deadline failure", got)
	}
}

func TestSignatureStopsAtEndOfBlock(t *testing.T) {
	f, ok := FirstFailure("    a_test.go:5: first (1)\n--- FAIL: TestX (0.1s)\n    a_test.go:9: second\n")
	if !ok || f.Message != "first (1)" {
		t.Errorf("failure = %+v, %v", f, ok)
	}
}

func TestSignatureNeedsAnAssertion(t *testing.T) {
	if _, err := Signature("exit status 1\n"); err == nil {
		t.Error("want an error")
	}
}

func TestFirstFailureIgnoresTest2JSONFraming(t *testing.T) {
	// Byte layout of a raw log written with -test.v=test2json.
	raw := "\x16=== RUN   TestX\n\x0f    a_test.go:3: wrote 0 bytes\n\x16--- FAIL: TestX (0.82s)\n"
	f, ok := FirstFailure(raw)
	if !ok || f != (Failure{Assertion, "a_test.go", "wrote 0 bytes"}) {
		t.Errorf("FirstFailure = %+v, %v", f, ok)
	}
}
