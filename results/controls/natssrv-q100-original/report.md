# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**No difference shown: 1/100 without stress, 3/100 with it (p = 0.313).**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 61, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 99 | 1 | 0 | 0 | 0 | 1/100 (0.0%-5.4%) | 224 | 33.6 | 0/100 |
| stressed | 100 | 97 | 3 | 0 | 0 | 0 | 3/100 (0.6%-8.5%) | 406 | 39.1 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 3; only at baseline: 1.
Exact McNemar test, one-sided (stress > baseline): p = 0.313; two-sided: p = 0.625

## What failed

- 3 x stressed/match (e.g. `logs/0059-stressed.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout

- 1 x baseline/match (e.g. `logs/0022-baseline.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats-server/server'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sample/natssrv.test' -test.run='^TestMQTTRetainedMessageWithDelSubjectIsNotRestored$' -test.count=1
    done
