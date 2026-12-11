# Shakedown report: TestTransferWriteResumeAndNextChunkBudget

**The failure was more frequent under this stress: 0/200 without stress, 34/200 with it (p = 5.82e-11). If you chose this setting after trying others, confirm it with a new run.**

- Package: `github.com/delinoio/mono/go/sandrun`
- Signature: `transfer_test\.go:\d+: wrote \d+ bytes in \d+ requests with progress \[[^\]]*\]: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 81, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `d228c47d64ff8d3c640a9aeed17d87495d96d4fa2a79e231fd12a31881b6b056`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 200 | 0 | 0 | 0 | 0 | 0/200 (0.0%-1.8%) | 777 | 31.4 | 0/200 |
| stressed | 200 | 166 | 34 | 0 | 0 | 0 | 34/200 (12.1%-22.9%) | 989 | 35.8 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 34; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 5.82e-11; two-sided: p = 1.16e-10

## What failed

- 34 x stressed/match (e.g. `logs/0014-stressed.log`)

      wrote N bytes in N requests with progress []: deadline_exceeded: sandrun: file transfer retry budget expired: context deadline exceeded


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/delinoio-mono/go/sandrun'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sandrun.test' -test.run='^TestTransferWriteResumeAndNextChunkBudget$' -test.count=1
    done
