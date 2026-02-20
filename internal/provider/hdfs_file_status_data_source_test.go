package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHDFSFileStatusDataSource(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/webhdfs/v1/data/existing", func(w http.ResponseWriter, r *http.Request) {
		op := r.URL.Query().Get("op")
		if op == "GETFILESTATUS" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"FileStatus": map[string]interface{}{
					"pathSuffix": "",
					"type":       "DIRECTORY",
					"owner":      "hadoop",
					"group":      "hdfs",
					"permission": "750",
				},
			})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "vargafoundation" {
  hdfs_endpoint = %q
  username      = "hdfs"
}

data "vargafoundation_hdfs_file_status" "test" {
  path = "/data/existing"
}
`, server.URL),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.vargafoundation_hdfs_file_status.test", "type", "DIRECTORY"),
					resource.TestCheckResourceAttr("data.vargafoundation_hdfs_file_status.test", "owner", "hadoop"),
					resource.TestCheckResourceAttr("data.vargafoundation_hdfs_file_status.test", "group", "hdfs"),
					resource.TestCheckResourceAttr("data.vargafoundation_hdfs_file_status.test", "permission", "750"),
				),
			},
		},
	})
}
