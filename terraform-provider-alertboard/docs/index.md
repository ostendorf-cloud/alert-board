---
page_title: "Alert Board provider"
description: |-
  Manages the sources, Heartbeats and Telegram channels of one Alert Board organization.
---

# Alert Board provider

The provider manages the sources, Heartbeats and Telegram channels of one [Alert Board](https://github.com/ostendorf-cloud/alert-board) organization. It needs OpenTofu 1.11 or newer, because its secrets are write-only arguments.

## Example

```terraform
terraform {
  required_version = ">= 1.11.0"

  required_providers {
    alertboard = {
      source  = "ostendorf-cloud/alertboard"
      version = "0.0.1"
    }
  }
}

# The token comes from the environment variable ALERTBOARD_TOKEN.
provider "alertboard" {
  endpoint        = "https://api.example.com"
  organization_id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}
```

## Token

Create an API token with the access **Manage sources, Heartbeats and channels** on the page **API tokens** of the web app. A token with another scope is refused. Before the provider reads a resource, it lists the sources once to check the address, the token and the organization.

One token can write 120 times per minute. After that, Alert Board answers `429`, and the provider waits as long as the answer says. It repeats such a request up to 4 times. It repeats a read up to 4 times after a network error, too. It never repeats a write that got no answer.

## Secrets

The arguments that end with `_wo` are write-only: OpenTofu passes them to the provider and stores them neither in the plan nor in the state. OpenTofu therefore cannot see that a secret changed. Raise the argument with `_wo_version` in the same change to send the new secret.

Pass the secret from an ephemeral variable or an ephemeral resource. A normal variable stays out of the state as well, but a saved plan file contains it.

## Schema

### Optional

- `endpoint` (String) Address of the Alert Board API, with `http` or `https`. Without it, the environment variable `ALERTBOARD_ENDPOINT` is used. One of the two is required.
- `organization_id` (String) ID of the organization, a UUID. Without it, the environment variable `ALERTBOARD_ORGANIZATION_ID` is used. One of the two is required.
- `token` (String, Sensitive) API token with the scope `manage`. Without it, the environment variable `ALERTBOARD_TOKEN` is used. One of the two is required.
