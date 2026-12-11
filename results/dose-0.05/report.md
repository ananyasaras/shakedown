# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.05 CPUs (`cpu.max` = 5ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 50, seed 3, timeout 1m0s

- Binary SHA-256: `216f40bf9ad54b62410c9a294d7e46206da91355cee22b50f2e85c6f57479e2f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 50 | 50 | 0 | 0 | 0 | 0 | 0/50 (0.0%-7.1%) | 782 | 35.4 | 0/50 |
| stressed | 50 | 0 | 50 | 0 | 0 | 0 | 50/50 (92.9%-100.0%) | 922 | 50.2 | 50/50 |

Valid pairs: 50. Signature seen only under stress: 50; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 8.88e-16
