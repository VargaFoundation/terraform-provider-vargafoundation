package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHDFSDirectoryResource(t *testing.T) {
	// Mock WebHDFS server
	mux := http.NewServeMux()
	dirCreated := false
	currentOwner := "hdfs"
	currentGroup := "supergroup"
	currentPermission := "755"

	mux.HandleFunc("/webhdfs/v1/data/test_dir", func(w http.ResponseWriter, r *http.Request) {
		op := r.URL.Query().Get("op")
		switch {
		case r.Method == http.MethodPut && op == "MKDIRS":
			dirCreated = true
			perm := r.URL.Query().Get("permission")
			if perm != "" {
				currentPermission = perm
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]bool{"boolean": true})

		case r.Method == http.MethodGet && op == "GETFILESTATUS":
			if !dirCreated {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"FileStatus": map[string]interface{}{
					"pathSuffix": "",
					"type":       "DIRECTORY",
					"owner":      currentOwner,
					"group":      currentGroup,
					"permission": currentPermission,
				},
			})

		case r.Method == http.MethodPut && op == "SETOWNER":
			if o := r.URL.Query().Get("owner"); o != "" {
				currentOwner = o
			}
			if g := r.URL.Query().Get("group"); g != "" {
				currentGroup = g
			}
			w.WriteHeader(http.StatusOK)

		case r.Method == http.MethodPut && op == "SETPERMISSION":
			if p := r.URL.Query().Get("permission"); p != "" {
				currentPermission = p
			}
			w.WriteHeader(http.StatusOK)

		case r.Method == http.MethodDelete && op == "DELETE":
			dirCreated = false
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]bool{"boolean": true})

		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read
			{
				Config: testAccHDFSDirectoryConfig(server.URL, "/data/test_dir", "755"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_hdfs_directory.test", "path", "/data/test_dir"),
					resource.TestCheckResourceAttr("vargafoundation_hdfs_directory.test", "permission", "755"),
					resource.TestCheckResourceAttr("vargafoundation_hdfs_directory.test", "owner", "hdfs"),
					resource.TestCheckResourceAttr("vargafoundation_hdfs_directory.test", "group", "supergroup"),
				),
			},
			// Update permission
			{
				Config: testAccHDFSDirectoryConfig(server.URL, "/data/test_dir", "700"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_hdfs_directory.test", "permission", "700"),
				),
			},
		},
	})
}

func testAccHDFSDirectoryConfig(endpoint, path, permission string) string {
	return fmt.Sprintf(`
provider "vargafoundation" {
  hdfs_endpoint = %[1]q
  username      = "hdfs"
}

resource "vargafoundation_hdfs_directory" "test" {
  path       = %[2]q
  permission = %[3]q
}
`, endpoint, path, permission)
}
