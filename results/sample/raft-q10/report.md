# Shakedown report: TestRaft_LeadershipTransferLeaderRejectsClientRequests

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

> Warning: 1 run(s) were killed at the 1m0s timeout and are not counted as the signature (see -test-timeout).

- Package: `github.com/hashicorp/raft`
- Signature: `(?s).`
- Stress: 0.1 CPUs (`cpu.max` = 1ms of every 10ms), GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `670c01ab9f79bb15d1a680c312224bb32325715d75e47421a6911c1f7946e4a4`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 174 | 14.4 | 0/100 |
| stressed | 100 | 99 | 0 | 0 | 1 | 0 | 0/100 (0.0%-3.6%) | 195 | 13.4 | 100/100 |

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

- 1 x stressed/timeout (e.g. `logs/0099-stressed.log`)

      (no assertion, panic or race report)


## Reproduce by hand (stressed condition, 20 runs)

    cd '$REPO/candidates/sample/raft'
    for i in $(seq 20); do
      GOMAXPROCS=4 systemd-run --user --scope --quiet -p CPUQuota=10% -p CPUQuotaPeriodSec=10ms -- \
        '$REPO/bin/sample/raft.test' -test.run='^TestRaft_LeadershipTransferLeaderRejectsClientRequests$' -test.count=1
    done
