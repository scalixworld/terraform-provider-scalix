---
page_title: "scalix_function Resource - scalix"
description: |-
  Manages a Scalix Cloud serverless function.
---

# scalix_function (Resource)

Deploys and manages a serverless function on **Scalix Functions**.

## Example Usage

```hcl
resource "scalix_function" "api" {
  name  = "api-handler"
  image = "registry.scalix.world/<project-id>/api:latest"
}
```

## Schema

### Required

- `name` (String) Function name.
- `image` (String) Container image reference.

### Read-Only

- `id` (String) Function ID.
- `status` (String) Function status.
- `url` (String) Public HTTPS invocation URL.
