# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was less frequent after the change: 18/100 before, 0/100 after (p = 3.81e-06). This does not prove it is gone: the data allow a rate after the change of up to 3.6% (95% interval).**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Conditions for both builds: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4
- Planned pairs: 100, seed 83, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256 before: `42e448c194052e321c0bb2df2bb865b524550a8ab80b598832548394d52061ca`
- Binary SHA-256 after: `ba1613da1a3e5ba5e45509cc976ef4f2755cb54d3aef959ae1f7ad7750ac0a42`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| before | 100 | 82 | 18 | 0 | 0 | 0 | 18/100 (11.0%-26.9%) | 563 | 46.3 | 100/100 |
| after | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 559 | 45.9 | 100/100 |

Valid pairs: 100. Signature seen only before: 18; only after: 0.
Exact McNemar test, one-sided (before > after): p = 3.81e-06; two-sided: p = 7.63e-06

## What failed

- 18 x before/match (e.g. `logs/0012-before.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
