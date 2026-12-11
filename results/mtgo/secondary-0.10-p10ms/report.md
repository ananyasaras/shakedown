# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 50, seed 12, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 50 | 38 | 12 | 0 | 0 | 0 | 12/50 (13.1%-38.2%) | 52 | 64.7 | 0/50 |
| stressed | 50 | 24 | 26 | 0 | 0 | 0 | 26/50 (37.4%-66.3%) | 1038 | 105.9 | 50/50 |

Valid pairs: 50. Signature seen only under stress: 18; only at baseline: 4.
Exact McNemar test, one-sided (stress > baseline): p = 0.00217

## What failed

- 26 x stressed/match (e.g. `logs/0002-stressed.log`)

      reconnect manager remained running after Stop

- 12 x baseline/match (e.g. `logs/0014-baseline.log`)

      reconnect manager remained running after Stop


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/mtgo/telegram'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/mtgo.test' -test.run='^TestReconnectManagerConcurrentStartStop$' -test.count=100
    done
