# Terraform Provider for Scalix Cloud

[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18661/badge)](https://www.bestpractices.dev/projects/18661)

Official Terraform provider for **[Scalix Cloud](https://scalix.world)** — manage ScalixNova PostgreSQL databases, Scalix Run container services, serverless functions, storage buckets, KV stores, and custom domains as code.

## Usage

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
  # Reads SCALIX_TOKEN from environment by default
}
```

## Documentation
- [Scalix Terraform Docs](https://docs.scalix.world/terraform)
- [Examples](./examples)
