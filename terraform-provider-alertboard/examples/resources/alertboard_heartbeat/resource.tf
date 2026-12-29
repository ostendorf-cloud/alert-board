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
