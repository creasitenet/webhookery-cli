package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// transportHeaders belong to the connection that carried the capture, not to
// the request itself: they are never sent again.
var transportHeaders = map[string]bool{
	"Connection":          true,
	"Content-Length":      true,
	"Host":                true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"Proxy-Connection":    true,
	"Te":                  true,
	"Trailer":             true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
	"X-Request-Id":        true,
}

// RelayResult is what the local server answered.
type RelayResult struct {
	Status   int
	Duration time.Duration
	Body     string
}

// BuildURL puts the path and the query of the capture on a local address.
func BuildURL(target *url.URL, capture *CapturedRequest) *url.URL {
	result := *target

	path := strings.TrimRight(target.Path, "/")

	if capture.Path != "" {
		if !strings.HasPrefix(capture.Path, "/") {
			path += "/"
		}

		path += capture.Path
	}

	result.Path = path
	result.RawPath = ""

	switch {
	case target.RawQuery == "":
		result.RawQuery = capture.Query
	case capture.Query == "":
		result.RawQuery = target.RawQuery
	default:
		result.RawQuery = target.RawQuery + "&" + capture.Query
	}

	return &result
}

// BuildOutbound turns a capture into a request for a local address. The
// method, the body and the end-to-end headers are kept; the headers of the
// original connection are not.
func BuildOutbound(target *url.URL, capture *CapturedRequest, extra []Header) (*http.Request, error) {
	body, err := capture.Body.Bytes()
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequest(capture.Method, BuildURL(target, capture).String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	for _, header := range capture.Headers {
		if transportHeaders[http.CanonicalHeaderKey(header.Name)] {
			continue
		}

		if strings.EqualFold(header.Name, "Content-Type") {
			continue
		}

		request.Header.Add(header.Name, header.Value)
	}

	for _, header := range extra {
		request.Header.Set(header.Name, header.Value)
	}

	if capture.ContentType != "" {
		request.Header.Set("Content-Type", capture.ContentType)
	}

	return request, nil
}

// Relay sends a capture to a local address. The service never reaches a
// private address: this is the way to reach localhost.
func Relay(
	ctx context.Context,
	client *http.Client,
	target *url.URL,
	capture *CapturedRequest,
	extra []Header) (*RelayResult, error) {
	request, err := BuildOutbound(target, capture, extra)
	if err != nil {
		return nil, err
	}

	started := time.Now()

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	preview, _ := io.ReadAll(io.LimitReader(response.Body, 512))

	return &RelayResult{
		Status:   response.StatusCode,
		Duration: time.Since(started),
		Body:     strings.TrimSpace(string(preview)),
	}, nil
}

// parseHeader reads a header given as "Name: value".
func parseHeader(value string) (Header, error) {
	name, rest, found := strings.Cut(value, ":")
	if !found || strings.TrimSpace(name) == "" {
		return Header{}, fmt.Errorf("the header %q must look like 'Name: value'", value)
	}

	return Header{Name: strings.TrimSpace(name), Value: strings.TrimSpace(rest)}, nil
}

// headerList collects the --header flags, which can be repeated.
type headerList []string

func (h *headerList) String() string {
	return strings.Join(*h, ", ")
}

func (h *headerList) Set(value string) error {
	*h = append(*h, value)
	return nil
}
