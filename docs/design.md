# Design

The question is causal: **does this stress change how often this failure happens?** Each decision below
removes a way of getting a wrong answer.

## One run

```
shakedown (in a delegated systemd scope)
  ├─ harness/            the tool itself
  ├─ trial-3-baseline/   cpu.max = max 100000
  └─ trial-3-stressed/   cpu.max = 10000 100000   <- the test, and any competing processes
```

### A fresh cgroup for every run
`cpu.stat` counters start at zero, so throttling is attributable to one run; `cgroup.kill` removes every
child and grandchild afterwards. Cost: a few filesystem operations per run.

### The process is born inside the group
`SysProcAttr.CgroupFD` uses `clone3(CLONE_INTO_CGROUP)`. Starting first and moving afterwards would let the
test run unlimited for a moment, exactly during start-up, where several of these failures live. The tool
then reads `/proc/PID/cgroup` to check the kernel did what was asked.

### Why `systemd-run`
cgroup v2 lets an unprivileged user manage a subtree only if it is delegated. The tool re-executes itself
in a user scope with `Delegate=yes`. A group may not both hold processes and pass controllers to children
("no internal processes"), so it first moves itself into `harness/`.

## What is held constant

- **GOMAXPROCS.** Since Go 1.25 the runtime lowers it under a CPU quota (22 became 2 here). Unpinned, the
  arms would differ in parallelism as well as CPU time.
- **The binary.** Built once, before any limit exists, and its SHA-256 recorded.
- **The environment.** Only `PATH`, `HOME`, `GOMAXPROCS` and the variables named with `-env`, so no other shell
  variable can change a result.
- **CPU affinity** (contention): both arms get the same K CPUs; only the competitors differ.
- **Order.** Which arm goes first in a pair is random, from a recorded seed, so drift does not favour one.
- **One run at a time**, so the experiment does not stress itself.

## Comparing two builds
With a second binary, the arms are "before" and "after" and everything else is identical, so a pair differs
only in the code. This replaces running two experiments one after the other, where a change in machine load
between them looks like an effect of the fix. The same paired test applies with the direction of interest
reversed. It has its own result type, so that a script cannot mistake a comparison for a stress experiment.
A sweep is not allowed: picking the pressure after seeing which one flatters the fix would bias the answer.

## Deciding what a run showed

Only the target test's own output is searched, so another test printing the same words never counts. A
failure with a different message is `other`, not a match. A panic exits 2 without any verdict line, so it is
recognised by its crash line. Anything without a trustworthy verdict is `invalid` and leaves the rate.

This was tested against real `go test` output (`internal/classify/testdata/kinds`) after hand-written
examples missed two bugs: invisible framing bytes in `-test.v=test2json` output, and panics being discarded.

## Statistics

- **McNemar's exact test** on pairs. Pairs where both arms agree say nothing about direction; with no
  effect, each disagreeing pair is a fair coin. With no baseline failures, p = 0.5^k, so at least 5 stressed
  failures are needed to reach p < 0.05.
- **Clopper-Pearson** intervals for each rate: exact, and sensible at 0 of n, where the usual
  normal approximation gives an interval of zero width.
- **A fixed number of pairs.** Stopping when p looks good inflates false positives.
- **Screen, then confirm.** The best of many settings is biased upwards, so it needs fresh data.

Pairing is mostly protection against slow drift; the runs are otherwise independent, and Fisher's test would
also be defensible.

## Not trusting partial results
Each run is flushed to disk as it finishes. `status.json` starts as `running` and becomes `complete` only if
every planned run was recorded; reports refuse anything else. Existing output directories are never reused.

## Known weaknesses

- Linux and systemd only; tested on WSL2 and one native Ubuntu machine.
- A quota is a crude model of a slow runner. It says nothing about memory, disk or network pressure.
- Signatures are regular expressions the user must check. A race signature only names the first source file.
- Timeouts kill the run; they count as the target only through `-test-timeout`.
- The tool shells out to `go tool test2json`, so it needs a Go toolchain at run time.
- An aborted experiment cannot be resumed, on purpose: joining sessions weakens the comparison.
