# Shakedown report: TestRandomNumbers

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

> Warning: The CPU quota throttled only 16 of 100 stressed runs. Lower -cpus or raise -count.

- Package: `github.com/quic-go/quic-go/internal/utils`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 10ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `5628f876fb2d897d08fa823a8424db60b35e467af704bca7787f129150b7ab09`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 5 | 5.8 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 5 | 5.6 | 16/100 |

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/quic-go/internal/utils'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/sample/quic.test' -test.run='^TestRandomNumbers$' -test.count=1
    done
