# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 50, seed 31, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial

- Binary SHA-256: `216f40bf9ad54b62410c9a294d7e46206da91355cee22b50f2e85c6f57479e2f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 50 | 50 | 0 | 0 | 0 | 0 | 0/50 (0.0%-7.1%) | 782 | 31.3 | 0/50 |
| stressed | 50 | 50 | 0 | 0 | 0 | 0 | 0/50 (0.0%-7.1%) | 841 | 33.8 | 0/50 |

Competing processes used a median 3573 CPU ms per stressed trial.

Valid pairs: 50. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce

Run the same command again with a new -out; config.json lists every setting.
