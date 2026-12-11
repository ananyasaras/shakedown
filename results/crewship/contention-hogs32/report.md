# Shakedown report: TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted

- Package: `github.com/crewship-ai/crewship/internal/pipeline`
- Signature: `resume_hardening_test\.go:\d+:\s+run\s+run_toctou\s+never\s+reached\s+status\s+"interrupted"\s+\(last="completed",\s+err=<nil>\)`
- Stress: 32 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 42, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial

- Binary SHA-256: `62bc88c9e51f8015026a3831847d6be0d62ad6a76f942509cd4771743fef19f0`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 1127 | 127.7 | 0/100 |
| stressed | 100 | 99 | 1 | 0 | 0 | 0 | 1/100 (0.0%-5.4%) | 2011 | 152.8 | 0/100 |

Competing processes used a median 8291 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 1; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 0.5; two-sided: p = 1

## What failed

- 1 x stressed/match (e.g. `logs/0056-stressed.log`)

      run run_toctou never reached status "interrupted" (last="completed", err=<nil>)


## Reproduce

Run the same command again with a new -out; config.json lists every setting.
