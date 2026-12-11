# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 200, seed 21, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 200 | 140 | 60 | 0 | 0 | 0 | 60/200 (23.7%-36.9%) | 54 | 66.7 | 0/200 |
| stressed | 200 | 133 | 67 | 0 | 0 | 0 | 67/200 (27.0%-40.5%) | 141 | 63.7 | 0/200 |

Competing processes used a median 727 CPU ms per stressed trial.

Valid pairs: 200. Signature seen only under stress: 40; only at baseline: 33.
Exact McNemar test, one-sided (stress > baseline): p = 0.241; two-sided: p = 0.483

## What failed

- 67 x stressed/match (e.g. `logs/0000-stressed.log`)

      reconnect manager remained running after Stop

- 60 x baseline/match (e.g. `logs/0000-baseline.log`)

      reconnect manager remained running after Stop


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
