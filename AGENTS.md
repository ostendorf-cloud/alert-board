# alert-board

The skills apply and are not repeated here.

Ask the user by the skill `ask-user`. A run without a person returns the question and does not guess.

`CONCEPT.md` says what alert-board does and what it leaves out.

## Commands

- `task setup`: install the tools and the git hooks.
- `task check`: every check, in parallel. `task --list` names them.
- `task generate`: write the server code, queries, chart README and clients. Never edit a generated file.
- `task fmt` formats Python, `task fmt:go` Go, `task fmt:web` the web workspace.

## Components

A feature changes every component it touches.

- OpenAPI and generated code: `api/openapi.yaml` comes first. `internal/api/gen` and `packages/api-client` come from it.
- Server: `cmd/` only wires, the code is in `internal/`.
- OpenTofu provider: `terraform-provider-alertboard/`, a module of its own.
- Migrations: `internal/db/migrations/`, queries in `internal/db/queries/`.
- Web app: `apps/web`, texts in both `i18n/locales` files.
- Chart: `charts/alert-board/`. Every setting of the server is a value.
- Docs: `docs/` in English and `docs/de/` in German.
- Landing page, privacy text: `apps/landing`.
- Colors: `packages/theme`.
- Tests: Go tests beside the code, web tests in `apps/*/tests`, Playwright in `apps/{web,landing}/e2e` and `apps/docs/tests/e2e`, script tests in `tests/`.

## Constraints

- Template: `scaffold`, variant `go-service`. `.scaffold.json` records its managed files, `python scripts/sync_template.py` shows what a newer tag changes.
- Scripts: Python, standard library only, tested in `tests/`.
- A new check is a task, a CI job and an entry in `.github/affected-checks.json`.
- The ping address holds a secret. No log line, metric or error text may hold it, so log the route pattern, never the path. Error texts of Telegram requests hold the bot token.
- Go tests start private PostgreSQL from `PATH`. `go test -race` needs `gcc`.
- `chart-install`, `image-build` and `image-run` need a container engine.
- The publish steps of `scripts/release.py` run only in the workflow `release`. A new image needs an entry in `IMAGES` and in both matrices of that workflow.

## German terms

- delivery: die Lieferung
- severity: der Schweregrad, never "Schwere"
- judgment: die Einschätzung
- needs a person: "Eingreifen nötig"
- silence, acknowledge: stummschalten, quittieren
- stale: nicht mehr gemeldet, never "veraltet"
- daily summary: die tägliche Übersicht
- grace: die Toleranz
- message: die Nachricht. "Benachrichtigungen" only names the tab and the switch
- default: der Standard, never "Vorgabe"
- MCP tool: das Tool
