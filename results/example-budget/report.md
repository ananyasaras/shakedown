# Shakedown report: TestFinishesWithinBudget

- Package: `budget`
- Signature: `work took .*, budget 250ms`
- Stress: 0.05 CPUs (`cpu.max` = 5ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 5, seed 1, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial

- Binary SHA-256: `f283cff3f5e48798b3f1a343e385fbeec07c491713675a63d3626ad2a4c6ef50`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 5 | 5 | 0 | 0 | 0 | 0 | 0/5 (0.0%-52.2%) | 41 | 42.1 | 0/5 |
| stressed | 5 | 0 | 5 | 0 | 0 | 0 | 5/5 (47.8%-100.0%) | 1374 | 77.3 | 5/5 |

Valid pairs: 5. Signature seen only under stress: 5; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.0312

## What failed

- 5 x stressed/match (e.g. `logs/0000-stressed.log`)

      work took N.Ns, budget Nms


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/examples/budget'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=5% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/results/example-budget.test' -test.run='^TestFinishesWithinBudget$' -test.count=1
    done
