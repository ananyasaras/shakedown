# Shakedown report: TestKeyValueWithSources

**No difference shown: 1/100 without stress, 1/100 with it (p = 0.75).**

- Package: `github.com/nats-io/nats.go/jetstream/test`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `e271f5d432982301a06ae817d819b33697fccedeb2ea7fba59a0f0b1758068f7`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 99 | 1 | 0 | 0 | 0 | 1/100 (0.0%-5.4%) | 471 | 33.2 | 0/100 |
| stressed | 100 | 99 | 1 | 0 | 0 | 0 | 1/100 (0.0%-5.4%) | 486 | 25.4 | 0/100 |

Competing processes used a median 2132 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 1; only at baseline: 1.
Exact McNemar test, one-sided (stress > baseline): p = 0.75; two-sided: p = 1

## What failed

- 1 x baseline/match (e.g. `logs/0012-baseline.log`)

      Unexpected error: nats: key not found

- 1 x stressed/match (e.g. `logs/0048-stressed.log`)

      Unexpected error: nats: key not found


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
