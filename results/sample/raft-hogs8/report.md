# Shakedown report: TestRaft_LeadershipTransferLeaderRejectsClientRequests

**The signature was never seen (0/100 without stress, 0/100 with it). This does not show the failure is unrelated to load.**

- Package: `github.com/hashicorp/raft`
- Signature: `(?s).`
- Stress: 8 competing busy processes; both arms restricted to 4 CPUs, GOMAXPROCS=4 in both arms
- Planned pairs: 100, seed 51, timeout 1m0s
- Each trial runs the test 1 time(s); one failure fails the trial
- Binary SHA-256: `670c01ab9f79bb15d1a680c312224bb32325715d75e47421a6911c1f7946e4a4`

| arm | runs | pass | match | other | timeout | invalid | match rate (95% CI) | median wall ms | median test CPU ms | throttled runs |
|---|---|---|---|---|---|---|---|---|---|---|
| baseline | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 173 | 14.3 | 0/100 |
| stressed | 100 | 100 | 0 | 0 | 0 | 0 | 0/100 (0.0%-3.6%) | 189 | 6.1 | 0/100 |

Competing processes used a median 1002 CPU ms per stressed trial.

Valid pairs: 100. Signature seen only under stress: 0; only at baseline: 0.
Exact McNemar test, one-sided (stress > baseline): p = 1; two-sided: p = 1

## What failed

Nothing: every run passed.

## Reproduce

Run the same command again with a new -out; config.json lists every setting.
