---
title: Alert Board
description: One board for the alerts of Alertmanager, Uptime Kuma and Opsgenie, with Heartbeats, Telegram messages and an API that a model can read.
icon: lucide:house
---

Alert Board collects the alerts of several sources on one board. Alertmanager, Uptime Kuma and Opsgenie push to it. A Heartbeat opens an alert when a service stops calling. A person reads the board in the web app, and a model reads the same alerts through the API with a token. A model can also [sort the alerts](/guides/sort-alerts-with-a-model). Heartbeats and alerts without a timely judgment still send messages.

- [Run Alert Board](/getting-started/run-alert-board) on your machine with Compose.
- [Install Alert Board with Helm](/getting-started/install-with-helm) in a Kubernetes cluster.
- [Connect Alertmanager](/guides/connect-alertmanager) and [connect Uptime Kuma](/guides/connect-uptime-kuma).
- [Connect TrueNAS](/guides/connect-truenas).
- [Read the board with a model](/guides/read-the-board-with-a-model). The [API reference](/api) lists the HTTP operations. See the [MCP guide](/guides/connect-a-model-over-mcp) for the read-only tools.
- [Create windkraft tasks from alerts](/guides/create-windkraft-tasks).
- [Create GitHub issues from alerts](/guides/create-github-issues), with a GitHub App that you register.
- [Manage your account](/guides/manage-your-account): sign-ins, personal keys, export and deletion.
- [Connect a model over MCP](/guides/connect-a-model-over-mcp).

## Limits

- Alert Board sends nothing while it is down. Let [Uptime Kuma watch it](/guides/watch-uptime-kuma) and give that monitor a notification that does not go through Alert Board.
- It does not poll a source and writes nothing back. A silence on the board is not sent to the source.
- It does not evaluate metrics, route alerts, escalate or plan on-call duty. Alertmanager does that before it sends.
