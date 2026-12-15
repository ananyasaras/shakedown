# Changelog

## v0.1.0 - 2026-12-15

First release.

- Paired runs of one Go test with and without CPU pressure, each in its own cgroup v2 group.
- Pressure from a CPU quota (with sweeps) or from competing processes on pinned CPUs.
- Failures matched by a regular expression, which `shakedown signature` can suggest from a log.
- Exact McNemar test, Clopper-Pearson intervals, Markdown and JSON reports.
- Comparison of two builds, to check a fix.
- `-env` passes variables to the test; only their names are saved.
- `-version`, and an explanation when there is no systemd user session.
- Go 1.24 or later.
