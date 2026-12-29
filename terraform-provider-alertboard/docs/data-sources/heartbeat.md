---
page_title: "alertboard_heartbeat Data Source"
description: |-
  Reads a Heartbeat by its ID or its name.
---

# alertboard_heartbeat (Data Source)

Reads a Heartbeat by its ID or its name. It does not return the ping address, because that is a secret.

## Example

```terraform
data "alertboard_heartbeat" "backup" {
  name = "Nightly backup"
}

output "backup_state" {
  description = "State of the Heartbeat"
  value       = data.alertboard_heartbeat.backup.state
}
```

## Schema

### Optional

- `id` (String) ID of the Heartbeat. Set either `id` or `name`.
- `name` (String) Name of the Heartbeat, in the same case. Set either `id` or `name`. In the web app, a person can use a name twice. The error then lists the IDs.

### Read-Only

- `created_at` (String) Time of the creation.
- `deadline_at` (String) Time after which the next ping counts as missed. Null while none is expected.
- `grace_seconds` (Number) Seconds that a ping may be late.
- `interval_seconds` (Number) Seconds between two pings.
- `last_ping_at` (String) Time of the last ping. Null before the first one.
- `secret_renewed_at` (String) Time when the ping address was last replaced. Null when no replacement is known.
- `secret_set` (Boolean) Whether a ping address is stored.
- `state` (String) `waiting` for the first ping, `up` while pings arrive in time, `down` when one is missing, or `paused`.
