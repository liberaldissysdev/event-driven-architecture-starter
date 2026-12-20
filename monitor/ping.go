package monitor

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// pingTimeout is the maximum time a single ping may take. Without a
// timeout (http.DefaultClient has none) a hanging endpoint would block
// the check, and in CheckAll it used to cancel the other checks.
const pingTimeout = 10 * time.Second

// httpClient is used for all pings so every request shares the same
// timeout instead of relying on the process default.
var httpClient = &http.Client{Timeout: pingTimeout}

// PingResponse is the response from the Ping endpoint.
type PingResponse struct {
	Up bool `json:"up"`
}

// Ping pings a specific site and determines whether it's up or down right now.
//
//encore:api public path=/ping/*url
func Ping(ctx context.Context, url string) (*PingResponse, error) {
	if !strings.HasPrefix(url, "http:") && !strings.HasPrefix(url, "https:") {
		url = "https://" + url
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return &PingResponse{Up: false}, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return &PingResponse{Up: false}, nil
	}
	return &PingResponse{Up: true}, nil
}
