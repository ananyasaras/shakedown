# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 2, timeout 1m0s

- Binary SHA-256: `216f40bf9ad54b62410c9a294d7e46206da91355cee22b50f2e85c6f57479e2f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 784 | 36.7 | 0/200 |
| stressed | 200 | 61 | 139 | 0 | 0 | 0 | 139/200 (62.6%-75.8%) | 747 | 51.6 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 139; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1.43e-42
