# Shakedown report: TestKeyValueWithSources

**The failure was more frequent under this stress: 0/100 without stress, 5/100 with it (p = 0.0312). If you chose this setting after trying others, confirm it with a new run.**

- Package: `github.com/nats-io/nats.go/jetstream/test`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `e271f5d432982301a06ae817d819b33697fccedeb2ea7fba59a0f0b1758068f7`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 470 | 33.0 | 0/100 |
| stressed | 100 | 95 | 5 | 0 | 0 | 0 | 5/100 (1.6%-11.3%) | 611 | 34.2 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 5; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.0312; two-sided: p = 0.0625

## What failed

- 5 x stressed/match (e.g. `logs/0005-stressed.log`)

      Unexpected error: nats: key not found


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats.go/jetstream/test'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/sample/natsgo.test' -test.run='^TestKeyValueWithSources$' -test.count=1
    done
