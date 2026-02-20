resource "vargafoundation_hbase_namespace" "analytics" {
  name = "analytics"

  properties = {
    team        = "data-engineering"
    environment = "production"
  }
}

resource "vargafoundation_hbase_namespace" "staging" {
  name = "staging"

  properties = {
    team        = "platform"
    environment = "staging"
  }
}
