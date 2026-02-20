package client

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config holds the configuration for connecting to Hadoop services.
type Config struct {
	HDFSEndpoint   string
	RangerEndpoint string
	HBaseEndpoint  string
	Username       string
	Password       string
}

// Client wraps HTTP clients for all Hadoop services.
type Client struct {
	HDFS   *HDFSClient
	Ranger *RangerClient
	HBase  *HBaseClient
}

// NewClient creates a new client with sub-clients for each service.
func NewClient(cfg Config) *Client {
	httpClient := &http.Client{Timeout: 30 * time.Second}

	return &Client{
		HDFS:   NewHDFSClient(cfg.HDFSEndpoint, cfg.Username, httpClient),
		Ranger: NewRangerClient(cfg.RangerEndpoint, cfg.Username, cfg.Password, httpClient),
		HBase:  NewHBaseClient(cfg.HBaseEndpoint, httpClient),
	}
}

func readBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func checkResponse(resp *http.Response, expectedStatus int) ([]byte, error) {
	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if resp.StatusCode != expectedStatus {
		return body, fmt.Errorf("unexpected status %d (expected %d): %s", resp.StatusCode, expectedStatus, string(body))
	}
	return body, nil
}
