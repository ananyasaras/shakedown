# Shakedown report: TestReconnectManagerConcurrentStartStop

- Package: `github.com/mtgo-labs/mtgo/telegram`
- Signature: `connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 10, seed 20, timeout 1m0s
- Each trial runs the test 100 time(s); one failure fails the trial

- Binary SHA-256: `0dd42b243854accab83bf5985cd48f1a3acc6c212a9d22a11ca9eb8dfa7c1b6f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 10 | 5 | 5 | 0 | 0 | 0 | 5/10 (18.7%-81.3%) | 51 | 62.3 | 0/10 |
| stressed | 10 | 8 | 2 | 0 | 0 | 0 | 2/10 (2.5%-55.6%) | 126 | 58.5 | 0/10 |

Competing processes used a median 677 CPU ms per stressed trial.

Valid pairs: 10. Signature seen only under stress: 1; only at baseline: 4.
Exact McNemar test, one-sided (stress > baseline): p = 0.969

## What failed

- 5 x baseline/match (e.g. `logs/0001-baseline.log`)

      reconnect manager remained running after Stop

- 2 x stressed/match (e.g. `logs/0006-stressed.log`)

      reconnect manager remained running after Stop


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
