# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was less frequent after the change: 17/100 before, 0/100 after (p = 7.63e-06). This does not prove it is gone: the data allow a rate after the change of up to 3.6% (95% interval).**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Conditions for both builds: 8 competing busy processes; each build restricted to 4 CPUs, GOMAXPROCS=4
- Planned pairs: 100, seed 83, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256 before: `42e448c194052e321c0bb2df2bb865b524550a8ab80b598832548394d52061ca`
- Binary SHA-256 after: `ba1613da1a3e5ba5e45509cc976ef4f2755cb54d3aef959ae1f7ad7750ac0a42`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| before | 100 | 83 | 17 | 0 | 0 | 0 | 17/100 (10.2%-25.8%) | 178 | 25.1 | 0/100 |
| after | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 179 | 24.7 | 0/100 |

Competing processes used a median 899 CPU ms per trial.

Valid pairs: 100. Signature seen only before: 17; only after: 0.
Exact McNemar test, one-sided (before > after): p = 7.63e-06; two-sided: p = 1.53e-05

## What failed

- 17 x before/match (e.g. `logs/0000-before.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
