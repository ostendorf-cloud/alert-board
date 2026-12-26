---
title: alert-board
description: Ein Board für die Alerts von Alertmanager und Uptime Kuma, mit Heartbeats, Nachrichten in Telegram und einer API, über die auch ein Modell mitlesen kann.
icon: lucide:house
---

alert-board sammelt die Alerts mehrerer Quellen auf einem Board. Alertmanager und Uptime Kuma schicken ihre Alerts von sich aus dorthin, und wenn sich ein Dienst nicht mehr meldet, öffnet ein Heartbeat einen Alert. Du liest das Board in der Web-App. Ein Modell kann dieselben Alerts mit einem Token über die API lesen und sie auf Wunsch [sortieren](/guides/sort-alerts-with-a-model), sodass nur die sofort gemeldet werden, bei denen Eingreifen nötig ist.

- [alert-board starten](/getting-started/run-alert-board), mit Compose auf deinem Rechner.
- [alert-board mit Helm installieren](/getting-started/install-with-helm), in einem Kubernetes-Cluster.
- [Alertmanager anbinden](/guides/connect-alertmanager) und [Uptime Kuma anbinden](/guides/connect-uptime-kuma).
- [Das Board mit einem Modell lesen](/guides/read-the-board-with-a-model). Alle Operationen stehen in der [API-Referenz](/api).
- [GitHub-Issues aus Alerts anlegen](/guides/create-github-issues). Dafür registrierst du eine eigene GitHub-App.
- [Ein Modell über MCP anbinden](/guides/connect-a-model-over-mcp).

## Grenzen

- Solange alert-board ausgefallen ist, verschickt es nichts. Lass es deshalb [von Uptime Kuma überwachen](/guides/watch-uptime-kuma) und gib diesem Monitor eine Benachrichtigung, die nicht über alert-board läuft.
- Es fragt keine Quelle ab und schreibt auch nichts zurück. Wenn du einen Alert auf dem Board stummschaltest, erfährt die Quelle davon nichts.
- Es wertet keine Metriken aus, leitet keine Alerts weiter, eskaliert nicht und plant auch keine Rufbereitschaft. Darum kümmert sich Alertmanager, bevor er etwas schickt.
