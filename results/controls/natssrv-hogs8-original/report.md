# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was more frequent under this stress: 3/100 without stress, 18/100 with it (p = 0.000364). If you chose this setting after trying others, confirm it with a new run.**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 61, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 97 | 3 | 0 | 0 | 0 | 3/100 (0.6%-8.5%) | 226 | 33.6 | 0/100 |
| stressed | 100 | 82 | 18 | 0 | 0 | 0 | 18/100 (11.0%-26.9%) | 270 | 29.9 | 0/100 |

Competing processes used a median 1262 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 17; only at baseline: 2.
Exact McNemar test, one-sided (stress > baseline): p = 0.000364; two-sided: p = 0.000729

## What failed

- 18 x stressed/match (e.g. `logs/0004-stressed.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout

- 3 x baseline/match (e.g. `logs/0024-baseline.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
