---
page_title: "alertboard_channel Resource"
description: |-
  A Telegram chat that gets the messages of Alert Board.
---

# alertboard_channel (Resource)

A Telegram chat that gets the messages of Alert Board.

## Example

```terraform
variable "bot_token" {
  description = "Token of the Telegram bot"
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "alertboard_channel" "on_call" {
  name     = "On call"
  chat_id  = "-1001234567890"
  language = "en-US"

  bot_token_wo         = var.bot_token
  bot_token_wo_version = 1
}
```

## Schema

### Required

- `bot_token_wo` (String, Sensitive, Write-only) Token of the Telegram bot.
- `bot_token_wo_version` (Number) Version of the secret, a whole number. A change sends `bot_token_wo` again. The version of the secret in your secret store fits here.
- `chat_id` (String) ID of the Telegram chat, 1 to 64 characters without white space.
- `language` (String) Language of the messages, `en-US` or `de-DE`.
- `name` (String) Name of the channel, 1 to 80 characters without white space at the ends.

### Read-Only

- `created_at` (String) Time of the creation.
- `id` (String) ID of the channel.

## Import

The import takes the ID of the channel.

```terraform
import {
  to = alertboard_channel.on_call
  id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
}
```

The command does the same:

```sh
tofu import alertboard_channel.on_call 0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e
```

The API never returns the current bot token, so the first apply after the import sends the configured one. It may be the current one.

## Rotate the secret

1. Get a new token from the BotFather in Telegram.
2. Pass it in `bot_token_wo` and raise `bot_token_wo_version`.
3. Run `tofu apply`. Until then, Alert Board sends with the old token.

If you change only `bot_token_wo`, the plan is empty and Alert Board keeps the old secret.
