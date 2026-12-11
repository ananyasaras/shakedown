# Shakedown report: TestKeyValueWithSources

**No difference shown: 0/100 without stress, 2/100 with it (p = 0.25). The failure was reproduced under stress, but at least 5 such runs (and none without stress) are needed to show an increase.**

- Package: `github.com/nats-io/nats.go/jetstream/test`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `e271f5d432982301a06ae817d819b33697fccedeb2ea7fba59a0f0b1758068f7`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 473 | 37.2 | 0/100 |
| stressed | 100 | 98 | 2 | 0 | 0 | 0 | 2/100 (0.2%-7.0%) | 527 | 39.7 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 2; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.25; two-sided: p = 0.5

## What failed

- 2 x stressed/match (e.g. `logs/0009-stressed.log`)

      Unexpected error: nats: key not found


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats.go/jetstream/test'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sample/natsgo.test' -test.run='^TestKeyValueWithSources$' -test.count=1
    done
