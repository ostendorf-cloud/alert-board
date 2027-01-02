# Contributing

## Set up

```sh
task setup
```

`task setup` installs the tools that `mise.toml` pins and sets `core.hooksPath` to `hooks/git`. The commit hook needs `python3` on the path. Turn on commit signing with `git config commit.gpgsign true`: the check `commit-signatures` fails for a commit that GitHub does not report as verified.

## Checks

```sh
task check
```

`task --list` names every check. CI runs one job per check, named like the check, and each job runs the task of that name. `dependency-review` is the exception: it has no task, runs only on pull requests and fails one that adds a dependency with a known vulnerability of severity moderate or higher. A job is skipped when no changed file can affect it: the map is in `.github/affected-checks.json`. The release pull request, from the branch `release-me/main` of this repository, runs every check, and so does every run in which the job `affected` fails.

## Commits and pull requests

The rules are the skills `commit` and `pull-request`: Conventional Commit, signed, signed off, squash merge. The checks `commit-subjects`, `commit-signoff` and `commit-signatures` enforce the first three.

## Releases

`release-me` cuts the releases.

1. It keeps a release pull request open with the version and the changelog. Merging it is the approval.
2. The next run of the workflow `release` tags the commit and creates the release as a draft.
3. The workflow builds the images of the API, the web app, the docs and the landing page on a runner of each platform, `linux/amd64` and `linux/arm64`, without QEMU. A job per image joins the platforms into one index, tags it with the version and signs it.
4. Then it packages the chart, pushes it to `ghcr.io/ostendorf-cloud/charts/alert-board` and signs it.
5. Only then does it make the release public.

If a run fails, start the workflow by hand on `main` with the existing tag as input. It completes what is missing. A version that is in the registry is never built or pushed again, and is signed only when it has no signature.

The steps are the `release:*` tasks. Those that push, sign or change the release run only in the workflow. This command builds one image for both platforms on your machine with Docker buildx and QEMU, and pushes nothing:

```sh
RELEASE_TAG=v0.0.0 REPO_OWNER=ostendorf-cloud task release:image NAME=api
```

The workflow needs the variable `GH_APP_RELEASE_CLIENT_ID` and the secret `GH_APP_RELEASE_PRIVATE_KEY`. Without the variable the job `release` is skipped. After the first release, make the packages `alert-board-api`, `alert-board-web`, `alert-board-docs`, `alert-board-landing` and `charts/alert-board` public in the settings of GitHub.

## Take template changes

```sh
python scripts/sync_template.py            # show what a newer tag changes
python scripts/sync_template.py --apply    # write it
```

The script replaces a managed file only while it still has the hash that `.scaffold.json` records. A file that you changed is reported and kept. Make each edit that the script prints as `edit by hand` yourself, and run it a second time when it replaced itself.

The script does not list template changes to files that the repository owns. The `CONTRIBUTING.md` of the template `scaffold` says how to take them over by hand.

## Frontend

The sites are a pnpm workspace with exact versions, installed by `task install:web` from `pnpm-lock.yaml`.

| Path | What it holds |
|---|---|
| `apps/web` | The web app. Nuxt 4 without server rendering, on the shared UI library. It loads `/config.json` at start and calls the API through `packages/api-client`. |
| `apps/landing` | The landing page, rendered to HTML at build time. Its addresses are build-time settings in `apps/landing/shared/settings.ts`, written as placeholders by `build/landing/build.env`. |
| `apps/docs` | The documentation site on the duxt layer. It reads `docs/` and `api/openapi.yaml`. |
| `packages/theme` | The color tokens of the web app, the landing page and the documentation, for light and dark. |
| `packages/api-client` | The client that `task generate:web-client` writes to `src/schema.d.ts`. The check `web-generate` fails when the file is stale. |
| `docs/` | The pages in English, and in `docs/de/` in German with the same names. |
| `build/web`, `build/landing`, `build/docs` | The `Containerfile`, the `build.env` with the placeholders and the `static-server.yaml` of each image. |

- A change to a text of the web app or the landing page changes both files in `i18n/locales`. The checks `web-i18n` and `landing-i18n` fail on a missing key, an unused key and fixed text in a template.
- A change to what a user sees or sets changes `docs/` and `docs/de/`. The checks `docs-i18n` and `docs-links` fail on a missing page or a broken link.
- Colors are tokens in `packages/theme/tokens.css`, which the web app, the landing page and the documentation import. Components name a role and never a color.
- `task fmt:web` formats the workspace. The check `web-format` fails on a file that it would change.
- The browser calls `/v1/` on the web app’s origin. In development Nuxt forwards these requests to `http://127.0.0.1:8080` and preserves the Host header. `STATIC_SERVER_VAR_API_URL` names the public API address for sources, token clients and MCP. The web app reads the public address from `/config.json` (`apps/web/public/config.json` in development).
- Playwright tests live in `apps/web/e2e/`, `apps/landing/e2e/` and `apps/docs/tests/e2e/`. Run them with `task check:web-e2e`, `task check:landing-e2e` and `task check:docs-e2e`.
