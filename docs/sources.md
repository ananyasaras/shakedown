# Sources for the evidence used

Copies of third-party files and API responses are not included. These are the originals. CI logs and
pages can expire or change; "retrieved" means as read on 2026-12-09 or 2026-12-10.

## crewship
- Issue: https://github.com/crewship-ai/crewship/issues/1597 (failure text is pasted in its comments, e.g.
  #issuecomment-5251597792 and #issuecomment-5356485209)
- CI jobs ("Go Race", failure): https://github.com/crewship-ai/crewship/actions/runs/31408960335/job/93522175912
  (commit `ac924e42a0186d54333fca9c9dcf567a49e8ff6e`),
  https://github.com/crewship-ai/crewship/actions/runs/32356576535/job/96386996750
  (`1de09e3a4fd300c564ced14e0cba6609c1cc74e5`),
  https://github.com/crewship-ai/crewship/actions/runs/32368629343/job/96423826249
  (`157e6229acdb91c76c29c1d124d2428610864ad3`)
- Buggy revision `0eed02d1994aa3ef1dc23c04edd022738cec80fb`; fix `32f1abb404731b3e55a750d102dfcbe5099a8a01`
- Files read at the buggy revision, under `internal/pipeline/`: `resume.go`, `executor.go`,
  `resume_test.go`, `resume_hardening_test.go`

## delinoio/mono
- Pull request with the failure text and root cause: https://github.com/delinoio/mono/pull/3416
- CI jobs: https://github.com/delinoio/mono/actions/runs/46105028405/job/140855808417 (Windows,
  `eb2629c3f6adb5e45b74dd7b713ea13b50046884`),
  https://github.com/delinoio/mono/actions/runs/46097248649/job/140831410323 (macOS,
  `f6db4107fd183fdfec57ed1a2da5e454ce12acd2`)
- Buggy revision `64431b7163b5768671ade32acd8d65dd47adf555`; fix `94cb667ddcf10fbd4e1afbf828ee63537f5e76c0`

## mtgo
- https://github.com/mtgo-labs/mtgo/issues/98 and https://github.com/mtgo-labs/mtgo/pull/113
- Buggy revision `a13a49ca0fdd3d5d4b2ad0102784f7597fa86ba5`; fix `c91f506`

## todo-bot (considered, not run)
- https://github.com/sadeq-n-yazdi/todo-bot/issues/159 and /issues/164
- Buggy revision `502be43646d03154e5b40c3f473665d6b8af49de`; fix `cd4e8d1`

## discobox (considered, not run)
- https://github.com/discobox-ai/discobox/issues/2057
- https://github.com/discobox-ai/discobox/actions/runs/47102000801/job/144237995787
  (`344028e86a14004671c193d04f60e7f580050498`)

## Upstream fixes used as controls
- nats.go: https://github.com/nats-io/nats.go/commit/31953ef9f98a5a45e0cb0829ab3acb8a0baebede
- nats-server: https://github.com/nats-io/nats-server/commit/55261e8793c6de7f80e4adf497dd3bdd34d6998f
