<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="alert-board" height="48">
  </picture>
</h1>

**One sentence that says what alert-board does**

[![License](https://img.shields.io/badge/license-Elastic--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/alert-board/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/alert-board/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/alert-board?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/alert-board)

**[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

Say here what alert-board is and who uses it.

## 🛠️ Development

Run `task setup` once, then `task check` before every push. CONTRIBUTING.md has the rest.

## 🖥️ Web app, landing page and documentation

The frontends are a pnpm workspace. `apps/web` is the web app, `apps/landing` the landing page and `apps/docs` the documentation site, which builds the Markdown in `docs/` in English and German.

```sh
task dev:web      # the web app on http://localhost:3000
task dev:landing  # the landing page on http://localhost:3200
task dev:docs     # the documentation on http://localhost:3100
```

`task generate:web-client` writes the TypeScript client in `packages/api-client` from `api/openapi.yaml`. Each site has an image: `task image:web`, `task image:landing` and `task image:docs`.
