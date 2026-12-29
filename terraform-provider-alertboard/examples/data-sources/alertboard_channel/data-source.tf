data "alertboard_channel" "on_call" {
  name = "On call"
}

output "on_call_chat_id" {
  description = "Chat that gets the messages"
  value       = data.alertboard_channel.on_call.chat_id
}
