---
page_title: "scalix_domain Resource - scalix"
description: |-
  Manages a custom domain and automatic SSL certificate on Scalix Cloud.
---

# scalix_domain (Resource)

Registers a custom domain on Scalix Cloud and provisions automatic TLS.

## Example Usage

```hcl
resource "scalix_domain" "app" {
  domain = "app.example.com"
  target = scalix_run_service.api.name
}
```

## Schema

### Required

- `domain` (String) Custom domain name (e.g. `app.example.com`).
- `target` (String) Target service name.

### Read-Only

- `id` (String) Domain ID.
- `status` (String) DNS verification status.
- `ssl_status` (String) TLS certificate status.
