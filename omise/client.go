package omise

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultAPIBase    = "https://api.omise.co"
	DefaultVaultBase  = "https://vault.omise.co"
	DefaultAPIVersion = "2019-05-29"
	DefaultTimeout    = 30 * time.Second
)

// ClientConfig holds configuration for the Omise client.
type ClientConfig struct {
	PublicKey string
	SecretKey string
	APIBase   string // Defaults to https://api.omise.co
	VaultBase string // Defaults to https://vault.omise.co
	Version   string // API version header. Defaults to 2019-05-29

	HTTPClient *http.Client // Optional custom HTTP client
	Logger     *slog.Logger // Optional structured logger (nil = no logging)
}

// Client handles HTTP communication with the Omise API.
type Client struct {
	publicKey  string
	secretKey  string
	apiBase    string
	vaultBase  string
	version    string
	httpClient *http.Client
	logger     *slog.Logger
}

// NewClient creates a new Omise API client.
func NewClient(cfg ClientConfig) *Client {
	c := &Client{
		publicKey:  cfg.PublicKey,
		secretKey:  cfg.SecretKey,
		apiBase:    cfg.APIBase,
		vaultBase:  cfg.VaultBase,
		version:    cfg.Version,
		httpClient: cfg.HTTPClient,
		logger:     cfg.Logger,
	}

	if c.apiBase == "" {
		c.apiBase = DefaultAPIBase
	}
	if c.vaultBase == "" {
		c.vaultBase = DefaultVaultBase
	}
	if c.version == "" {
		c.version = DefaultAPIVersion
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: DefaultTimeout}
	}

	return c
}

// do performs an authenticated request and decodes the response into dest.
func (c *Client) do(ctx context.Context, method, path string, params url.Values, useVault bool, dest any) error {
	baseURL := c.apiBase
	authKey := c.secretKey
	if useVault {
		baseURL = c.vaultBase
		authKey = c.publicKey
	}

	fullURL := baseURL + path

	var body io.Reader
	if params != nil {
		body = strings.NewReader(params.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return fmt.Errorf("omise: creating request: %w", err)
	}

	req.SetBasicAuth(authKey, "")
	req.Header.Set("Omise-Version", c.version)
	if params != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	c.log("request", slog.String("method", method), slog.String("url", fullURL))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("omise: executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("omise: reading response: %w", err)
	}

	c.log("response", slog.Int("status", resp.StatusCode), slog.String("body", string(respBody)))

	// Check for error response
	var errResp struct {
		Object  string `json:"object"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Object == "error" {
		return &Error{
			StatusCode: resp.StatusCode,
			Code:       errResp.Code,
			Message:    errResp.Message,
		}
	}

	// Decode into typed destination
	if dest != nil {
		if err := json.Unmarshal(respBody, dest); err != nil {
			return fmt.Errorf("omise: decoding response: %w", err)
		}
	}

	return nil
}

// api performs a request against api.omise.co.
func (c *Client) api(ctx context.Context, method, path string, params url.Values, dest any) error {
	return c.do(ctx, method, path, params, false, dest)
}

// log emits a structured log message if a logger is configured.
func (c *Client) log(msg string, attrs ...slog.Attr) {
	if c.logger == nil {
		return
	}
	args := make([]any, len(attrs))
	for i, a := range attrs {
		args[i] = a
	}
	c.logger.Debug(msg, args...)
}
