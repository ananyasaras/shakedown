# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 11, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 145 | 55 | 0 | 0 | 0 | 55/200 (21.4%-34.2%) | 53 | 66.3 | 0/200 |
| stressed | 200 | 136 | 64 | 0 | 0 | 0 | 64/200 (25.6%-38.9%) | 749 | 85.0 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 43; only at baseline: 34.
Exact McNemar test, one-sided (stress > baseline): p = 0.181

## What failed

- 64 x stressed/match (e.g. `logs/0001-stressed.log`)

      reconnect manager remained running after Stop

- 55 x baseline/match (e.g. `logs/0002-baseline.log`)

      reconnect manager remained running after Stop


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/mtgo/telegram'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/mtgo.test' -test.run='^TestReconnectManagerConcurrentStartStop$' -test.count=100
    done
