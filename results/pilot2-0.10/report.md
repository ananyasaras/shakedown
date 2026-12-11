# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 10, seed 1, timeout 1m0s

- Binary SHA-256: `216f40bf9ad54b62410c9a294d7e46206da91355cee22b50f2e85c6f57479e2f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 10 | 10 | 0 | 0 | 0 | 0 | 0/10 (0.0%-30.8%) | 785 | 36.2 | 0/10 |
| stressed | 10 | 3 | 7 | 0 | 0 | 0 | 7/10 (34.8%-93.3%) | 733 | 52.1 | 10/10 |

Valid pairs: 10. Signature seen only under stress: 7; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.00781
