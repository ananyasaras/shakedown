# Shakedown report: TestRandomNumbers

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

- Package: `github.com/quic-go/quic-go/internal/utils`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `5628f876fb2d897d08fa823a8424db60b35e467af704bca7787f129150b7ab09`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 5 | 5.4 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 20 | 5.2 | 0/100 |

Competing processes used a median 305 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce

Run the same command again with a new -out; config.json lists every setting.
