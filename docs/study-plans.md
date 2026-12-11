# Study plans

Validity criteria, selection rules and predictions, copied from the development log (headings shortened, plan text unchanged). Each was
written before the run it describes. The Git history of this repository does not independently prove that timing.

## delinoio benchmark

### Pilot validity criteria (written before pilot 2 was run)
Setup: 10 pairs, stressed 0.1 CPU (10ms/100ms), GOMAXPROCS=4 both arms, seed 1, timeout 60s.
Valid only if: (1) 20/20 recorded, status complete; (2) no invalid or timeout outcomes; (3) every stressed trial has cpu.max "10000 100000" and nr_throttled > 0, every baseline "max 100000" and nr_throttled 0; (4) every trial's /proc cgroup is its own trial group; (5) the binary reports gomaxprocs=4 under the stressed quota; (6) every "other" failure is read and explained.
Validity does NOT depend on the number of signature matches.

### Pre-registration of the full experiment (written before running it)
- PRIMARY: pinned binary, 0.1 CPU, GOMAXPROCS=4, 200 pairs, seed 2. Hypothesis: signature more frequent stressed than baseline. Test: exact McNemar, one-sided, alpha 0.05. Fixed n, no early stopping, no pooling with pilots.
- CONTROL: fixed revision 94cb667d (fake time), same settings, 200 pairs, seed 2. Prediction: 0 failures of any kind in both arms. Failures there would undermine the explanation.
- SECONDARY (descriptive, no significance claims): quotas 0.05, 0.15, 0.25, 0.5 CPU, 50 pairs each, seed 3. Prediction: match rate does not increase as the quota grows.

## mtgo benchmark: TestReconnectManagerConcurrentStartStop (a13a49c)

### Pre-registration (before any capped run)
- Each trial runs the test 100 times (one run is <1 ms of test work; a quota would rarely coincide). GOMAXPROCS=4, 100 ms period.
- PRIMARY: 0.1 CPU, 200 pairs, seed 11, exact McNemar one-sided, alpha .05.
- SECONDARY (descriptive): 0.05 CPU/100 ms, and 0.1 CPU with a 10 ms period, 50 pairs each, seed 12.
- My prediction: little or no effect (stressed match rate under 5%), because a quota freezes all threads together.
- Positive control (needed to read a null): a copy of the test that sleeps before the second Start must match in every trial.

### Pre-registration: confirmation of the period effect (written before running)
0.1 CPU, 10 ms period, 200 pairs, seed 13, exact McNemar one-sided, alpha .05. Fresh data only; the 50-pair
secondary run is not pooled. If p >= .05 the period effect is treated as not established.
- CONFIRMED: results/mtgo/confirm-0.10-p10ms, baseline 48/200, stressed 73/200, p = 0.004. Modest (+12.5 points).
  Not shown: that a 10 ms period is stronger than 100 ms (never compared directly).

## Contention stress (-pin, -hogs)

### Pre-registration (before the full run)
mtgo, pin 4, hogs 8, count 100, 200 pairs, seed 21. Question: does contention CHANGE the signature rate?
Test: exact McNemar, TWO-sided, alpha .05, because the pilot made the direction uncertain. Pilot not pooled.

### Pre-registration: contention on delinoio (descriptive, no significance claims)
Pinned binary, both arms on 4 CPUs, hogs 8 and hogs 32, 50 pairs each, seed 31. Prediction: fewer matches than
the 0.1 CPU quota's 70%, because each thread still gets a fair share of 4 CPUs.

## crewship benchmark

### Pre-registration (EXPLORATORY screening, no significance claims)
Quota sweep: cpus 0.05,0.1,0.25,0.5 x period 10ms,100ms, 20 pairs, seed 41. Contention: pin 4, hogs 8 and 32,
100 pairs each, seed 42. Any setting with matches gets a fresh pre-registered confirmation (200 pairs, new seed);
if none matches, report "not reproduced" with the upper confidence bounds and stop.
Amendment before any trial ran: 0.05 CPU x 10 ms is below the kernel's 1 ms minimum quota (the tool refused the
whole sweep). Split into 100 ms {0.05,0.1,0.25,0.5} and 10 ms {0.1,0.25,0.5}; same seed and pairs.

### Pre-registration: confirmation (written before running it; contention screen still running)
0.5 CPU, 100 ms, 500 pairs, seed 43, exact McNemar one-sided, alpha .05. Fresh data only. 0.5 chosen over 0.05
because trials are several times cheaper. If p >= .05, report the effect as not established.
Contention screen: hogs 8: 0/100 vs 1/100; hogs 32: 0/100 vs 1/100. Screen total: 4/340 stressed, 0/340 unlimited
(mixed settings, looked at before totalling: no p-value).

## Rule-based sample of flaky tests

### Selection rule (written before looking at any candidate)
Repositories, in this order: hashicorp/raft, hashicorp/memberlist, quic-go/quic-go, nats-io/nats.go,
grpc/grpc-go, panjf2000/ants, cockroachdb/pebble, nats-io/nats-server.
In each, walk default-branch commits newest first whose subject contains "flak". Take the FIRST commit that
(a) fixes one identifiable Test function, (b) states the failure text, or changes exactly one assertion so the
text is unambiguous, (c) needs no external service, (d) builds at the parent commit with the local Go.
At most one per repository; stop at 5 cases. Record every skip and why. Do not reject a case for looking
unlikely to respond.

### Protocol, identical for every case (no tuning)
Parent of the fix. Signature fixed before the first run. GOMAXPROCS=4. -race only if the report says the failure
was seen with it. Three conditions, 100 pairs each, seed 51: quota 0.1 CPU/100 ms; quota 0.1 CPU/10 ms;
contention pin 4 hogs 8. A case "responds" if a condition gives p < 0.05/3 (Bonferroni, one-sided).
Report every case and every condition, including those never seen.

### Rule amendments (made after reading commit messages and diffs, BEFORE building or running any case)
1. (b) dropped: commits seldom quote the failure. Signature is now `(?s).` = ANY failure of the target test, the same for
   all cases. The messages seen are reported and checked by hand against what the fix addressed.
2. Cost limit: one unstressed run must take under 5 s, so the fixed protocol (600 runs per case) is affordable.

### Walk (first qualifying commit per repository)
- raft: 831ddf8 removes a test, not a fix: skip. a94288a TestRaft_RecoverCluster: candidate (cost to be checked).
- memberlist: 4803c01, 02f5deb/19172aa, bbfeba3 each change several tests: skip unless a single-test one follows.
- quic-go: 81d1aff7 TestRandomNumbers (statistical check; taken although unlikely to respond).
- nats.go: e95c424 and a614d0b fix helpers shared by several tests: skip. 31953ef TestKeyValueWithSources.
- grpc-go: 5210090b TestAggregatedConnectivityStateAndAutoConnect.
- pebble (if needed): 84f48387 TestIteratorErrors. ants: no matching commits.

## Controls for the two reproduced sample flakes

### Pre-registration (written before the fixed versions were built or run)
Original and fixed binaries, the sample's three conditions, 100 pairs each, seed 61, signature `(?s).`,
GOMAXPROCS=4, original and fixed run back to back for each condition (run-controls.sh). Every message is read.
- Prediction: the fixed versions never fail with the original's message, in any condition.
- The original is rerun, so this also checks whether the sample result repeats. nats-server: expected to meet
  p < .0167 again at 10 ms and under contention. nats.go: uncertain (p = .031 before).
- A condition counts as a controlled result only if the original has at least 5 stressed matches there and
  the fixed version has 0. With fewer matches, 0 in the fixed version says little.

## Comparing two builds

### Pre-registration: nats-server fix, interleaved (written before running; run-compare.sh)
Same two binaries as the controls, now in one experiment per condition with before/after order random in each
pair. 0.1 CPU with 10 ms period, and 8 competitors on 4 CPUs; 100 pairs each, seed 71, signature `(?s).`.
Prediction: verdict fewer-after in both, one-sided p < .025 (two conditions), no failure after the fix.
If the old build fails fewer than 5 times in a condition, that condition cannot show anything. nats.go is
not included: its rate did not respond to stress, so there would be too few failures to compare.

## Native Linux replication

### Pre-registration (written before candidates were fetched, built or run)
Three of the published experiments, unchanged except for the machine and the seed. Binaries built with
`GOTOOLCHAIN=go1.27.5`, the toolchain of the WSL2 study (checked with `go version` on each binary).
Results under results/native-ubuntu/. Run in this order:
- A. delinoio original (64431b71), 0.1 CPU / 100 ms, 200 pairs, seed 81, signature.txt.
  WSL2: 0/200 -> 139/200. Prediction: verdict more-under-stress, one-sided p < .05.
  The rate itself may differ: the slack in the test is about 270 ms of real time, and this machine's speed differs.
- B. delinoio upstream-fixed (94cb667d), same settings, seed 82. WSL2: 0/200, 0/200.
  Prediction: no match in either arm. Any match is a failed control.
- C. nats-server before/after its fix, interleaved, the run-compare.sh protocol: 0.1 CPU / 10 ms, and
  pin 4 / hogs 8; 100 pairs each, seed 83, signature `(?s).`. WSL2: 14 -> 0 and 19 -> 0.
  Prediction in each condition: verdict fewer-after, one-sided p < .025 (two conditions), no failure after the
  fix. A condition where the old build fails fewer than 5 times cannot show anything: inconclusive, not failed.
  Every failure message is read; expected at mqtt_test.go:10321.
Each experiment is judged by its own prediction: replicated, not replicated, or inconclusive. No experiment is
repeated or extended because of its result. If one breaks for a mechanical reason, its directory is kept,
the cause is recorded, and it is run again into a new directory.
Known differences from WSL2, decided before running: a native kernel (7.0 vs 6.18-microsoft), real hybrid
cores where WSL2 showed 22 identical vCPUs (with -pin 4 the runs get CPUs 0-3: three P-cores, two of them SMT
siblings of one core), frequency scaling under `powersave`. A difference in rates cannot be pinned on any one of these.
