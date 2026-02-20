package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// RangerClient interacts with the Apache Ranger REST API.
type RangerClient struct {
	endpoint   string
	username   string
	password   string
	httpClient *http.Client
}

// RangerPolicy represents an Apache Ranger policy.
type RangerPolicy struct {
	ID          int64              `json:"id,omitempty"`
	Name        string             `json:"name"`
	Service     string             `json:"service"`
	Description string             `json:"description,omitempty"`
	IsEnabled   bool               `json:"isEnabled"`
	IsAuditEnabled bool            `json:"isAuditEnabled"`
	Resources   map[string]RangerPolicyResource `json:"resources"`
	PolicyItems []RangerPolicyItem `json:"policyItems"`
}

// RangerPolicyResource represents a resource in a Ranger policy.
type RangerPolicyResource struct {
	Values      []string `json:"values"`
	IsExcludes  bool     `json:"isExcludes"`
	IsRecursive bool     `json:"isRecursive"`
}

// RangerPolicyItem represents an access policy item.
type RangerPolicyItem struct {
	Users      []string            `json:"users,omitempty"`
	Groups     []string            `json:"groups,omitempty"`
	Accesses   []RangerPolicyAccess `json:"accesses"`
	DelegateAdmin bool             `json:"delegateAdmin"`
}

// RangerPolicyAccess represents a single access type.
type RangerPolicyAccess struct {
	Type      string `json:"type"`
	IsAllowed bool   `json:"isAllowed"`
}

// NewRangerClient creates a new Ranger REST API client.
func NewRangerClient(endpoint, username, password string, httpClient *http.Client) *RangerClient {
	return &RangerClient{
		endpoint:   strings.TrimRight(endpoint, "/"),
		username:   username,
		password:   password,
		httpClient: httpClient,
	}
}

func (c *RangerClient) doRequest(method, url string, body interface{}) (*http.Response, error) {
	var reqBody *bytes.Buffer
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		reqBody = bytes.NewBuffer(data)
	} else {
		reqBody = &bytes.Buffer{}
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.username, c.password)

	return c.httpClient.Do(req)
}

// CreatePolicy creates a new Ranger policy.
func (c *RangerClient) CreatePolicy(policy *RangerPolicy) (*RangerPolicy, error) {
	url := fmt.Sprintf("%s/service/public/v2/api/policy", c.endpoint)
	resp, err := c.doRequest(http.MethodPost, url, policy)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	body, err := checkResponse(resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("creating policy: %w", err)
	}

	var created RangerPolicy
	if err := json.Unmarshal(body, &created); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &created, nil
}

// GetPolicy retrieves a Ranger policy by ID.
func (c *RangerClient) GetPolicy(id int64) (*RangerPolicy, error) {
	url := fmt.Sprintf("%s/service/public/v2/api/policy/%d", c.endpoint, id)
	resp, err := c.doRequest(http.MethodGet, url, nil)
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
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var policy RangerPolicy
	if err := json.Unmarshal(body, &policy); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &policy, nil
}

// UpdatePolicy updates an existing Ranger policy.
func (c *RangerClient) UpdatePolicy(id int64, policy *RangerPolicy) (*RangerPolicy, error) {
	url := fmt.Sprintf("%s/service/public/v2/api/policy/%d", c.endpoint, id)
	resp, err := c.doRequest(http.MethodPut, url, policy)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	body, err := checkResponse(resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("updating policy %d: %w", id, err)
	}

	var updated RangerPolicy
	if err := json.Unmarshal(body, &updated); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &updated, nil
}

// DeletePolicy deletes a Ranger policy by ID.
func (c *RangerClient) DeletePolicy(id int64) error {
	url := fmt.Sprintf("%s/service/public/v2/api/policy/%d", c.endpoint, id)
	resp, err := c.doRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := readBody(resp)
		return fmt.Errorf("deleting policy %d: status %d: %s", id, resp.StatusCode, string(body))
	}
	resp.Body.Close()
	return nil
}
