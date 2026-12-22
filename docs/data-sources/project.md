---
page_title: "scalix_project Data Source - scalix"
description: |-
  Looks up an existing Scalix Cloud project.
---

# scalix_project (Data Source)

Fetches metadata for an existing Scalix Cloud project.

## Example Usage

```hcl
data "scalix_project" "existing" {
  org_id = var.scalix_org_id
  slug   = "my-app"
}
```

## Schema

### Required

- `org_id` (String) Organization ID.
- `slug` (String) Project slug.

### Read-Only

- `id` (String) Project ID.
- `name` (String) Project name.
