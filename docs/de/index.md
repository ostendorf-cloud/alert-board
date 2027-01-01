---
title: Alert Board
description: Ein Board für die Alerts von Alertmanager, Uptime Kuma und Opsgenie, mit Heartbeats, Nachrichten in Telegram und einer API, über die auch ein Modell mitlesen kann.
icon: lucide:house
---

Alert Board sammelt die Alerts mehrerer Quellen auf einem Board. Alertmanager, Uptime Kuma und Opsgenie schicken ihre Alerts von sich aus dorthin, und wenn sich ein Dienst nicht mehr meldet, öffnet ein Heartbeat einen Alert. Du liest das Board in der Web-App. Ein Modell kann dieselben Alerts mit einem Token über die API lesen und sie auf Wunsch [sortieren](/guides/sort-alerts-with-a-model). Bei Heartbeats und bei Alerts ohne rechtzeitige Einschätzung gehen die Nachrichten weiterhin raus.

- [Alert Board starten](/getting-started/run-alert-board), mit Compose auf deinem Rechner.
- [Alert Board mit Helm installieren](/getting-started/install-with-helm), in einem Kubernetes-Cluster.
- [Alertmanager anbinden](/guides/connect-alertmanager) und [Uptime Kuma anbinden](/guides/connect-uptime-kuma).
- [TrueNAS anbinden](/guides/connect-truenas).
- [Das Board mit einem Modell lesen](/guides/read-the-board-with-a-model). Die [API-Referenz](/api) beschreibt die HTTP-Aufrufe. Im [MCP-Leitfaden](/guides/connect-a-model-over-mcp) findest du die Tools zum Lesen.
- [windkraft-Aufgaben aus Alerts anlegen](/guides/create-windkraft-tasks).
- [GitHub-Issues aus Alerts anlegen](/guides/create-github-issues). Dafür registrierst du eine eigene GitHub-App.
- [Konto verwalten](/guides/manage-your-account), also Anmeldewege, persönliche Schlüssel, Export und Löschen.
- [Ein Modell über MCP anbinden](/guides/connect-a-model-over-mcp).

## Grenzen

- Solange Alert Board ausgefallen ist, verschickt es nichts. Lass es deshalb [von Uptime Kuma überwachen](/guides/watch-uptime-kuma) und gib diesem Monitor eine Benachrichtigung, die nicht über Alert Board läuft.
- Es fragt keine Quelle ab und schreibt auch nichts zurück. Wenn du einen Alert auf dem Board stummschaltest, erfährt die Quelle davon nichts.
- Es wertet keine Metriken aus, leitet keine Alerts weiter, eskaliert nicht und plant auch keine Rufbereitschaft. Darum kümmert sich Alertmanager, bevor er etwas schickt.
