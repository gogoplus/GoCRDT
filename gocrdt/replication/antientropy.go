package replication

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gogoplus/gocrdt/store"
)

type Client struct {
	httpClient *http.Client
	timeout    time.Duration
}

func NewClient(timeout time.Duration, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	return &Client{httpClient: httpClient, timeout: timeout}
}

// PushDeltas will POST our local deltas (entries) to peer `/replicate/push?s=<since>&limit=<n>`
// Returns peer's deltas (the peer's response body).
func (c *Client) PushDeltas(ctx context.Context, peerBaseURL string, since uint64, limit int, entries []store.WALEntry) ([]store.WALEntry, error) {
	reqURL := fmt.Sprintf("%s/replicate/push?s=%d&limit=%d", peerBaseURL, since, limit)
	body, _ := json.Marshal(entries)
	req, err := http.NewRequestWithContext(ctx, "POST", reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("peer error: %s %s", resp.Status, string(b))
	}
	var peerEntries []store.WALEntry
	if err := json.NewDecoder(resp.Body).Decode(&peerEntries); err != nil {
		return nil, err
	}
	return peerEntries, nil
}
