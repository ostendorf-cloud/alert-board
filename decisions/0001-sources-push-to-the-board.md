---
status: accepted
date: 2026-12-22
---

# Sources push to the board

## Context

The sources of alerts, such as Alertmanager and Uptime Kuma, often run in a private network. alert-board can run outside of it, also as a hosted app.

## Options

- Poll the sources: alert-board reads their APIs. It needs a route into each private network and credentials for each source.
- Sources push: each source calls alert-board over HTTPS with a token of its own. alert-board needs no route back.

## Decision

Sources push. alert-board polls nothing and writes nothing back to a source.

## Consequences

- No access into a private network is needed.
- A silent source looks like a healthy one. Heartbeats and the time of the last delivery show the difference.
- What a person does on the board, such as resolving an alert, does not change the source.
- A source that cannot send over HTTPS needs something in front of it that can.
