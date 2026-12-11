# Shakedown report: TestMQTTRetainedMessageWithDelSubjectIsNotRestored

**No difference shown: 0/100 without stress, 4/100 with it (p = 0.0625). The failure was reproduced under stress, but at least 5 such runs (and none without stress) are needed to show an increase.**

- Package: `github.com/nats-io/nats-server/v2/server`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `6dde16074af9e053aec5c2996ac9cdd1c2a5a598b652e58efae33dfff1f7c09f`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 235 | 39.1 | 0/100 |
| stressed | 100 | 96 | 4 | 0 | 0 | 0 | 4/100 (1.1%-9.9%) | 463 | 42.5 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 4; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.0625; two-sided: p = 0.125

## What failed

- 4 x stressed/match (e.g. `logs/0004-stressed.log`)

      Error reading data: read tcp N.N.N.N:N->N.N.N.N:N: i/o timeout


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats-server/server'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sample/natssrv.test' -test.run='^TestMQTTRetainedMessageWithDelSubjectIsNotRestored$' -test.count=1
    done
