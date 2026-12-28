package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound means the service did not know the endpoint, the capture or
// the destination. It never says more than that.
var ErrNotFound = errors.New("not found")

// Client talks to the service.
type Client struct {
	baseURL string
	viewKey string
	apiKey  string
	http    *http.Client
	stream  *http.Client
}

// NewClient builds a client for a target.
func NewClient(target Target) *Client {
	return &Client{
		baseURL: strings.TrimRight(target.BaseURL, "/"),
		viewKey: target.ViewKey,
		apiKey:  target.APIKey,
		http:    &http.Client{Timeout: 30 * time.Second},
		// The live stream stays open for hours: it cannot carry a timeout.
		stream: &http.Client{},
	}
}

// newRequest builds a request with the credentials of the target.
func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}

	if c.viewKey != "" {
		request.Header.Set("X-View-Key", c.viewKey)
	}

	if c.apiKey != "" {
		request.Header.Set("X-Api-Key", c.apiKey)
	}

	return request, nil
}

// do calls the service and decodes the answer.
func (c *Client) do(ctx context.Context, method, path string, payload any, out any) error {
	var body io.Reader

	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}

		body = bytes.NewReader(encoded)
	}

	request, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return err
	}

	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("%s %s: %s", method, path, describe(response))
	}

	if out == nil {
		return nil
	}

	return json.NewDecoder(response.Body).Decode(out)
}

// describe gives the reason of an error, without the whole body.
func describe(response *http.Response) string {
	body, _ := io.ReadAll(io.LimitReader(response.Body, 512))

	message := strings.TrimSpace(string(body))
	if message == "" {
		return response.Status
	}

	return response.Status + ": " + message
}

// ListRequests gives the captures of an endpoint, the most recent first.
func (c *Client) ListRequests(ctx context.Context, endpoint string, limit int) ([]RequestSummary, error) {
	var response struct {
		Items []RequestSummary `json:"items"`
	}

	path := fmt.Sprintf("/api/endpoints/%s/requests?limit=%d", url.PathEscape(endpoint), limit)

	if err := c.do(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}

	return response.Items, nil
}

// GetRequest gives the detail of a capture.
func (c *Client) GetRequest(ctx context.Context, endpoint, requestID string) (*CapturedRequest, error) {
	var capture CapturedRequest

	path := fmt.Sprintf("/api/endpoints/%s/requests/%s", url.PathEscape(endpoint), url.PathEscape(requestID))

	if err := c.do(ctx, http.MethodGet, path, nil, &capture); err != nil {
		return nil, err
	}

	return &capture, nil
}

// StreamToken asks for a token that opens the live stream. It is short
// lived: a new one is asked for at every reconnection.
func (c *Client) StreamToken(ctx context.Context, endpoint string) (string, error) {
	var response struct {
		Token string `json:"token"`
	}

	path := fmt.Sprintf("/api/endpoints/%s/stream-token", url.PathEscape(endpoint))

	if err := c.do(ctx, http.MethodPost, path, nil, &response); err != nil {
		return "", err
	}

	return response.Token, nil
}

// ReplayResult is what the service answers when it replays a capture.
type ReplayResult struct {
	Status         string `json:"status"`
	ResponseStatus int    `json:"responseStatus"`
	DurationMs     int    `json:"durationMs"`
	Error          string `json:"error"`
}

// Replay asks the service to send a capture again, to a destination it
// knows.
func (c *Client) Replay(ctx context.Context, endpoint, requestID, destinationID string) (*ReplayResult, error) {
	var result ReplayResult

	payload := map[string]string{"destinationId": destinationID}
	path := fmt.Sprintf("/api/endpoints/%s/requests/%s/replay", url.PathEscape(endpoint), url.PathEscape(requestID))

	if err := c.do(ctx, http.MethodPost, path, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
