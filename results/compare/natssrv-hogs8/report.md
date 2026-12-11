# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was less frequent after the change: 19/100 before, 0/100 after (p = 1.91e-06). This does not prove it is gone: the data allow a rate after the change of up to 3.6% (95% interval).**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Conditions for both builds: 8 competing busy processes; each build restricted to 4 CPUs, GOMAXPROCS=4
- Planned pairs: 100, seed 71, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256 before: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`
- Binary SHA-256 after: `4112ad8ad445dfb95856fa31167e218a0aa4e05ac3aa42c6497fe8a94f03dfb6`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| before | 100 | 81 | 19 | 0 | 0 | 0 | 19/100 (11.8%-28.1%) | 274 | 33.9 | 0/100 |
| after | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 267 | 30.6 | 0/100 |

Competing processes used a median 1260 CPU ms per trial.

Valid pairs: 100. Signature seen only before: 19; only after: 0.
Exact McNemar test, one-sided (before > after): p = 1.91e-06; two-sided: p = 3.81e-06

## What failed

- 19 x before/match (e.g. `logs/0001-before.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
