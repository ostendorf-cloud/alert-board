---
title: alert-board
description: One board for the alerts of Alertmanager and Uptime Kuma, with Heartbeats, Telegram messages and an API that a model can read.
icon: lucide:house
---

alert-board collects the alerts of several sources on one board. Alertmanager and Uptime Kuma push to it. A Heartbeat opens an alert when a service stops calling. A person reads the board in the web app, and a model reads the same alerts through the API with a token. A model can also [sort the alerts](/guides/sort-alerts-with-a-model), so that only those that need a person send at once.

- [Run alert-board](/getting-started/run-alert-board) on your machine with Compose.
- [Install alert-board with Helm](/getting-started/install-with-helm) in a Kubernetes cluster.
- [Connect Alertmanager](/guides/connect-alertmanager) and [connect Uptime Kuma](/guides/connect-uptime-kuma).
- [Read the board with a model](/guides/read-the-board-with-a-model). The [API reference](/api) lists every operation.
- [Create GitHub issues from alerts](/guides/create-github-issues), with a GitHub App that you register.
- [Connect a model over MCP](/guides/connect-a-model-over-mcp).

## Limits

- alert-board sends nothing while it is down. Let [Uptime Kuma watch it](/guides/watch-uptime-kuma) and give that monitor a notification that does not go through alert-board.
- It does not poll a source and writes nothing back. A silence on the board is not sent to the source.
- It does not evaluate metrics, route alerts, escalate or plan on-call duty. Alertmanager does that before it sends.
