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
