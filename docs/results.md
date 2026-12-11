# Results

In order: delinoio (quota), mtgo (quota), contention stress, crewship, a sample chosen by rule, and a
replication of three experiments on native Linux.
Each experiment's logs are packed into `logs.tar.gz`.

## First benchmark: delinoio `TestTransferWriteResumeAndNextChunkBudget` under a CPU quota

Machine: WSL2 (kernel 6.18.58.1, 22 CPUs), go1.27.5, GOMAXPROCS=4 in both arms,
cpu.max period 100 ms. Pinned revision 64431b71. Run 2026-12-09/10. Raw data: `results/` (each
completed directory has SHA256SUMS).

### Against the pre-registered predictions ([study plans](study-plans.md))

| experiment | baseline signature | stressed signature | prediction | outcome |
|---|---|---|---|---|
| PRIMARY, 0.1 CPU, 200 pairs | 0/200 (0-1.8%) | 139/200 = 69.5% (62.6-75.8%) | stressed > baseline, McNemar one-sided, alpha .05 | supported, p = 1.4e-42 (139 discordant pairs, all one way) |
| CONTROL, fixed revision 94cb667d, 0.1 CPU, 200 pairs | 0/200 | 0/200 | no failures in either arm | met |
| SECONDARY, 0.05 CPU, 50 pairs | 0/50 | 50/50 | rate does not increase with quota | met (descriptive) |
| 0.15 CPU | 0/50 | 1/50 | | |
| 0.25 CPU | 0/50 | 0/50 | | |
| 0.5 CPU | 0/50 | 0/50 | | |

No other, invalid or timeout outcome in any completed run. Intervals are 95% Clopper-Pearson.

### What it shows
On this machine, a CPU quota of 0.1 CPU turns a test that did not fail in 200 unlimited runs into one
that fails about 70% of the time, with the same assertion message as the project's Windows CI job.

### Why (supported by the data, not proved)
- The test allows 650 ms for a chunk whose handler sleeps 375 ms, leaving about 270 ms.
- The fixed test, which cannot expire on real time, took a median 16 ms unlimited and 298 ms at
  0.1 CPU. That delay is about the size of the slack. (The fixed test also uses an in-memory pipe instead of loopback TCP, so
  treat this as a rough gauge.)
- Failure messages move earlier as the quota shrinks: mostly "in 2 requests" at 0.1 CPU
  (129 of 139), mostly "in 1 requests" at 0.05 CPU (29 of 50), a few "in 0 requests".
- Throttling alone is not enough: at 0.25 CPU, 37 of 50 stressed runs were throttled and none failed.

### Limitations
- One test, one machine, a virtualised kernel. No claim about other flaky tests.
- The original CI failures were on Windows and macOS. This does not show a CPU quota caused them;
  it shows this test fails the same way when CPU is scarce on Linux.
- A quota (periodic freezing) is not the same as competing load; the PR author's 18/200 under busy
  loops is not comparable with our rate.
- Go 1.27.5 here; the project's go.mod says 1.26.1. No -race (Linux CI does not use it).
- The control changes more than the clock (the whole test file was rewritten by the fix).
- The primary run was suspended for 8.6 h at pair 88 (host asleep). Nothing excluded. Post hoc:
  signature rate 57/89 before and 82/111 after; not a planned comparison, no test run.
- Secondary quotas are descriptive; no correction for multiple comparisons.
- The pilot (7/10) and results/pilot-0.10 (incomplete) are not pooled into anything.

## Second benchmark: mtgo `TestReconnectManagerConcurrentStartStop` (a13a49c), 100 repetitions per trial
A goroutine-ordering failure (Stop must finish before the next Start).

| experiment | unlimited | capped | one-sided McNemar p |
|---|---|---|---|
| positive control: ordering forced with a sleep, 10 pairs | 10/10 | 10/10 | - |
| primary (pre-registered): 0.1 CPU, 100 ms period, 200 pairs | 55/200 | 64/200 | 0.18 |
| secondary: 0.05 CPU, 100 ms, 50 pairs | 11/50 | 16/50 | 0.18 |
| secondary: 0.1 CPU, 10 ms, 50 pairs | 12/50 | 26/50 | 0.002 |
| confirmation (pre-registered after the secondary, fresh data): 0.1 CPU, 10 ms, 200 pairs | 48/200 | 73/200 | 0.004 |

- No effect detected at 100 ms. A modest effect at 10 ms, confirmed on new data.
- Why 10 ms would matter is a hypothesis (more freeze/resume points, so more chances to reorder), not tested.
- The failure is frequent without any limit here (the PR reported 60 clean full-module runs; those ran
  the test once each, under different parallelism).

## Contention stress (both arms on 4 CPUs; stressed arm adds busy processes)

| test | competitors | unlimited | with competitors | note |
|---|---|---|---|---|
| mtgo, 100 reps, 200 pairs (pre-registered, two-sided) | 8 | 60/200 | 67/200 | p = 0.48 |
| delinoio, 50 pairs (descriptive) | 8 | 0/50 | 0/50 | median wall 782 -> 841 ms |
| delinoio, 50 pairs (descriptive) | 32 | 0/50 | 1/50 | median wall 782 -> 942 ms |

For delinoio the contention tried here added less delay than the ~270 ms slack; a 0.1 CPU quota added
enough to cross it (70%). Pilot of 10 pairs (results/mtgo/contention-pilot) is not pooled.

## Third benchmark: crewship `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` (0eed02d, -race)
The original CI-provenance candidate; its maintainer reported 0/139 local failures.

| experiment | unstressed | stressed |
|---|---|---|
| screen: quota 100 ms (0.05, 0.1, 0.25, 0.5 CPU), 20 pairs each | 0/80 | 2/80 (one at 0.05, one at 0.5) |
| screen: quota 10 ms (0.1, 0.25, 0.5 CPU), 20 pairs each | 0/60 | 0/60 |
| screen: 8 and 32 competitors on 4 CPUs, 100 pairs each | 0/200 | 2/200 |
| confirmation (pre-registered): 0.5 CPU, 100 ms, 500 pairs | 0/500 | 1/500 (p = 0.5) |

- Reproduced: 5 matches, each at CI's line 507 with no "slot busy; will retry" log line, the mechanism the
  maintainer described. Examples: `results/crewship/*/logs/`.
- NOT established: that either stressor raises the rate. The totals mix settings, so no p-value is given.
- Signature was produced by `shakedown signature` from the saved CI excerpt.

## Sample of flaky tests chosen by rule
Rule and amendments are in [study-plans.md](study-plans.md), written before any case was built or run. Identical settings for all.
3,000 runs; all 15 experiments complete, cgroup and cpu.max checks pass, no invalid runs.

| case (parent of the upstream fix) | 0.1 CPU / 100 ms | 0.1 CPU / 10 ms | contention (8 hogs, 4 CPUs) | by the rule |
|---|---|---|---|---|
| nats-server `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0 -> 4 (p = .063) | 0 -> **13** (p = .00012) | 1 -> **21** (p = 5.5e-6) | **responds** |
| nats.go `TestKeyValueWithSources` | 0 -> 2 (p = .25) | 0 -> 5 (p = .031) | 1 -> 1 | seen, not shown |
| raft `TestRaft_LeadershipTransferLeaderRejectsClientRequests` | 0 -> 0 | 0 -> 0 (1 timeout) | 0 -> 0 | never seen |
| quic-go `TestRandomNumbers` | 0 -> 0 | 0 -> 0 | 0 -> 0 | never seen |
| grpc-go `Test/AggregatedConnectivityStateAndAutoConnect` | 0 -> 0 | 0 -> 0 | 0 -> 0 | never seen |

Matches out of 100, unstressed -> stressed; one-sided exact McNemar. Threshold p < .0167.

- **1 of 5 meets the pre-registered threshold; 2 of 5 reproduced the upstream flake under stress; 3 of 5 never failed.**
- Both reproductions are the failure the upstream commit fixes: nats.go fails right after a
  `time.Sleep(200ms)` that the fix replaced with a retry; nats-server fails reading a retained message that
  the fix now waits for. (Checked afterwards by running the fixed versions, below.)
- quic-go's case is a statistical check on random numbers, so load was not expected to matter.
- Five cases from a short repository list: too few to estimate a general hit rate. They run on one machine, and
  100 pairs can miss rare failures.

## Controls for the two reproductions (planned in study-plans.md before running)
Original and upstream-fixed versions, new seed (61), 100 pairs per cell. Both fixes change only test code.
Failures, unstressed → stressed:

| condition | nats-server original | nats-server fixed | nats.go original | nats.go fixed |
|---|---|---|---|---|
| quota, 100 ms | 1 → 3 | 0 → 0 | 2 → 2 | 0 → 0 |
| quota, 10 ms | 2 → 11 (p = .011) | 0 → 0 | 3 → 2 | 0 → 0 |
| contention | 3 → 18 (p = .00036) | 0 → 0 | 0 → 0 | 0 → 0 |

- The fixed versions never failed (1,200 runs). All 47 failures of the originals are at lines the fixes change.
- **nats-server: the sample result repeated and is controlled** at 10 ms and under contention.
- **nats.go: the increase did not repeat.** It failed without stress about as often as with it. The failure is
  the real upstream flake, but these data do not show that CPU pressure affects it.
- Original and fixed ran back to back rather than interleaved.

## nats-server fix, compared inside one experiment (planned in study-plans.md before running)
Same binaries as the controls; before and after interleaved in random order, 100 pairs, seed 71.

| condition | before | after | one-sided p |
|---|---|---|---|
| 0.1 CPU, 10 ms period | 14/100 | 0/100 (up to 3.6% still possible) | 6.1e-05 |
| 8 competitors on 4 CPUs | 19/100 | 0/100 (up to 3.6% still possible) | 1.9e-06 |

All 33 failures are at the line the fix addresses. This removes the controls' weakness (old and new run one
after the other).

## Native Linux replication (planned in study-plans.md before running)
Everything above ran on WSL2. Three of those experiments were repeated on a native install: Ubuntu 26.04.1,
kernel 7.0.0-30-generic, Intel Core Ultra 7 155H (hybrid cores, 22 logical CPUs), test binaries built with
go1.27.5 from the same revisions, new seeds (81, 82, 83). Raw data: `results/native-ubuntu/`.

| experiment | WSL2 | native Ubuntu | prediction | outcome |
|---|---|---|---|---|
| delinoio original, 0.1 CPU / 100 ms, 200 pairs | 0 → 139 | 0 → 34 (p = 5.8e-11) | more under stress, p < .05 | replicated |
| delinoio fixed, same | 0 → 0 | 0 → 0 | no failure in either arm | met |
| nats-server before → after, 0.1 CPU / 10 ms, 100 pairs | 14 → 0 | 18 → 0 (p = 3.8e-6) | fewer after, p < .025, none after | replicated |
| nats-server before → after, 8 competitors on 4 CPUs, 100 pairs | 19 → 0 | 17 → 0 (p = 7.6e-6) | same | replicated |

- 1,200 trials, all recorded and complete; no other, timeout or invalid outcome. Quotas applied as configured
  (`cpu.max` checked on every run, every quota-limited run throttled); contention runs were on CPUs 0-3.
- Every failure has the published message at the published line (transfer_test.go:363, mqtt_test.go:10321).
- delinoio fails a quarter as often here under the same quota. The quota adds less delay to the test here
  (fixed test: 235 ms vs 298 ms), which would explain it if the slack reading above is right; this was not tested.
- The study's results are no longer from a virtual machine only. They are still from two machines and,
  for this replication, two tests.
- `results/native-ubuntu/pilot-budget-0.05` is a check of the tool (the README example), not a finding.
