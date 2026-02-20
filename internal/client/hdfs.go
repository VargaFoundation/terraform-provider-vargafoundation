package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// HDFSClient interacts with the WebHDFS REST API.
type HDFSClient struct {
	endpoint   string
	username   string
	httpClient *http.Client
}

// HDFSFileStatus represents the status of an HDFS file or directory.
type HDFSFileStatus struct {
	Path       string `json:"pathSuffix"`
	Type       string `json:"type"`
	Owner      string `json:"owner"`
	Group      string `json:"group"`
	Permission string `json:"permission"`
}

type fileStatusResponse struct {
	FileStatus HDFSFileStatus `json:"FileStatus"`
}

type fileStatusWrapper struct {
	FileStatus fileStatusResponse `json:"FileStatuses,omitempty"`
	Status     fileStatusResponse `json:",omitempty"`
}

// NewHDFSClient creates a new WebHDFS client.
func NewHDFSClient(endpoint, username string, httpClient *http.Client) *HDFSClient {
	return &HDFSClient{
		endpoint:   strings.TrimRight(endpoint, "/"),
		username:   username,
		httpClient: httpClient,
	}
}

func (c *HDFSClient) url(path, op string, params ...string) string {
	u := fmt.Sprintf("%s/webhdfs/v1%s?op=%s&user.name=%s", c.endpoint, path, op, c.username)
	for i := 0; i < len(params)-1; i += 2 {
		if params[i+1] != "" {
			u += fmt.Sprintf("&%s=%s", params[i], params[i+1])
		}
	}
	return u
}

// CreateDirectory creates a directory in HDFS with the given permission.
func (c *HDFSClient) CreateDirectory(path, permission string) error {
	u := c.url(path, "MKDIRS", "permission", permission)
	req, err := http.NewRequest(http.MethodPut, u, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	body, err := checkResponse(resp, http.StatusOK)
	if err != nil {
		return fmt.Errorf("creating directory %s: %w", path, err)
	}

	var result map[string]bool
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parsing response: %w", err)
	}
	if !result["boolean"] {
		return fmt.Errorf("failed to create directory %s", path)
	}
	return nil
}

// GetFileStatus returns the status of a file or directory.
func (c *HDFSClient) GetFileStatus(path string) (*HDFSFileStatus, error) {
	u := c.url(path, "GETFILESTATUS")
	resp, err := c.httpClient.Get(u)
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

	var wrapper struct {
		FileStatus HDFSFileStatus `json:"FileStatus"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	wrapper.FileStatus.Path = path
	return &wrapper.FileStatus, nil
}

// SetOwner sets the owner and group of a path.
func (c *HDFSClient) SetOwner(path, owner, group string) error {
	u := c.url(path, "SETOWNER", "owner", owner, "group", group)
	req, err := http.NewRequest(http.MethodPut, u, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	_, err = checkResponse(resp, http.StatusOK)
	return err
}

// SetPermission sets the permission of a path.
func (c *HDFSClient) SetPermission(path, permission string) error {
	u := c.url(path, "SETPERMISSION", "permission", permission)
	req, err := http.NewRequest(http.MethodPut, u, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	_, err = checkResponse(resp, http.StatusOK)
	return err
}

// Delete removes a file or directory from HDFS.
func (c *HDFSClient) Delete(path string, recursive bool) error {
	rec := "false"
	if recursive {
		rec = "true"
	}
	u := c.url(path, "DELETE", "recursive", rec)
	req, err := http.NewRequest(http.MethodDelete, u, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	_, err = checkResponse(resp, http.StatusOK)
	return err
}
