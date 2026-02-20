# vargafoundation_hdfs_file_status

Reads the status of an existing HDFS file or directory via the WebHDFS REST API.

## Example Usage

```hcl
data "vargafoundation_hdfs_file_status" "tmp" {
  path = "/tmp"
}

output "tmp_owner" {
  value = data.vargafoundation_hdfs_file_status.tmp.owner
}
```

## Argument Reference

- `path` (String, Required) — The absolute HDFS path to query.

## Attribute Reference

- `id` (String) — The resource identifier (same as the path).
- `type` (String) — The type of the path (`FILE` or `DIRECTORY`).
- `owner` (String) — The owner of the path.
- `group` (String) — The group of the path.
- `permission` (String) — The POSIX permission of the path.
