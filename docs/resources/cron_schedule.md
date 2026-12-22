---
page_title: "scalix_cron_schedule Resource - scalix"
description: |-
  Manages a scheduled cron job on Scalix Cloud.
---

# scalix_cron_schedule (Resource)

Creates and manages a recurring cron schedule targeting a Scalix Function or webhook.

## Example Usage

```hcl
resource "scalix_cron_schedule" "cleanup" {
  name        = "daily-cleanup"
  expression  = "0 3 * * *"
  action_type = "function"
  action_ref  = scalix_function.api.id
}
```

## Schema

### Required

- `name` (String) Schedule name.
- `expression` (String) Standard 5-field cron expression.
- `action_type` (String) Target action type (e.g. `function` or `webhook`).
- `action_ref` (String) Target resource ID or URL.

### Read-Only

- `id` (String) Schedule ID.
- `status` (String) Schedule status.
