---
page_title: "alertboard_source Data Source"
description: |-
  Reads a source by its ID or its name.
---

# alertboard_source (Data Source)

Reads a source by its ID or its name. It returns no secret.

## Example

```terraform
data "alertboard_source" "cluster" {
  name = "Production cluster"
}

output "cluster_intake_url" {
  description = "Address for the webhook of Alertmanager"
  value       = data.alertboard_source.cluster.intake_url
}
```

## Schema

### Optional

- `id` (String) ID of the source. Set either `id` or `name`.
- `name` (String) Name of the source, in the same case. Set either `id` or `name`. In the web app, a person can use a name twice. The error then lists the IDs.

### Read-Only

- `created_at` (String) Time of the creation.
- `intake_url` (String) Address that the source delivers to.
- `kind` (String) Program that delivers, `alertmanager` or `uptime_kuma`.
- `last_delivery_at` (String) Time of the last delivery. Null while the source never delivered.
- `notify` (Boolean) Whether alerts of the source send messages.
- `secret_renewed_at` (String) Time when the token was last replaced. Null when no replacement is known.
- `secret_set` (Boolean) Whether a token is stored.
- `stale_after_hours` (Number) Hours after which an alert that is not repeated ends as stale.
