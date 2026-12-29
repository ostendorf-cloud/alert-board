---
page_title: "alertboard_source Resource"
description: |-
  A system that pushes its alerts to Alert Board.
---

# alertboard_source (Resource)

A system that pushes its alerts to Alert Board: an Alertmanager or an Uptime Kuma.

## Example

```terraform
variable "source_token" {
  description = "Token of the source: abs_ and 43 random characters"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_source" "cluster" {
  name   = "Production cluster"
  kind   = "alertmanager"
  notify = true

  token_wo         = var.source_token
  token_wo_version = 1
}
```

## Schema

### Required

- `kind` (String) Program that delivers, `alertmanager` or `uptime_kuma`. A change replaces the source.
- `name` (String) Name on the board, 1 to 80 characters without white space at the ends.
- `token_wo` (String, Sensitive, Write-only) Token that the source delivers with: `abs_` and 43 to 128 characters of `A-Z`, `a-z`, `0-9`, `-` and `_`, at least 16 of them different.
- `token_wo_version` (Number) Version of the secret, a whole number. A change sends `token_wo` again. The version of the secret in your secret store fits here.

### Optional

- `notify` (Boolean) Whether alerts of the source send messages. Default `false`.
- `stale_after_hours` (Number) Hours after which an alert that is not repeated ends as stale, 1 to 720. Default `24`. Monitors of Uptime Kuma never go stale.

### Read-Only

- `created_at` (String) Time of the creation.
- `id` (String) ID of the source.
- `intake_url` (String) Address that the source delivers to.

## Import

The import takes the ID of the source.

```terraform
import {
  to = alertboard_source.cluster
  id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}
```

The command does the same:

```sh
tofu import alertboard_source.cluster 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
```

The API never returns the current secret, so the first apply after the import replaces it with the configured one. Supply a new secret for this. Alert Board refuses the current one with "The secret is in use".

## Rotate the secret

1. Generate a new secret:

   ```sh
   printf 'abs_%s' "$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
   ```

2. Pass it in `token_wo` and raise `token_wo_version`.
3. Run `tofu apply`. The old token stops working at once, so give the new one to the source right after it.

If you change only `token_wo`, the plan is empty and Alert Board keeps the old secret.
