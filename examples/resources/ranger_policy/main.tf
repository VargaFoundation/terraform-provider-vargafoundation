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
        { type = "read", is_allowed = true },
        { type = "write", is_allowed = true },
        { type = "execute", is_allowed = true },
      ]
    },
    {
      groups = ["analysts"]
      accesses = [
        { type = "read", is_allowed = true },
      ]
    },
  ]
}
