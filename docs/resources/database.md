---
page_title: "scalix_database Resource - scalix"
description: |-
  Manages a ScalixNova serverless PostgreSQL database.
---

# scalix_database (Resource)

Provisions and manages a **ScalixNova** serverless PostgreSQL database (PostgreSQL 16, 17, or 18).

## Example Usage

```hcl
resource "scalix_database" "main" {
  name       = "app-db"
  pg_version = "16"
  isolation  = "shared"
}

output "database_url" {
  value     = scalix_database.main.connection_string
  sensitive = true
}
```

## Schema

### Required

- `name` (String) Database name.

### Optional

- `pg_version` (String) PostgreSQL major version (`16`, `17`, or `18`). Defaults to `16`.
- `isolation` (String) Isolation tier (`shared` or `dedicated`).

### Read-Only

- `id` (String) Database ID.
- `pg_database` (String) Underlying PostgreSQL database name.
- `tenant_id` (String) Tenant identifier.
- `connection_string` (String, Sensitive) PostgreSQL connection URI (`DATABASE_URL`).
- `status` (String) Provisioning status.
- `created_at` (String) Creation timestamp.
