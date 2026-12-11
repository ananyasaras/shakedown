# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 13, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 152 | 48 | 0 | 0 | 0 | 48/200 (18.3%-30.5%) | 52 | 64.1 | 0/200 |
| stressed | 200 | 127 | 73 | 0 | 0 | 0 | 73/200 (29.8%-43.6%) | 1065 | 108.1 | 200/200 |

Valid pairs: 200. Signature seen only under stress: 54; only at baseline: 29.
Exact McNemar test, one-sided (stress > baseline): p = 0.00402

## What failed

- 73 x stressed/match (e.g. `logs/0010-stressed.log`)

      reconnect manager remained running after Stop

- 48 x baseline/match (e.g. `logs/0000-baseline.log`)

      reconnect manager remained running after Stop


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/mtgo/telegram'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/mtgo.test' -test.run='^TestReconnectManagerConcurrentStartStop$' -test.count=100
    done
