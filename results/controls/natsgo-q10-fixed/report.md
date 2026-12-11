# Shakedown report: TestKeyValueWithSources

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

- Package: `github.com/nats-io/nats.go/jetstream/test`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 61, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `22f04fc6150fb1fee36101aa16fab97efe8888363ec32689882df2b7dc5a134d`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 424 | 38.5 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 540 | 40.0 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/nats.go-fixed/jetstream/test'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/sample/natsgo-fixed.test' -test.run='^TestKeyValueWithSources$' -test.count=1
    done
