package provider_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHBaseNamespaceResource(t *testing.T) {
	var mu sync.Mutex
	namespaces := make(map[string]map[string]string)

	mux := http.NewServeMux()

	mux.HandleFunc("/namespaces/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		name := strings.TrimPrefix(r.URL.Path, "/namespaces/")

		switch r.Method {
		case http.MethodPost:
			props := make(map[string]string)
			body, _ := io.ReadAll(r.Body)
			if len(body) > 0 {
				json.Unmarshal(body, &props)
			}
			namespaces[name] = props
			w.WriteHeader(http.StatusCreated)

		case http.MethodGet:
			props, ok := namespaces[name]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(props)

		case http.MethodPut:
			props := make(map[string]string)
			body, _ := io.ReadAll(r.Body)
			if len(body) > 0 {
				json.Unmarshal(body, &props)
			}
			namespaces[name] = props
			w.WriteHeader(http.StatusOK)

		case http.MethodDelete:
			delete(namespaces, name)
			w.WriteHeader(http.StatusOK)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read
			{
				Config: testAccHBaseNamespaceConfig(server.URL, "test_ns", `{ team = "data-eng" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_hbase_namespace.test", "name", "test_ns"),
					resource.TestCheckResourceAttr("vargafoundation_hbase_namespace.test", "properties.team", "data-eng"),
				),
			},
			// Update properties
			{
				Config: testAccHBaseNamespaceConfig(server.URL, "test_ns", `{ team = "platform" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_hbase_namespace.test", "properties.team", "platform"),
				),
			},
		},
	})
}

func testAccHBaseNamespaceConfig(endpoint, name, properties string) string {
	return fmt.Sprintf(`
provider "vargafoundation" {
  hbase_endpoint = %[1]q
}

resource "vargafoundation_hbase_namespace" "test" {
  name       = %[2]q
  properties = %[3]s
}
`, endpoint, name, properties)
}
