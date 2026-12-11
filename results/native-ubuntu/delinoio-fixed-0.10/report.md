# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

**The signature was never seen (0/200 without stress, 0/200 with it). This does not show the failure is unrelated to load.**

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 82, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `ad024e19c2c8d15bbda2d8e6b426eb00a279ebc8fe8210281f73c6bb61c0ed44`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 16 | 23.7 | 0/200 |
| stressed | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 235 | 29.9 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/delinoio-mono-fixed/go/sandrun'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sandrun-fixed.test' -test.run='^TestTransferWriteResumeAndNextChunkBudget$' -test.count=1
    done
