# Shakedown report: TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted

- Package: `github.com/crewship-ai/crewship/internal/pipeline`
- Signature: `resume_hardening_test\.go:\d+:\s+run\s+run_toctou\s+never\s+reached\s+status\s+"interrupted"\s+\(last="completed",\s+err=<nil>\)`
- Stress: 0.5 CPUs (`cpu.max` = 50ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 500, seed 43, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial

- Binary SHA-256: `62bc88c9e51f8015026a3831847d6be0d62ad6a76f942509cd4771743fef19f0`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 500 | 500 | 0 | 0 | 0 | 0 | 0/500 (0.0%-0.7%) | 1103 | 100.2 | 0/500 |
| stressed | 500 | 499 | 1 | 0 | 0 | 0 | 1/500 (0.0%-1.1%) | 1157 | 101.5 | 499/500 |

Valid pairs: 500. Signature seen only under stress: 1; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.5; two-sided: p = 1

## What failed

- 1 x stressed/match (e.g. `logs/0046-stressed.log`)

      run run_toctou never reached status "interrupted" (last="completed", err=<nil>)


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/crewship/internal/pipeline'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=50% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/crewship.test' -test.run='^TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted$' -test.count=1
    done
