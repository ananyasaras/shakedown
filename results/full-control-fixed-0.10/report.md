# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 2, timeout 1m0s

- Binary SHA-256: `d310e26875fc7411d5f8735b907c356dd6cc86d3a24da5b662d23328b29f7e8e`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 16 | 23.2 | 0/200 |
| stressed | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 298 | 38.6 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1
