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
