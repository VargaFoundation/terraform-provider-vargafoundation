# vargafoundation_hdfs_directory

Manages an HDFS directory via the WebHDFS REST API.

## Example Usage

```hcl
resource "vargafoundation_hdfs_directory" "warehouse" {
  path       = "/data/warehouse"
  owner      = "hive"
  group      = "hadoop"
  permission = "750"
}

resource "vargafoundation_hdfs_directory" "landing" {
  path       = "/data/landing"
  permission = "770"
}
```

## Argument Reference

- `path` (String, Required) — The absolute HDFS path of the directory. **Changing this forces recreation.**
- `owner` (String, Optional) — The owner of the directory. Read from HDFS if not set.
- `group` (String, Optional) — The group of the directory. Read from HDFS if not set.
- `permission` (String, Optional) — The POSIX permission (e.g., `755`). Defaults to `755`.

## Attribute Reference

- `id` (String) — The resource identifier (same as the path).

## Import

HDFS directories can be imported using the path:

```bash
terraform import vargafoundation_hdfs_directory.warehouse /data/warehouse
```
