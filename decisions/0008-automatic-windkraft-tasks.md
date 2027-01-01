---
status: accepted
date: 2027-01-01
---

# Create windkraft tasks for fixable alerts

## Context

[Sorting](0002-sort-alerts-with-a-model.md) and [organization consent](0004-organization-model-consent.md) let the built-in model suggest when to send a message. Repeated failures can also point to a change in code or configuration. Sending a task can disclose data and start an agent.

## Options

- Let a person review every draft. Work waits for someone to see the alert.
- Let an organization choose projects and a daily limit. A wrong assessment can start unnecessary work.

## Decision

Keep sorting off until the owner confirms the recipient, country and fields. An allowed organization model takes precedence and can process data in any country. Shared processing requires an eligible owner and local or German processing. Never switch recipients on failure. Use ai-go for sealed credentials, synthetic tests and separate UTC budgets. Keep unknown charges reserved. Serialize consent and authorization per organization. An authorized call may finish with its captured credentials. Recheck activation before using the answer.

Code writes messages and summaries. The model has no tools. Only a timely judgment can hold a message for the daily summary. After at most 60 seconds without a judgment the message is due. Keep silences and acknowledgments. Never judge Heartbeats. External judges can only cause a message to go out.

Separately, owners and admins can enable automatic windkraft tasks. Use the same judgment to assess fixability independently of urgency. Require a current, relevant and fixable alert. Treat incoming text as untrusted. Group only within the same server and project. Use Create tasks access and never read status. Keep GitHub issues manual.

## Consequences

Readers of a project can see the data sent there. New can start an agent immediately. Reserve one slot per send before calling windkraft, by default five per organization per UTC day. Keep earlier links across recurrences. When confirmation is missing, a person checks the project before retrying. The board performs no repair.
