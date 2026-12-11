# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 10, seed 10, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `daf56b2de18e89dc5cac4f5cfec1087b67f66d1dc27392a0d60d4606850d86d7`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 10 | 0 | 10 | 0 | 0 | 0 | 10/10 (69.2%-100.0%) | 138 | 41.0 | 0/10 |
| stressed | 10 | 0 | 10 | 0 | 0 | 0 | 10/10 (69.2%-100.0%) | 356 | 44.8 | 10/10 |

Valid pairs: 10. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1

## What failed

- 10 x baseline/match (e.g. `logs/0000-baseline.log`)

      reconnect manager remained running after Stop

- 10 x stressed/match (e.g. `logs/0000-stressed.log`)

      reconnect manager remained running after Stop


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/mtgo/telegram'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/mtgo-forced.test' -test.run='^TestReconnectManagerConcurrentStartStop$' -test.count=100
    done
