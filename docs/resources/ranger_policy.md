# vargafoundation_ranger_policy

Manages an Apache Ranger policy via the Ranger Admin REST API.

## Example Usage

```hcl
resource "vargafoundation_ranger_policy" "hdfs_data_access" {
  name    = "data-warehouse-access"
  service = "hadoop_hdfs"

  resources = {
    path = {
      values       = ["/data/warehouse"]
      is_recursive = true
    }
  }

  policy_items = [
    {
      users  = ["hive", "spark"]
      groups = ["data-engineers"]
      accesses = [
        { type = "read",    is_allowed = true },
        { type = "write",   is_allowed = true },
        { type = "execute", is_allowed = true },
      ]
    },
  ]
}

resource "vargafoundation_ranger_policy" "hive_db_access" {
  name    = "hive-analytics-db"
  service = "hadoop_hive"

  resources = {
    database = {
      values = ["analytics"]
    }
    table = {
      values = ["*"]
    }
    column = {
      values = ["*"]
    }
  }

  policy_items = [
    {
      groups = ["analysts"]
      accesses = [
        { type = "select" },
      ]
    },
  ]
}
```

## Argument Reference

- `name` (String, Required) — The name of the Ranger policy.
- `service` (String, Required) — The Ranger service name this policy belongs to (e.g., `hadoop_hdfs`, `hadoop_hive`).
- `description` (String, Optional) — A description of the policy.
- `is_enabled` (Bool, Optional) — Whether the policy is enabled. Defaults to `true`.
- `is_audit_enabled` (Bool, Optional) — Whether auditing is enabled. Defaults to `true`.
- `resources` (Map of Objects, Required) — The resources this policy applies to. Each key is a resource type (e.g., `path`, `database`, `table`).
  - `values` (List of String, Required) — The resource values.
  - `is_excludes` (Bool, Optional) — Whether these values are excluded. Defaults to `false`.
  - `is_recursive` (Bool, Optional) — Whether the policy applies recursively. Defaults to `false`.
- `policy_items` (List of Objects, Required) — The access policy items.
  - `users` (List of String, Optional) — Users granted access.
  - `groups` (List of String, Optional) — Groups granted access.
  - `accesses` (List of Objects, Required) — The access types.
    - `type` (String, Required) — The access type (e.g., `read`, `write`, `execute`, `select`).
    - `is_allowed` (Bool, Optional) — Whether this access is allowed. Defaults to `true`.
  - `delegate_admin` (Bool, Optional) — Whether to delegate admin. Defaults to `false`.

## Attribute Reference

- `id` (String) — The Ranger policy ID (numeric, stored as string).
