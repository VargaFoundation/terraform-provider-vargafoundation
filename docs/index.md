# VargaFoundation Provider

The VargaFoundation provider manages resources in an Apache Hadoop cluster. It supports:

- **HDFS directories** via the WebHDFS REST API
- **Apache Ranger policies** via the Ranger Admin REST API
- **HBase namespaces** via the HBase REST API (Stargate)

## Example Usage

```hcl
provider "vargafoundation" {
  hdfs_endpoint   = "http://namenode:9870"
  ranger_endpoint = "http://ranger:6080"
  hbase_endpoint  = "http://hbase-rest:8080"
  username        = "admin"
  password        = "admin"
}
```

## Authentication

The provider supports HTTP basic authentication for Ranger and simple authentication for WebHDFS.

All configuration values can alternatively be set via environment variables:

| Attribute          | Environment Variable |
|--------------------|---------------------|
| `hdfs_endpoint`    | `HDFS_ENDPOINT`     |
| `ranger_endpoint`  | `RANGER_ENDPOINT`   |
| `hbase_endpoint`   | `HBASE_ENDPOINT`    |
| `username`         | `HADOOP_USERNAME`   |
| `password`         | `HADOOP_PASSWORD`   |

## Schema

### Optional

- `hdfs_endpoint` (String) — The WebHDFS endpoint URL (e.g., `http://namenode:9870`).
- `ranger_endpoint` (String) — The Apache Ranger endpoint URL (e.g., `http://ranger:6080`).
- `hbase_endpoint` (String) — The HBase REST endpoint URL (e.g., `http://hbase-rest:8080`).
- `username` (String) — Username for authentication.
- `password` (String, Sensitive) — Password for authentication (used by Ranger).
