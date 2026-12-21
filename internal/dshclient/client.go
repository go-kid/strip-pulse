// Package dshclient talks to the local Strip Pulse DSH bridge.
//
// The bridge is a DSH bundle listening on 127.0.0.1:47320. Its /active endpoint
// lists Sessions that are running or finished within a short recent window;
// /open queues a session-selection request for the DSH Web client.
package dshclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultBaseURL is where the DSH Strip Pulse bridge listens by default.
const DefaultBaseURL = "http://127.0.0.1:47320"

// Session is the display-sized part of a bridge session row.
type Session struct {
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
	State     string `json:"state"`
}

type activeResponse struct {
	OK       bool      `json:"ok"`
	Sessions []Session `json:"sessions"`
}

// VoiceWake is the live DSH voice-wake presentation state.
// Level is a normalized microphone RMS in [0,1]; State is idle, listening or awake.
type VoiceWake struct {
	State      string  `json:"state"`
	Level      float64 `json:"level"`
	AwakeUntil int64   `json:"awakeUntil"`
	UpdatedAt  int64   `json:"updatedAt"`
}

type voiceWakeResponse struct {
	OK        bool       `json:"ok"`
	VoiceWake *VoiceWake `json:"voiceWake"`
}

// Client is a small authenticated HTTP client for the DSH bridge.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// DefaultTokenFile is the shared token path written/generated for the DSH
// bridge plugin. DSH_HOME wins when it is set; otherwise ~/.dsh is used.
func DefaultTokenFile() string {
	if home := os.Getenv("DSH_HOME"); home != "" {
		return filepath.Join(home, "strip-pulse-bridge.token")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".dsh", "strip-pulse-bridge.token")
}

// New reads the bridge token and creates a client. tokenFile may be empty to
// use DefaultTokenFile. The token never leaves the process except as a bearer
// header to the loopback bridge.
func New(baseURL, tokenFile string) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("DSH bridge URL is empty")
	}
	if tokenFile == "" {
		tokenFile = DefaultTokenFile()
	}
	if tokenFile == "" {
		return nil, fmt.Errorf("cannot determine the DSH bridge token path")
	}
	tokenBytes, err := os.ReadFile(tokenFile)
	if err != nil {
		return nil, fmt.Errorf("read DSH bridge token %q: %w", tokenFile, err)
	}
	token := strings.TrimSpace(string(tokenBytes))
	if token == "" {
		return nil, fmt.Errorf("DSH bridge token file %q is empty", tokenFile)
	}
	return &Client{baseURL: baseURL, token: token, http: &http.Client{Timeout: 2 * time.Second}}, nil
}

// Active returns the bridge's running and recently finished Sessions. The
// bridge sorts running Sessions first; this method preserves that order.
func (c *Client) Active(ctx context.Context) ([]Session, error) {
	response, err := c.do(ctx, http.MethodGet, "/active", nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, responseError(response)
	}
	var payload activeResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode DSH /active response: %w", err)
	}
	if !payload.OK {
		return nil, fmt.Errorf("DSH bridge /active returned ok=false")
	}
	return payload.Sessions, nil
}

// VoiceWake reads the bridge's current DSH voice-wake state (nil when idle).
// This endpoint is intentionally tiny and is polled quickly only for the
// optional voice visualisation; it does not query the Session list.
func (c *Client) VoiceWake(ctx context.Context) (*VoiceWake, error) {
	response, err := c.do(ctx, http.MethodGet, "/voice-wake", nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, responseError(response)
	}
	var payload voiceWakeResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode DSH /voice-wake response: %w", err)
	}
	if !payload.OK {
		return nil, fmt.Errorf("DSH bridge /voice-wake returned ok=false")
	}
	return payload.VoiceWake, nil
}

// RequestOpen queues a request for the DSH Client half to select sessionID.
func (c *Client) RequestOpen(ctx context.Context, sessionID string) error {
	body, err := json.Marshal(struct {
		SessionID string `json:"sessionId"`
	}{SessionID: sessionID})
	if err != nil {
		return err
	}
	response, err := c.do(ctx, http.MethodPost, "/open", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		return responseError(response)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("DSH bridge %s %s: %w", method, path, err)
	}
	return resp, nil
}

func responseError(response *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	return fmt.Errorf("DSH bridge returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(data)))
}
