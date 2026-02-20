resource "vargafoundation_hdfs_directory" "warehouse" {
  path       = "/data/warehouse"
  owner      = "hive"
  group      = "hadoop"
  permission = "750"
}

resource "vargafoundation_hdfs_directory" "landing" {
  path       = "/data/landing"
  owner      = "airflow"
  group      = "hadoop"
  permission = "770"
}
