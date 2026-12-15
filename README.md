# Shakedown

[![CI](https://github.com/ananyasaras/shakedown/actions/workflows/ci.yml/badge.svg)](https://github.com/ananyasaras/shakedown/actions/workflows/ci.yml)

Shakedown tests whether CPU pressure makes a particular flaky Go test failure happen more often.

![Recorded run of the example: 0 of 5 failures without stress, 5 of 5 with it](docs/demo.svg)

The recording runs the deliberately fragile test in `examples/budget`; the rest of the report is not shown. On a
real project, an upstream fix for a nats-server test was checked with both builds interleaved: the old test
failed 14 of 100 runs under a CPU quota and the fixed one 0 of 100 ([details](docs/results.md)).

A test that fails now and then in CI is hard to investigate by rerunning it: failures are rare, unrelated
failures get mixed in, and a few extra red runs may be chance. Shakedown runs the test in pairs, with and
without CPU pressure, counts only the failure you describe, and reports how likely the difference is to be
chance.

## How it works

1. You describe the failure with a regular expression, its *signature*. `shakedown signature` suggests one
   from a CI log.
2. The test binary is built once. Each pair is one baseline run and one stressed run, in random order, one at
   a time.
3. Every run starts inside a new cgroup v2 group, with the same `GOMAXPROCS` in both runs.
4. The pairs are compared with an exact McNemar test.

| pressure | flags | effect |
|---|---|---|
| CPU quota (default) | `-cpus`, `-period` | the kernel pauses the test once it has used its share of each period |
| Contention | `-pin`, `-hogs` | busy processes compete with the test for a few CPUs |

Which of the two provokes a failure differs from test to test. [docs/design.md](docs/design.md) explains the
design decisions.

## Why not just use stress?

Go's [stress](https://pkg.go.dev/golang.org/x/tools/cmd/stress) runs a test binary repeatedly in parallel and
collects the failures, and its `-failure` flag keeps only those matching a regular expression. If that
reproduces your failure, it is the simpler tool. [Shaker](https://github.com/STAR-RG/shaker) looks for flaky
tests in Maven and pytest projects by running them under added machine load.

Shakedown answers a narrower question: does a particular pressure change how often this failure happens? It
pairs runs with and without the pressure, one at a time, tests the difference, and can compare a test before
and after a fix.

Research supports looking at resources. In [The Effects of Computational Resources on Flaky
Tests](https://arxiv.org/abs/2310.12132) (Silva et al.), 46.5% of the flaky tests studied were affected by the
CPU and memory available. That study covered Java, JavaScript and Python projects, not Go.

## Requirements

- Linux with cgroup v2 and a systemd user session (`systemd-run --user` must work). Root is not needed.
- Go 1.24 or later on `PATH`.

Tested on WSL2 and on native Ubuntu 26.04. CI runs Go 1.24 and the current release on Ubuntu 24.04. The study
used Go 1.27.

## Install

    go install github.com/ananyasaras/shakedown/cmd/shakedown@latest

Or build from a clone:

    go build -o bin/shakedown ./cmd/shakedown

## Usage

`examples/budget` is a deliberately fragile test. From the root of a clone:

    bin/shakedown -dir examples/budget -test TestFinishesWithinBudget \
        -signature 'work took .*, budget 250ms' -cpus 0.05 -pairs 5 -out results/try

On the study machine this failed 0 of 5 times without stress and 5 of 5 with it (p = 0.0312).

For your own test:

    # Suggest a signature from a CI log. Check it before relying on it.
    shakedown signature < ci-failure.txt

    # Run paired trials under a CPU quota.
    shakedown -dir ./pkg -test TestName -signature 'regexp' -pairs 200 -out results/run

    # Try several quotas, then confirm the promising one with a new seed.
    shakedown -dir ./pkg -test TestName -signature 'regexp' \
        -cpus 0.05,0.1,0.25 -period 10ms,100ms -pairs 20 -out results/sweep

    # Use contention instead of a quota.
    shakedown -dir ./pkg -test TestName -signature 'regexp' -pin 4 -hogs 8 -pairs 200 -out results/contention

    # Print a finished report again.
    shakedown report results/run

    # Print the version, for bug reports.
    shakedown -version

### Environment variables

Tests run with only `PATH`, `HOME` and `GOMAXPROCS`. Pass anything else with `-env`:

    shakedown -dir ./pkg -test TestName -signature 'regexp' -env DATABASE_URL -env LOG_LEVEL=debug -out results/run

Only the names are saved in `config.json`. Prefer the `NAME` form for secrets, which keeps the value off the
command line. Whatever the test prints is still written to the logs.

### Race detector and build tags

Shakedown builds with `go test -c`, which reads `GOFLAGS`:

    GOFLAGS='-race -tags=integration' shakedown -dir ./pkg -test TestName -signature 'regexp' -out results/run

Or build the binary yourself and pass it with `-bin`. Add `-pkg` if every file in the package is behind a tag:

    go test -c -race -tags=integration -o pkg.test ./pkg
    shakedown -bin pkg.test -dir ./pkg -pkg example.com/module/pkg -test TestName -signature 'regexp' -out results/run

`-race` needs a C compiler. To match a data race, pass the report to `shakedown signature`.

### Checking a fix

Give a second build to run both under the same conditions, in random order:

    shakedown -dir ./old/pkg -after-dir ./fixed/pkg -test TestName -signature 'regexp' \
        -cpus 0.1 -period 10ms -pairs 200 -out results/fix-check

The verdict is `fewer-after`, `more-after`, `no-difference-shown`, `never-seen` or `unusable`. Use conditions
under which the old build is known to fail. No failures after the change does not prove the flake is gone;
the report gives the highest failure rate the data still allow.

### Flags

`-test`, `-signature` and `-out` are required.

| flag | default | meaning |
|---|---|---|
| `-test` | | test name, or `Parent/sub` for a subtest (including suite methods) |
| `-signature` | | regular expression identifying the failure |
| `-out` | | new directory for results; existing ones are never overwritten |
| `-dir` | `.` | package directory where the binary is built and run |
| `-bin` | | use a binary made by `go test -c` |
| `-pkg` | from `go list` | package import path |
| `-env` | | `NAME=VALUE`, or `NAME` to copy it from your shell; repeatable |
| `-after-dir`, `-after-bin` | off | second build to compare with the first |
| `-cpus` | `0.1` | CPU limit of the stressed run; a comma list sweeps; `none` disables it |
| `-period` | `100ms` | quota period, at most 1s, with a quota of at least 1ms; a comma list sweeps |
| `-pin` | off | restrict both runs to this many CPUs |
| `-hogs` | off | busy processes in the stressed run; needs `-pin`; no quota unless `-cpus` is given |
| `-pairs` | `10` | number of pairs; choose it before looking at results |
| `-count` | `1` | test repetitions per run; raise it for very short tests |
| `-gomaxprocs` | `4` | the same in both runs |
| `-timeout` | `1m` | a longer run is killed and classed `timeout` |
| `-test-timeout` | off | Go's `-test.timeout`; set it below `-timeout` to match hangs |
| `-seed` | `1` | decides the order within each pair |

## Results

Each report starts with a conclusion in words. `summary.json` records it as a `verdict`:

| verdict | meaning |
|---|---|
| `more-under-stress` | more frequent under stress (one-sided p < 0.05) |
| `less-under-stress` | less frequent under stress (two-sided p < 0.05) |
| `no-difference-shown` | seen, but no difference shown |
| `never-seen` | the signature did not occur |
| `unusable` | no pair could be compared |

Each run is `pass`, `match`, `other` (a different failure), `timeout` or `invalid`. Read the logs of `other`
runs; they are often a second problem. The exit status says whether the experiment ran, not what it found.

| output | content |
|---|---|
| `report.md` | conclusion, warnings, counts, failure messages, reproduction command |
| `summary.json` | counts, p-values, verdict |
| `results.jsonl` | one line per run: outcome, timing, cgroup limits and statistics |
| `config.json`, `status.json` | settings, binary hash, completion state |
| `logs/` | raw output of every run |

## Study

Tests from open-source projects, counting runs that failed with the target message:

| test and condition | baseline | stressed |
|---|---|---|
| delinoio/mono, 0.1 CPU quota (WSL2) | 0/200 | 139/200 |
| delinoio/mono, same, native Ubuntu | 0/200 | 34/200 |
| mtgo, 0.1 CPU quota, 10 ms period | 48/200 | 73/200 |
| crewship, 0.5 CPU quota | 0/500 | 1/500 (no increase shown) |

In a sample of five further tests chosen by a rule fixed in advance, one met the threshold and three never
failed. The upstream fix for the nats-server test was checked with both builds interleaved: 14/100 failures
before and 0/100 after under a quota, 19/100 and 0/100 under contention.

Full tables and caveats are in [docs/results.md](docs/results.md), advance predictions in
[docs/study-plans.md](docs/study-plans.md), raw data in [results/](results/) and the original failure
reports in [docs/sources.md](docs/sources.md).

### Reproducing

This downloads, builds and runs third-party code. It needs `git`, network access and, for the crewship race
build, a C compiler.

    ./scripts/setup-candidates.sh       # or name some of: delinoio mtgo crewship sample
    ./scripts/run-delinoio.sh 0.1 10 1 results/my-pilot

The other `scripts/run-*.sh` files write to the published result directories, which are never overwritten.
Move `results/` aside before running them. Failure rates depend on the machine.

To verify a published experiment, run these in its directory:

    sha256sum -c SHA256SUMS
    mkdir /tmp/logs-check && tar xzf logs.tar.gz -C /tmp/logs-check
    (cd /tmp/logs-check && sha256sum -c "$OLDPWD/logs.sha256")

## Testing

    go vet ./... && go test ./...
    go test -race ./...        # needs a C compiler

Tests that need cgroups are skipped without a systemd user session. CI sets one up and fails on any skip.

## Limitations

- It does not work on every flaky test, and the sample is too small to say how often it helps.
- An effect shows that this pressure raises the failure rate on this machine, not that CPU pressure caused
  your CI failure.
- Only CPU pressure is applied, not memory, disk or network pressure.
- Linux with systemd only.
- Signatures must be checked by hand. A data race signature names only the first source file in the report.
- An interrupted experiment cannot be resumed.

## Licence

MIT, see [LICENSE](LICENSE). The studied projects are not distributed here; their licences and pinned
revisions are listed in [THIRD_PARTY.md](THIRD_PARTY.md).
