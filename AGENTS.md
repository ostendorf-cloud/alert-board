# alert-board

The skills apply and are not repeated here.

Ask the user by the skill `ask-user`: through the question tool, not as text at the end of a message. A run without a person returns the question and does not guess.

alert-board collects the alerts of Alertmanager, Uptime Kuma and Heartbeats on one board that a person and a model read. `CONCEPT.md` says what it does and what it leaves out.

## Commands

- `task setup`: install the pinned tools and switch on the git hooks.
- `task check`: every check, in parallel. `task --list` names them.
- `task generate`: write the server code, the queries, the chart README and the TypeScript client. Never edit a generated file.
- `task fmt` formats Python, `task fmt:go` Go, `task fmt:web` the web workspace.

## Components

A feature changes every component it touches.

- OpenAPI and generated code: `api/openapi.yaml` comes first. `internal/api/gen` and `packages/api-client` come from it.
- Server: `cmd/` only wires, the code is in `internal/`.
- Migrations: `internal/db/migrations/`, queries in `internal/db/queries/`.
- Web app: `apps/web`, texts in both `i18n/locales` files.
- Chart: `charts/alert-board/`. Every setting of the server is a value.
- Docs: `docs/` in English and `docs/de/` in German.
- Landing page: `apps/landing`.
- Tests: Go tests beside the code, web tests in `apps/*/tests`, script tests in `tests/`.

## Constraints

- The repository comes from the variant `go-service` of the template `scaffold`. `.scaffold.json` records a hash of every file that the template keeps up to date. `python scripts/sync_template.py` shows what a newer tag changes.
- Every script is Python, standard library only, with a test in `tests/`.
- A new check is a task, a CI job and an entry in `.github/affected-checks.json`.
- The ping address holds a secret. No log line, metric or error text may hold it, so log the route pattern, never the path. Error texts of Telegram requests hold the bot token.
- Go tests start a private PostgreSQL from the `PATH` and need no container. `go test -race` needs `gcc`.
- `chart-install`, `image-build` and `image-run` need a container engine.
- The publish steps of `scripts/release.py` run only in the workflow `release`. A new image needs an entry in `IMAGES` and in both matrices of that workflow.
