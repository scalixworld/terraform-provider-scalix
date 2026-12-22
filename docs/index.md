---
page_title: "Scalix Cloud Provider"
description: |-
  Official Terraform provider for Scalix Cloud — manage projects, ScalixNova Postgres databases, Scalix Run container services, serverless functions, object storage, cron schedules, and custom domains.
---

# Scalix Cloud Provider

The official Terraform provider for **[Scalix Cloud](https://scalix.world)** (`scalixworld/scalix`) lets you manage projects, ScalixNova serverless PostgreSQL databases, Scalix Run container services, serverless functions, object storage buckets, cron schedules, and custom domains as code.

## Example Usage

```hcl
terraform {
  required_providers {
    scalix = {
      source  = "scalixworld/scalix"
      version = "~> 0.1"
    }
  }
}

provider "scalix" {
  # Optional: defaults to https://api.scalix.world and reads SCALIX_TOKEN env var
  token = var.scalix_token
}
```

## Schema

### Optional

- `api_url` (String) Scalix API base URL (defaults to `https://api.scalix.world` or `SCALIX_API_URL` env var).
- `token` (String, Sensitive) Scalix API token (`scalix_sk_*` or `scalix_pat_*`). Can also be set via the `SCALIX_TOKEN` environment variable.
