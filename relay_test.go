package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// sampleCapture is a capture as the service returns it.
func sampleCapture() *CapturedRequest {
	return &CapturedRequest{
		ID:          "req-1",
		Method:      "POST",
		Path:        "/hooks/stripe",
		Query:       "v=1",
		ContentType: "application/json",
		Headers: []Header{
			{Name: "Content-Type", Value: "application/json"},
			{Name: "Host", Value: "app.example"},
			{Name: "Content-Length", Value: "29"},
			{Name: "Stripe-Signature", Value: "t=1,v1=abc"},
			{Name: "X-Custom", Value: "kept"},
		},
		Body: Body{Encoding: "utf8", Data: `{"event":"order.paid"}`, Size: 21},
	}
}

func TestBuildURLKeepsThePathAndTheQuery(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:3000/base")
	if err != nil {
		t.Fatal(err)
	}

	built := BuildURL(target, sampleCapture())

	if built.Path != "/base/hooks/stripe" {
		t.Errorf("path: got %q", built.Path)
	}

	if built.RawQuery != "v=1" {
		t.Errorf("query: got %q", built.RawQuery)
	}
}

func TestBuildURLMergesTheQueries(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:3000/?local=1")
	if err != nil {
		t.Fatal(err)
	}

	built := BuildURL(target, sampleCapture())

	if built.RawQuery != "local=1&v=1" {
		t.Errorf("query: got %q", built.RawQuery)
	}
}

func TestBuildOutboundDropsTheHeadersOfTheConnection(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:3000")
	if err != nil {
		t.Fatal(err)
	}

	request, err := BuildOutbound(target, sampleCapture(), []Header{{Name: "X-Extra", Value: "yes"}})
	if err != nil {
		t.Fatal(err)
	}

	if request.Header.Get("Host") != "" {
		t.Error("the host of the original connection must not be sent")
	}

	if request.Header.Get("Content-Length") != "" {
		t.Error("the length of the original connection must not be sent")
	}

	if request.Header.Get("Stripe-Signature") != "t=1,v1=abc" {
		t.Error("the signature of the capture must be kept")
	}

	if request.Header.Get("X-Custom") != "kept" {
		t.Error("the headers of the capture must be kept")
	}

	if request.Header.Get("X-Extra") != "yes" {
		t.Error("the headers of the command line must be added")
	}

	if request.Header.Get("Content-Type") != "application/json" {
		t.Error("the content type of the capture must be kept")
	}
}

func TestBuildOutboundKeepsTheBody(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:3000")
	if err != nil {
		t.Fatal(err)
	}

	request, err := BuildOutbound(target, sampleCapture(), nil)
	if err != nil {
		t.Fatal(err)
	}

	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}

	if string(body) != `{"event":"order.paid"}` {
		t.Errorf("body: got %q", string(body))
	}
}

func TestRelaySendsTheCaptureToTheLocalServer(t *testing.T) {
	var received *http.Request
	var body []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
		io.WriteString(w, "ok")
	}))
	defer server.Close()

	target, err := url.Parse(server.URL + "/webhooks")
	if err != nil {
		t.Fatal(err)
	}

	result, err := Relay(context.Background(), server.Client(), target, sampleCapture(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != http.StatusAccepted {
		t.Errorf("status: got %d", result.Status)
	}

	if received.Method != "POST" {
		t.Errorf("method: got %q", received.Method)
	}

	if received.URL.Path != "/webhooks/hooks/stripe" {
		t.Errorf("path: got %q", received.URL.Path)
	}

	if received.URL.RawQuery != "v=1" {
		t.Errorf("query: got %q", received.URL.RawQuery)
	}

	if string(body) != `{"event":"order.paid"}` {
		t.Errorf("body: got %q", string(body))
	}

	if result.Duration <= 0 {
		t.Error("the duration must be measured")
	}
}

func TestRelayAnswersAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	result, err := Relay(context.Background(), server.Client(), target, sampleCapture(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != http.StatusInternalServerError {
		t.Errorf("status: got %d", result.Status)
	}
}

func TestParseHeader(t *testing.T) {
	header, err := parseHeader("X-Token: abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if header.Name != "X-Token" || header.Value != "abc" {
		t.Errorf("header: got %+v", header)
	}

	if _, err := parseHeader("broken"); err == nil {
		t.Error("a header without a colon must be refused")
	}
}

func TestRelaySurvivesAnUnreachableServer(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}

	client := &http.Client{Timeout: 2 * time.Second}

	if _, err := Relay(context.Background(), client, target, sampleCapture(), nil); err == nil {
		t.Error("an unreachable server must be an error")
	}
}

func TestBodyDecoding(t *testing.T) {
	text := Body{Encoding: "utf8", Data: "hello"}
	if bytes, err := text.Bytes(); err != nil || string(bytes) != "hello" {
		t.Errorf("utf8 body: %q, %v", string(bytes), err)
	}

	binary := Body{Encoding: "base64", Data: "aGVsbG8="}
	if bytes, err := binary.Bytes(); err != nil || string(bytes) != "hello" {
		t.Errorf("base64 body: %q, %v", string(bytes), err)
	}

	unknown := Body{Encoding: "rot13"}
	if _, err := unknown.Bytes(); err == nil {
		t.Error("an unknown encoding must be an error")
	}
}

func TestParseHeaders(t *testing.T) {
	headers, err := parseHeaders([]string{"X-A: 1", "X-B: 2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(headers) != 2 {
		t.Fatalf("headers: got %d", len(headers))
	}

	if !strings.EqualFold(headers[1].Name, "X-B") {
		t.Errorf("header: got %+v", headers[1])
	}
}
