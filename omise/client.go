package omise

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"omise-poc/config"
)

// Client handles HTTP communication with the Omise API.
type Client struct {
	cfg        config.Config
	httpClient *http.Client
}

func NewClient(cfg config.Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// do performs an authenticated request and decodes the response into dest.
func (c *Client) do(ctx context.Context, method, path string, params url.Values, useVault bool, dest any) error {
	_, err := c.doWithRaw(ctx, method, path, params, useVault, dest)
	return err
}

// doWithRaw performs an authenticated request, decodes into dest, and returns the raw JSON map.
func (c *Client) doWithRaw(ctx context.Context, method, path string, params url.Values, useVault bool, dest any) (map[string]any, error) {
	baseURL := c.cfg.APIBase
	authKey := c.cfg.SecretKey
	if useVault {
		baseURL = c.cfg.VaultBase
		authKey = c.cfg.PublicKey
	}

	fullURL := baseURL + path

	var body io.Reader
	if params != nil {
		body = strings.NewReader(params.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.SetBasicAuth(authKey, "")
	req.Header.Set("Omise-Version", "2019-05-29")
	if params != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	log.Printf("→ %s %s", method, fullURL)
	if params != nil {
		log.Printf("  Body: %s", sanitize(params))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	log.Printf("← %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	log.Printf("  %s", respBody)

	// Check for error response
	var errResp struct {
		Object  string `json:"object"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Object == "error" {
		return nil, &Error{Code: errResp.Code, Message: errResp.Message}
	}

	// Decode raw JSON map
	var raw map[string]any
	json.Unmarshal(respBody, &raw)

	// Decode into typed destination
	if dest != nil {
		if err := json.Unmarshal(respBody, dest); err != nil {
			return nil, fmt.Errorf("decoding response: %w", err)
		}
	}

	return raw, nil
}

// api performs a request against api.omise.co.
func (c *Client) api(ctx context.Context, method, path string, params url.Values, dest any) error {
	return c.do(ctx, method, path, params, false, dest)
}

// apiWithRaw performs a request and also captures the raw response on Charge types.
func (c *Client) apiWithRaw(ctx context.Context, method, path string, params url.Values, dest *Charge) error {
	raw, err := c.doWithRaw(ctx, method, path, params, false, dest)
	if err != nil {
		return err
	}
	dest.Raw = raw
	return nil
}

// sanitize removes sensitive values from params for logging.
func sanitize(params url.Values) string {
	safe := make(url.Values)
	for k, v := range params {
		if strings.Contains(k, "number") || strings.Contains(k, "security_code") {
			safe[k] = []string{"***"}
		} else {
			safe[k] = v
		}
	}
	return safe.Encode()
}
