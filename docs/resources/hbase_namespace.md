# vargafoundation_hbase_namespace

Manages an HBase namespace via the HBase REST API (Stargate).

## Example Usage

```hcl
resource "vargafoundation_hbase_namespace" "analytics" {
  name = "analytics"

  properties = {
    team        = "data-engineering"
    environment = "production"
  }
}

resource "vargafoundation_hbase_namespace" "staging" {
  name = "staging"
}
```

## Argument Reference

- `name` (String, Required) — The name of the HBase namespace. **Changing this forces recreation.**
- `properties` (Map of String, Optional) — Key-value properties for the namespace.

## Attribute Reference

- `id` (String) — The resource identifier (same as the namespace name).

## Import

HBase namespaces can be imported using the name:

```bash
terraform import vargafoundation_hbase_namespace.analytics analytics
```
