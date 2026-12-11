# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**The failure was more frequent under this stress: 2/100 without stress, 11/100 with it (p = 0.0112). If you chose this setting after trying others, confirm it with a new run.**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 61, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 98 | 2 | 0 | 0 | 0 | 2/100 (0.2%-7.0%) | 224 | 33.7 | 0/100 |
| stressed | 100 | 89 | 11 | 0 | 0 | 0 | 11/100 (5.6%-18.8%) | 478 | 39.6 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 11; only at baseline: 2.
Exact McNemar test, one-sided (stress > baseline): p = 0.0112; two-sided: p = 0.0225

## What failed

- 11 x stressed/match (e.g. `logs/0018-stressed.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout

- 2 x baseline/match (e.g. `logs/0009-baseline.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats-server/server'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/sample/natssrv.test' -test.run='^TestMQTTRetainedMessageWithDelSubjectIsNotRestored$' -test.count=1
    done
