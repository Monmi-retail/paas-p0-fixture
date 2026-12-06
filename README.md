# P0 fixture application (exit test and first-app smoke)

A tiny Go web app (standard library only, no secrets, nothing that names an infrastructure vendor). The lead copies THIS
directory (`go.mod`, `main.go`, `main_test.go`, `Dockerfile`, `README.md`) into the dedicated public repository
`monmi-paas-p0-fixture` the moment it is approved; no other repository is involved.

## Behaviour (the contract the platform relies on)

- Listens on **`$PORT`** (the platform sets it to the service port; a missing or invalid value falls back to 8080).
- `GET /healthz`: 200 `ok`. `HEALTH_MODE=fail` answers 500, `HEALTH_MODE=slow` waits 10 s (set in a commit's Dockerfile).
- `GET /version`: `APP_VERSION` (each commit sets its own: `v1`, `v2`, `bad`), then `STORE_MARKER` when set.
- `GET /`: `monmi p0 fixture <version>` (so the smoke can fetch the bare address); `GET /load`: `ok`; any other path: 404.
- **One JSON log line per request**, after it is served: `{"event":"request","method":"GET","path":"/version","status":200,"ms":0,"marker":""}`.
  The path is cut at 200 characters; `STORE_MARKER` (a non-secret per-store test string, used by T9) is on every line; query strings, headers, cookies and bodies are never logged.
- On start: `{"event":"fixture_started","version":"v1","addr":":8080"}`. On SIGTERM it finishes in-flight requests (10 s at
  most) and exits, so a redeploy does not drop requests.

## Commits of the fixture repository

Branch `main`, in this order (the Dockerfile line `ENV APP_VERSION=...` is the only thing that differs):

| Commit | Dockerfile | Used by |
|---|---|---|
| `v1` | `ENV APP_VERSION=v1` (as shipped here) | the first-app smoke (`P0_EXPECT_BODY: v1`), every run |
| `v2` | `ENV APP_VERSION=v2` | T3, T4 |
| `bad` | `ENV APP_VERSION=bad` and `ENV HEALTH_MODE=fail` | T2 (never gets traffic) |
| `skip` | any change, commit message contains `[skip deploy]` | T7 |

For the first-app smoke only the `v1` commit is needed: push it, note its SHA, and give it to the person who runs
`p0-smoke-enable.sh <gateway digest> <v1 sha> [run-id]`.

## Checks before pushing (no network)

    cd tools/paas-p0-e2e/fixture && go vet ./... && go test ./...      # also run by ci/tests/p0-fixture.test.mjs

## Live runs

- First-app smoke: `docs/operations/paas-p0-smoke-job.md`.
- Exit test (T1/T2/T4/T7), with the preflight environment set:

      paas-p0-e2e drive --hook-base <public hook URL base> --v1 <sha> --v2 <sha> --bad <sha> --out <dir>
      paas-p0-e2e run --run-id <id> --observations <dir> --harness-sha <sha>

  `drive` writes `t1.json`, `t2.json`, `t4.json` and `t7.json`; T3 has its own `t3` command; T5, T6, T8 and T9 are observed
  by the lead (`docs/operations/paas-p0-first-run.md`). Webhook skip phrases checked: six (`[skip deploy]`, `[deploy skip]`,
  `[skip ci]`, `[ci skip]`, `[no deploy]`, `[skip build]`).
