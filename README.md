<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="alert-board" height="48">
  </picture>
</h1>

**One board for your alerts that a person and an AI model can read**

[![License](https://img.shields.io/badge/license-Elastic--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/alert-board/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/alert-board/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/alert-board?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/alert-board)

**[📚 Documentation](docs/index.md)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

alert-board collects the alerts of Alertmanager and Uptime Kuma on one board. You host it yourself.

- Sources push to it, so it needs no access into your network.
- A Heartbeat opens an alert when a service stops calling.
- Telegram gets a message when an alert opens and when it is resolved.
- A person acknowledges an alert, or silences it until a time.
- With a GitHub App set up, a person creates a GitHub issue from an alert.
- A model reads alerts and Heartbeats with an API token, through the API or MCP.
- With a model provider set, only the alerts that need a person send at once. The others arrive in a daily summary.

Alertmanager stays the better tool for routing, inhibition and silences by label, and a paging service for on-call plans and escalation. [CONCEPT.md](CONCEPT.md) lists what alert-board leaves out.

## 🚀 Quick start

Compose builds the images from a checkout. You need [mise](https://mise.jdx.dev) and Podman or Docker.

```sh
mise install
mise exec -- task up     # with Docker: add COMPOSE="docker compose"
```

Open `http://localhost:3000` and sign in. The local stub asks for no password.

For Kubernetes, [install the published chart with Helm](docs/01.getting-started/2.install-with-helm.md).

## 📚 Documentation

The [documentation](docs/index.md) covers [Compose](docs/01.getting-started/1.run-alert-board.md), [Helm](docs/01.getting-started/2.install-with-helm.md), the sources, Telegram, the API and all [settings](docs/04.reference/1.settings.md).

## 🛠️ Development

Run `task setup` once, then `task check` before every push. [CONTRIBUTING.md](CONTRIBUTING.md) has the rest.

## 📄 License

[Elastic License 2.0](LICENSE). The legal texts of the landing page are not part of it: [NOTICE](NOTICE).
