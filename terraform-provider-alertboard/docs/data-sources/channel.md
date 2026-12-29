---
page_title: "alertboard_channel Data Source"
description: |-
  Reads a channel by its ID or its name.
---

# alertboard_channel (Data Source)

Reads a channel by its ID or its name. It returns no secret.

## Example

```terraform
data "alertboard_channel" "on_call" {
  name = "On call"
}

output "on_call_chat_id" {
  description = "Chat that gets the messages"
  value       = data.alertboard_channel.on_call.chat_id
}
```

## Schema

### Optional

- `id` (String) ID of the channel. Set either `id` or `name`.
- `name` (String) Name of the channel, in the same case. Set either `id` or `name`. In the web app, a person can use a name twice. The error then lists the IDs.

### Read-Only

- `chat_id` (String) ID of the Telegram chat.
- `created_at` (String) Time of the creation.
- `kind` (String) Kind of the channel, always `telegram`.
- `language` (String) Language of the messages, `en-US` or `de-DE`.
- `last_error` (String) Why the newest message that failed did not arrive. Null without a failure.
- `last_error_at` (String) Time of that failure.
- `secret_renewed_at` (String) Time when a request last sent a new bot token. Null when no replacement is known.
- `secret_set` (Boolean) Whether a bot token is stored.
