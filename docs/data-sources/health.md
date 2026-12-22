---
page_title: "scalix_health Data Source - scalix"
description: |-
  Reads the live health status of the Scalix Cloud API.
---

# scalix_health (Data Source)

Checks the live health and version of the Scalix Cloud API.

## Example Usage

```hcl
data "scalix_health" "platform" {}

output "platform_status" {
  value = data.scalix_health.platform.status
}
```

## Schema

### Read-Only

- `status` (String) Platform health status.
- `version` (String) API version.
- `uptime` (String) Platform uptime string.
