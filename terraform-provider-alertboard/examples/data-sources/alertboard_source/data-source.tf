data "alertboard_source" "cluster" {
  name = "Production cluster"
}

output "cluster_intake_url" {
  description = "Address for the webhook of Alertmanager"
  value       = data.alertboard_source.cluster.intake_url
}
