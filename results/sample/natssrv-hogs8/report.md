# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was more frequent under this stress: 1/100 without stress, 21/100 with it (p = 5.48e-06). If you chose this setting after trying others, confirm it with a new run.**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 99 | 1 | 0 | 0 | 0 | 1/100 (0.0%-5.4%) | 227 | 36.1 | 0/100 |
| stressed | 100 | 79 | 21 | 0 | 0 | 0 | 21/100 (13.5%-30.3%) | 273 | 33.7 | 0/100 |

Competing processes used a median 1280 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 21; only at baseline: 1.
Exact McNemar test, one-sided (stress > baseline): p = 5.48e-06; two-sided: p = 1.1e-05

## What failed

- 21 x stressed/match (e.g. `logs/0000-stressed.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout

- 1 x baseline/match (e.g. `logs/0078-baseline.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
