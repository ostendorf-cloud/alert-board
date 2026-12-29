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
