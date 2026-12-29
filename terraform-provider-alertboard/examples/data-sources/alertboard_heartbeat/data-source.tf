data "alertboard_heartbeat" "backup" {
  name = "Nightly backup"
}

output "backup_state" {
  description = "State of the Heartbeat"
  value       = data.alertboard_heartbeat.backup.state
}
