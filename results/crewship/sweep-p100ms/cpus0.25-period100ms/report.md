# Shakedown report: TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted

- Package: `github.com/crewship-ai/crewship/internal/pipeline`
- Signature: `resume_hardening_test\.go:\d+:\s+run\s+run_toctou\s+never\s+reached\s+status\s+"interrupted"\s+\(last="completed",\s+err=<nil>\)`
- Stress: 0.25 CPUs (`cpu.max` = 25ms of every 100ms), GOMAXPROCS=4 in both arms
- Planned pairs: 20, seed 41, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial

- Binary SHA-256: `62bc88c9e51f8015026a3831847d6be0d62ad6a76f942509cd4771743fef19f0`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 20 | 20 | 0 | 0 | 0 | 0 | 0/20 (0.0%-16.8%) | 1107 | 106.0 | 0/20 |
| stressed | 20 | 20 | 0 | 0 | 0 | 0 | 0/20 (0.0%-16.8%) | 1494 | 140.7 | 20/20 |

Valid pairs: 20. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/crewship/internal/pipeline'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=25% -p CPUQuotaPeriodSec=100ms -- \
        '$REPO/bin/crewship.test' -test.run='^TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted$' -test.count=1
    done
