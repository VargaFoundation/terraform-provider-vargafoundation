# Terraform Provider VargaFoundation

A Terraform provider to manage Apache Hadoop cluster resources:

- **HDFS directories** — Create and manage directories via the WebHDFS REST API
- **Ranger policies** — Create and manage access control policies via the Apache Ranger REST API
- **HBase namespaces** — Create and manage namespaces via the HBase REST API (Stargate)

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.22 (to build the provider)

## Building the Provider

```bash
make build
```

## Installing the Provider

```bash
make install
```

## Using the Provider

```hcl
terraform {
  required_providers {
    vargafoundation = {
      source = "vargafoundation/vargafoundation"
    }
  }
}

provider "vargafoundation" {
  hdfs_endpoint   = "http://namenode:9870"
  ranger_endpoint = "http://ranger:6080"
  hbase_endpoint  = "http://hbase-rest:8080"
  username        = "admin"
  password        = "admin"
}
```

See the [docs/](docs/) directory and [examples/](examples/) directory for full resource documentation and usage examples.

## Development

### Running Tests

Unit tests (no external services required):

```bash
make test
```

Acceptance tests (require `TF_ACC=1`; use mock servers in tests):

```bash
make testacc
```

### Generating Documentation

```bash
make generate
```
