# Shakedown report: Test/AggregatedConnectivityStateAndAutoConnect

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

- Package: `google.golang.org/grpc/balancer/autosharding`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `b2272e2f87cb096e15ee57c25d511d8f9343c1c03d9266b109adc934770c6e69`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 28 | 9.3 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 57 | 9.7 | 84/100 |

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/grpc-go/balancer/autosharding'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sample/grpc.test' -test.run='^Test$/^AggregatedConnectivityStateAndAutoConnect$' -test.count=1
    done
