---
status: superseded
superseded_by: 0004-organization-model-consent.md
date: 2026-12-24
---

# Sort alerts with a model

## Context

Every alert that opens or resolves sends a message, also one that nobody has to act on. Too many messages get ignored, together with the ones that matter.

## Options

- Rules that people write, such as by severity or label: predictable, but someone has to write and keep them for each system.
- A model judges each alert and holds the ones that need no person: no rules to keep, but a model can be wrong, slow or down.
- A model writes the messages and summaries: its text would reach people without a check.

## Decision

A model judges each alert and decides only whether a message goes out at once. Code writes every message and summary. Each message waits in the queue with a due time, at most 60 seconds, so it goes out when no judgment arrives: provider down or slow, answer invalid, token budget used up, worker stopped. Heartbeats are never judged. External models with a token of the scope `judge` can only have a message sent. Sorting is off until the operator sets a provider.

## Consequences

- A held alert appears on the board at once and in the daily summary, at the latest a day later.
- A model can hold an alert that a person had to see.
- Titles, descriptions, labels, source names and times of alerts go to the provider. A provider on the own network keeps them there.
- Text in an alert comes from other systems and can try to talk the model into holding it. The model has no tools and the daily summary still lists the alert.
- A message can arrive up to 60 seconds later than without a model.
