---
page_title: "scalix_run_service Resource - scalix"
description: |-
  Manages a Scalix Run container service with autoscaling and scale-to-zero.
---

# scalix_run_service (Resource)

Deploys and scales a containerized web app or API on **Scalix Run** with automatic HTTPS and scale-to-zero (`min_instances = 0`).

## Example Usage

```hcl
resource "scalix_run_service" "api" {
  name          = "api-service"
  image_ref     = "registry.scalix.world/<project-id>/api:v2"
  port          = 8080
  min_instances = 0
  max_instances = 10
}
```

## Schema

### Required

- `name` (String) Service name.
- `image_ref` (String) Container image in the Scalix Container Registry (`registry.scalix.world/<project-id>/<repo>:<tag>`).

### Optional

- `port` (Number) Container listening port (default `8080`).
- `min_instances` (Number) Minimum instances (`0` enables scale-to-zero).
- `max_instances` (Number) Maximum autoscaling instances.

### Read-Only

- `id` (String) Service ID.
- `instances` (Number) Current running instance count.
- `status` (String) Current service status.
