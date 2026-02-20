package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// HBaseClient interacts with the HBase REST API (Stargate).
type HBaseClient struct {
	endpoint   string
	httpClient *http.Client
}

// HBaseNamespace represents an HBase namespace with its properties.
type HBaseNamespace struct {
	Name       string            `json:"-"`
	Properties map[string]string `json:"properties,omitempty"`
}

// NewHBaseClient creates a new HBase REST API client.
func NewHBaseClient(endpoint string, httpClient *http.Client) *HBaseClient {
	return &HBaseClient{
		endpoint:   strings.TrimRight(endpoint, "/"),
		httpClient: httpClient,
	}
}

// CreateNamespace creates an HBase namespace.
func (c *HBaseClient) CreateNamespace(name string, properties map[string]string) error {
	url := fmt.Sprintf("%s/namespaces/%s", c.endpoint, name)

	var body *bytes.Buffer
	if len(properties) > 0 {
		data, err := json.Marshal(properties)
		if err != nil {
			return fmt.Errorf("marshaling properties: %w", err)
		}
		body = bytes.NewBuffer(data)
	} else {
		body = &bytes.Buffer{}
	}

	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}

	// HBase REST returns 201 for creation
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		respBody, _ := readBody(resp)
		return fmt.Errorf("creating namespace %s: status %d: %s", name, resp.StatusCode, string(respBody))
	}
	resp.Body.Close()
	return nil
}

// GetNamespace retrieves an HBase namespace and its properties.
func (c *HBaseClient) GetNamespace(name string) (*HBaseNamespace, error) {
	url := fmt.Sprintf("%s/namespaces/%s", c.endpoint, name)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("getting namespace %s: status %d: %s", name, resp.StatusCode, string(body))
	}

	ns := &HBaseNamespace{Name: name}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &ns.Properties); err != nil {
			// Some HBase versions return the namespace name as a plain string
			ns.Properties = map[string]string{}
		}
	}
	return ns, nil
}

// UpdateNamespace updates the properties of an HBase namespace.
func (c *HBaseClient) UpdateNamespace(name string, properties map[string]string) error {
	url := fmt.Sprintf("%s/namespaces/%s", c.endpoint, name)

	data, err := json.Marshal(properties)
	if err != nil {
		return fmt.Errorf("marshaling properties: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		respBody, _ := readBody(resp)
		return fmt.Errorf("updating namespace %s: status %d: %s", name, resp.StatusCode, string(respBody))
	}
	resp.Body.Close()
	return nil
}

// DeleteNamespace deletes an HBase namespace.
func (c *HBaseClient) DeleteNamespace(name string) error {
	url := fmt.Sprintf("%s/namespaces/%s", c.endpoint, name)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := readBody(resp)
		return fmt.Errorf("deleting namespace %s: status %d: %s", name, resp.StatusCode, string(respBody))
	}
	resp.Body.Close()
	return nil
}
