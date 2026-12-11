# Shakedown report: TestFinishesWithinBudget

**The failure was more frequent under this stress: 0/10 without stress, 10/10 with it (p = 0.000977). If you chose this setting after trying others, confirm it with a new run.**

- Package: `budget`
- Signature: `work took .*, budget 250ms`
- Stress: 0.05 CPUs (`cpu.max` = 5ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 10, seed 1, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `0b4633618374ec02eca8312fba2a7504c04d52ae1f1ce5cb53cc704f28374760`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 10 | 10 | 0 | 0 | 0 | 0 | 0/10 (0.0%-30.8%) | 43 | 42.8 | 0/10 |
| stressed | 10 | 0 | 10 | 0 | 0 | 0 | 10/10 (69.2%-100.0%) | 1429 | 74.9 | 10/10 |

Valid pairs: 10. Signature seen only under stress: 10; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.000977; two-sided: p = 0.00195

## What failed

- 10 x stressed/match (e.g. `logs/0000-stressed.log`)

      work took N.Ns, budget Nms


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/examples/budget'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=5% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/results/native-ubuntu-pilot.test' -test.run='^TestFinishesWithinBudget$' -test.count=1
    done
