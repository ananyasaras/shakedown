# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 0.05 CPUs (`cpu.max` = 5ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 50, seed 12, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 50 | 39 | 11 | 0 | 0 | 0 | 11/50 (11.5%-36.0%) | 49 | 62.4 | 0/50 |
| stressed | 50 | 34 | 16 | 0 | 0 | 0 | 16/50 (19.5%-46.7%) | 2517 | 129.5 | 50/50 |

Valid pairs: 50. Signature seen only under stress: 12; only at baseline: 7.
Exact McNemar test, one-sided (stress > baseline): p = 0.18

## What failed

- 16 x stressed/match (e.g. `logs/0001-stressed.log`)

      reconnect manager remained running after Stop

- 11 x baseline/match (e.g. `logs/0002-baseline.log`)

      reconnect manager remained running after Stop


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/mtgo/telegram'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=5% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/mtgo.test' -test.run='^TestReconnectManagerConcurrentStartStop$' -test.count=100
    done
