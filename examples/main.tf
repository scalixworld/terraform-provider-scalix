terraform {
  required_providers {
    scalix = {
      source = "scalix/scalix"
    }
  }
}

provider "scalix" {
  # api_url = "https://api.scalix.world"   # or SCALIX_API_URL env var
  # token   = "scalix_sk_..."              # or SCALIX_TOKEN env var
}

# --- Data Sources ---

data "scalix_health" "gw" {}

output "gateway_status" {
  value = data.scalix_health.gw.status
}

data "scalix_project" "main" {
  org_id = "org_abc123"
  slug   = "my-project"
}

# --- Project ---

resource "scalix_project" "demo" {
  org_id = "org_abc123"
  name   = "demo-project"
}

# --- Function ---

resource "scalix_database" "prod" {
  name       = "prod"
  pg_version = "18" # "16" (default), "17", or "18" - fixed for the life of the database
  # isolation = "dedicated"                # Firecracker microVM tier (PG 16 only)
}

resource "scalix_function" "api" {
  name  = "api-handler"
  image = "registry.scalix.world/my-org/api:latest"
}

# --- Domain ---

resource "scalix_domain" "app" {
  domain = "app.example.com"
  target = scalix_function.api.id
}

# --- Storage Bucket ---

resource "scalix_storage_bucket" "assets" {
  name   = "static-assets"
  public = true
}

# --- Cron Schedule ---

resource "scalix_cron_schedule" "cleanup" {
  name        = "nightly-cleanup"
  expression  = "0 2 * * *"
  action_type = "function"
  action_ref  = scalix_function.api.id
}
