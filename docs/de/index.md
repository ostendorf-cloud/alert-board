---
title: alert-board
description: Ein Board für die Alerts von Alertmanager und Uptime Kuma, mit Heartbeats, Telegram-Nachrichten und einer API, die ein Modell lesen kann.
icon: lucide:house
---

alert-board sammelt die Alerts mehrerer Quellen auf einem Board. Alertmanager und Uptime Kuma schicken sie dorthin. Ein Heartbeat öffnet einen Alert, wenn ein Dienst nicht mehr anruft. Ein Mensch liest das Board in der Web-App, und ein Modell liest dieselben Alerts über die API mit einem Token. Ein Modell kann die Alerts auch [sortieren](/guides/sort-alerts-with-a-model), sodass nur die sofort senden, die eine Person brauchen.

- [alert-board starten](/getting-started/run-alert-board) auf deinem Rechner mit Compose.
- [alert-board mit Helm installieren](/getting-started/install-with-helm) in einem Kubernetes-Cluster.
- [Alertmanager anbinden](/guides/connect-alertmanager) und [Uptime Kuma anbinden](/guides/connect-uptime-kuma).
- [Das Board mit einem Modell lesen](/guides/read-the-board-with-a-model). Die [API-Referenz](/api) listet jede Operation.
- [GitHub-Issues aus Alerts anlegen](/guides/create-github-issues), mit einer GitHub-App, die du registrierst.
- [Ein Modell über MCP anbinden](/guides/connect-a-model-over-mcp).

## Grenzen

- alert-board schickt nichts, solange es ausgefallen ist. Lass [Uptime Kuma es überwachen](/guides/watch-uptime-kuma) und gib diesem Monitor eine Benachrichtigung, die nicht über alert-board läuft.
- Es fragt keine Quelle ab und schreibt nichts zurück. Eine Stummschaltung auf dem Board geht nicht an die Quelle.
- Es wertet keine Metriken aus, leitet keine Alerts weiter, eskaliert nicht und plant keine Rufbereitschaft. Das macht Alertmanager, bevor er sendet.
