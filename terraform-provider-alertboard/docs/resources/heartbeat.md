---
page_title: "alertboard_heartbeat Resource"
description: |-
  A dead man's switch: an alert opens when the pings stop.
---

# alertboard_heartbeat (Resource)

A dead man's switch: a service pings an address regularly, and an alert opens when the pings stop.

## Example

```terraform
variable "ping_token" {
  description = "Secret of the ping address: abp_ and 43 random characters"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_heartbeat" "backup" {
  name             = "Nightly backup"
  interval_seconds = 86400
  grace_seconds    = 3600

  token_wo         = var.ping_token
  token_wo_version = 1
}
```

## Ping address

The ping address is `<endpoint>/v1/pings/<token>`, with the `endpoint` of the provider and the value of `token_wo`. The whole address is a secret. The resource does not return it, because it would then be in the state.

A person can pause a Heartbeat in the web app. The provider neither changes nor reports this. The data source `alertboard_heartbeat` shows it in `state`.

## Schema

### Required

- `grace_seconds` (Number) Seconds that a ping may be late, 0 to 604800.
- `interval_seconds` (Number) Seconds between two pings, 30 to 2678400.
- `name` (String) Name on the board, 1 to 80 characters without white space at the ends.
- `token_wo` (String, Sensitive, Write-only) Secret at the end of the ping address: `abp_` and 43 to 128 characters of `A-Z`, `a-z`, `0-9`, `-` and `_`, at least 16 of them different.
- `token_wo_version` (Number) Version of the secret, a whole number. A change sends `token_wo` again. The version of the secret in your secret store fits here.

### Read-Only

- `created_at` (String) Time of the creation.
- `id` (String) ID of the Heartbeat.

## Import

The import takes the ID of the Heartbeat.

```terraform
import {
  to = alertboard_heartbeat.backup
  id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}
```

The command does the same:

```sh
tofu import alertboard_heartbeat.backup 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
```

The API never returns the current secret, so the first apply after the import replaces it with the configured one. Supply a new secret for this. Alert Board refuses the current one with "The secret is in use".

## Rotate the secret

1. Generate a new secret:

   ```sh
   printf 'abp_%s' "$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
   ```

2. Pass it in `token_wo` and raise `token_wo_version`.
3. Run `tofu apply`. The old ping address stops working at once, so give the new one to the service right after it.

If you change only `token_wo`, the plan is empty and Alert Board keeps the old secret.
