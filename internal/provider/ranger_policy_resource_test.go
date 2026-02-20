package provider_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRangerPolicyResource(t *testing.T) {
	var mu sync.Mutex
	policies := make(map[int64]map[string]interface{})
	var nextID int64 = 1

	mux := http.NewServeMux()

	// POST - Create
	mux.HandleFunc("POST /service/public/v2/api/policy", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		body, _ := io.ReadAll(r.Body)
		var p map[string]interface{}
		json.Unmarshal(body, &p)
		p["id"] = float64(nextID)
		policies[nextID] = p
		nextID++
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})

	// GET/PUT/DELETE by ID
	mux.HandleFunc("/service/public/v2/api/policy/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		// Parse ID from URL
		var id int64
		fmt.Sscanf(r.URL.Path, "/service/public/v2/api/policy/%d", &id)

		switch r.Method {
		case http.MethodGet:
			p, ok := policies[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)

		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			var p map[string]interface{}
			json.Unmarshal(body, &p)
			p["id"] = float64(id)
			policies[id] = p
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)

		case http.MethodDelete:
			delete(policies, id)
			w.WriteHeader(http.StatusNoContent)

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
				Config: testAccRangerPolicyConfig(server.URL, "test-policy", "hdfs_service"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_ranger_policy.test", "name", "test-policy"),
					resource.TestCheckResourceAttr("vargafoundation_ranger_policy.test", "service", "hdfs_service"),
					resource.TestCheckResourceAttr("vargafoundation_ranger_policy.test", "is_enabled", "true"),
					resource.TestCheckResourceAttrSet("vargafoundation_ranger_policy.test", "id"),
				),
			},
			// Update
			{
				Config: testAccRangerPolicyConfig(server.URL, "test-policy-updated", "hdfs_service"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vargafoundation_ranger_policy.test", "name", "test-policy-updated"),
				),
			},
		},
	})
}

func testAccRangerPolicyConfig(endpoint, name, service string) string {
	return fmt.Sprintf(`
provider "vargafoundation" {
  ranger_endpoint = %[1]q
  username        = "admin"
  password        = "admin"
}

resource "vargafoundation_ranger_policy" "test" {
  name    = %[2]q
  service = %[3]q

  resources = {
    path = {
      values       = ["/data/warehouse"]
      is_recursive = true
    }
  }

  policy_items = [
    {
      users = ["hive"]
      accesses = [
        {
          type       = "read"
          is_allowed = true
        },
        {
          type       = "write"
          is_allowed = true
        },
      ]
    },
  ]
}
`, endpoint, name, service)
}
