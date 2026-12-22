---
page_title: "scalix_storage_bucket Resource - scalix"
description: |-
  Manages a Scalix Cloud object storage bucket.
---

# scalix_storage_bucket (Resource)

Creates and manages an S3-compatible object storage bucket on Scalix Cloud.

## Example Usage

```hcl
resource "scalix_storage_bucket" "assets" {
  name   = "app-assets"
  public = false
}
```

## Schema

### Required

- `name` (String) Bucket name.

### Optional

- `public` (Boolean) Whether objects in the bucket are publicly readable (default `false`).

### Read-Only

- `created_at` (String) Creation timestamp.
