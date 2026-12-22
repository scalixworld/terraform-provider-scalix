---
page_title: "scalix_project Resource - scalix"
description: |-
  Manages a Scalix Cloud project.
---

# scalix_project (Resource)

Manages a Scalix Cloud project within an organization.

## Example Usage

```hcl
resource "scalix_project" "app" {
  org_id = var.scalix_org_id
  name   = "my-app"
  slug   = "my-app"
}
```

## Schema

### Required

- `org_id` (String) Organization ID.
- `name` (String) Human-readable project name.

### Optional

- `slug` (String) URL-safe project slug.

### Read-Only

- `id` (String) Project ID.
