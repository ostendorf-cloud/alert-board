# alert-board

The skills apply and are not repeated here.

Ask the user by the skill `ask-user`: through the question tool, not as text at the end of a message. A run without a person returns the question and does not guess.

Fill in one sentence about the repository. `CONCEPT.md` says what it does and what it leaves out.

## Commands

- `task setup`: install the pinned tools and switch on the git hooks.
- `task check`: every check, in parallel. `task --list` names them, one `check:<name>` each.
- `task fmt`: format the Python code.
- `task gitignore:sync`: render the managed region of the `.gitignore` again.

## Rules

- The repository was made from the variant `go-service` of the template `scaffold`. `.scaffold.json` records the tag and a hash of every file that the template keeps up to date.
- `python scripts/sync_template.py` shows what a newer tag of the template changes. `--apply` writes it. A managed file that you changed is reported and kept.
- Every script is Python, standard library only, with a test in `tests/`.
- CI runs one job per check on `ubuntu-latest`. A new check is a task, a job and an entry in `.github/affected-checks.json`.
- No `CHANGELOG.md`: release-me writes it.

## Go service

- `api/openapi.yaml` is the source of the API. `task generate` writes `internal/api/gen/api.gen.go`, the README of the chart and the TypeScript client. Never edit a generated file.
- `cmd/<name>/main.go` only wires. The code lives in `internal/`: `config` (environment, prefix `API_`), `httpserver` (router, middleware, probes, shutdown), `telemetry` (metrics, trace IDs), `hello` (the example operation, replace it) and `api/gen`.
- `task fmt:go` formats the Go code with gofumpt and goimports. `task fmt` formats the Python code only.
- `task dev` runs the API on the host with reload. `task up` builds the image and runs it through Compose. Ports are `8080` for the API and `9090` for `/metrics`, both on `127.0.0.1`.
- `build/api/Containerfile` builds the image on `scratch`. `charts/<name>/` is the Helm chart. `release-me` rewrites `version` and `appVersion` in its `Chart.yaml`.
- The checks `chart-install`, `image-build` and `image-run` need a container engine. `task check:chart-install` also needs a machine that may run a privileged container.
- The race detector needs a C compiler: `go test -race` fails without `gcc`.
- Publishing the image and the chart is not wired yet: no release job pushes to `ghcr.io`.
