// Package client talks to Bazarr's settings API (/api/system/settings).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one Bazarr instance with an API key.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// APIError is returned for any non-2xx response.
type APIError struct {
	Method, Path string
	StatusCode   int
	Body         string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bazarr: %s %s: HTTP %d: %s", e.Method, e.Path, e.StatusCode, e.Body)
}

// New returns a client. baseURL is the Bazarr root URL including any URL
// base, without /api.
func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/") + "/api",
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

// Settings is the decoded body of GET /api/system/settings: section -> key -> value.
type Settings map[string]map[string]any

// GetSettings returns every Bazarr setting.
func (c *Client) GetSettings(ctx context.Context) (Settings, error) {
	data, err := c.do(ctx, http.MethodGet, "/system/settings", nil)
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("decode settings: %w", err)
	}
	out := Settings{}
	for section, msg := range raw {
		var m map[string]any
		dec := json.NewDecoder(bytes.NewReader(msg))
		dec.UseNumber()
		if err := dec.Decode(&m); err != nil {
			continue // not an object section
		}
		out[section] = m
	}
	return out, nil
}

// GetJSON decodes the body of GET /api<path> into out.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	data, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

// PostSettings saves form values. Keys look like settings-<section>-<key>;
// Bazarr only changes the keys it is sent.
func (c *Client) PostSettings(ctx context.Context, form url.Values) error {
	_, err := c.do(ctx, http.MethodPost, "/system/settings", form)
	return err
}

func (c *Client) do(ctx context.Context, method, path string, form url.Values) ([]byte, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-KEY", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &APIError{Method: method, Path: path, StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(data))}
	}
	return data, nil
}
