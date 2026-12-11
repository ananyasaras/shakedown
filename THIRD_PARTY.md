# Third-party projects

The MIT licence in `LICENSE` covers Shakedown's own code and documentation. No source file from the
projects below is distributed here. `scripts/setup-candidates.sh` downloads them from their own repositories,
under their own licences.

| project | licence | used for | pinned revision |
|---|---|---|---|
| [delinoio/mono](https://github.com/delinoio/mono) (`go/sandrun`) | Apache-2.0 | benchmark; its fix as control | `64431b7163b5768671ade32acd8d65dd47adf555`, `94cb667ddcf10fbd4e1afbf828ee63537f5e76c0` |
| [mtgo-labs/mtgo](https://github.com/mtgo-labs/mtgo) | Apache-2.0 | benchmark | `a13a49ca0fdd3d5d4b2ad0102784f7597fa86ba5` |
| [crewship-ai/crewship](https://github.com/crewship-ai/crewship) | Apache-2.0 | benchmark | `0eed02d1994aa3ef1dc23c04edd022738cec80fb` |
| [hashicorp/raft](https://github.com/hashicorp/raft) | MPL-2.0 | sample | `62cc4fcec12301fa984efe0cafdc4328e70906b5` |
| [quic-go/quic-go](https://github.com/quic-go/quic-go) | MIT | sample | `75a14060a642933891adbf1100b056a3392da7e7` |
| [nats-io/nats.go](https://github.com/nats-io/nats.go) | Apache-2.0 | sample | `a460b81aa6ccb73294a99b4655a0ec32bdb23878`; fix `31953ef9f98a5a45e0cb0829ab3acb8a0baebede` as control |
| [grpc/grpc-go](https://github.com/grpc/grpc-go) | Apache-2.0 | sample | `d619b5d0208981a4c74c418fe03f486ad6595862` |
| [nats-io/nats-server](https://github.com/nats-io/nats-server) | Apache-2.0 | sample | `7b9df4a6d176ff2f3d8518aa7de18070e8e2d375`; fix `55261e8793c6de7f80e4adf497dd3bdd34d6998f` as control |

## What does appear here
- `results/` holds the **output** of running those projects' tests: their log lines and assertion messages.
- A few one-line failure messages are quoted in tests and signatures, to identify the failure
  being studied. Sources are linked in `docs/sources.md`.
- `scripts/setup-candidates.sh` adds one line to a local copy of an mtgo test, as a positive control.
