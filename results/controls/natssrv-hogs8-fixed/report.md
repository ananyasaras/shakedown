# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 61, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `4112ad8ad445dfb95856fa31167e218a0aa4e05ac3aa42c6497fe8a94f03dfb6`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 226 | 34.1 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 261 | 31.2 | 0/100 |

Competing processes used a median 1225 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce

Run the same command again with a new -out; config.json lists every setting.
