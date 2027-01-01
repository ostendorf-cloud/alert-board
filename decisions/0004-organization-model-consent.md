---
status: superseded
superseded_by: 0008-automatic-windkraft-tasks.md
date: 2026-12-28
---

# Let the organization choose who receives alerts

## Context

[Decision 0002](0002-sort-alerts-with-a-model.md) let the operator turn on sorting for every organization. Alert descriptions and labels can contain personal data. Each organization needs to know where those data go.

## Options

- Let the installation choose one provider for everyone. Organizations cannot choose their own contract.
- Ask each owner to confirm a disclosed recipient. Keep credentials and charges separate per organization.

## Decision

Sorting starts off, including on upgrade. The owner sees the recipient, processing country and fields before enabling it. An allowed organization model takes precedence and may process data in any country. A shared model requires an eligible owner and declared local or German processing. An unavailable model never authorizes switching recipients.

Use ai-go for encrypted credentials, synthetic tests and separate daily limits. Serialize changes and authorization per organization. A call already authorized can finish with its captured credentials. Check the activation again before using its answer.

## Consequences

The model has no tools. Only code writes messages and summaries. A judgment can hold a message, so a wrong answer can delay it until the daily summary. A missing judgment delays delivery by at most 60 seconds. Heartbeats are never judged. An external judge can only cause a message to be sent. Silences and acknowledgments still apply.

Operators must protect the sealing key and keep migration privileges separate from the server login. An unknown charge keeps its reservation for that UTC day.
