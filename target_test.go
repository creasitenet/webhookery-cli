package main

import "testing"

func TestParseBinURL(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		baseURL  string
		endpoint string
		viewKey  string
	}{
		{
			name:     "the page of a bin carries the view key",
			raw:      "https://webhookery.com/e/01a28d97#v_key.h_token",
			baseURL:  "https://webhookery.com",
			endpoint: "01a28d97",
			viewKey:  "v_key",
		},
		{
			name:     "a path without a fragment has no view key",
			raw:      "https://app.example/e/01a28d97",
			baseURL:  "https://app.example",
			endpoint: "01a28d97",
			viewKey:  "",
		},
		{
			name:     "a bare identifier is read as an endpoint",
			raw:      "http://127.0.0.1:5080/01a28d97",
			baseURL:  "http://127.0.0.1:5080",
			endpoint: "01a28d97",
			viewKey:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := ParseBinURL(test.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if parsed.BaseURL != test.baseURL {
				t.Errorf("base URL: got %q, want %q", parsed.BaseURL, test.baseURL)
			}

			if parsed.Endpoint != test.endpoint {
				t.Errorf("endpoint: got %q, want %q", parsed.Endpoint, test.endpoint)
			}

			if parsed.ViewKey != test.viewKey {
				t.Errorf("view key: got %q, want %q", parsed.ViewKey, test.viewKey)
			}
		})
	}
}

func TestParseBinURLNeedsAnAbsoluteURL(t *testing.T) {
	if _, err := ParseBinURL("/e/01a28d97"); err == nil {
		t.Fatal("a relative URL must be refused")
	}
}

func TestResolveNeedsAnEndpoint(t *testing.T) {
	flags := &CommonFlags{ViewKey: "v"}

	if _, err := flags.resolve(); err == nil {
		t.Fatal("an endpoint is required")
	}
}

func TestResolveNeedsACredential(t *testing.T) {
	flags := &CommonFlags{Endpoint: "01a28d97"}

	if _, err := flags.resolve(); err == nil {
		t.Fatal("a credential is required")
	}
}

func TestResolveReadsTheURL(t *testing.T) {
	flags := &CommonFlags{URL: "https://webhookery.com/e/01a28d97#v_key.h_token"}

	target, err := flags.resolve()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if target.Endpoint != "01a28d97" {
		t.Errorf("endpoint: got %q", target.Endpoint)
	}

	if target.ViewKey != "v_key" {
		t.Errorf("view key: got %q", target.ViewKey)
	}

	if target.BaseURL != "https://webhookery.com" {
		t.Errorf("base URL: got %q", target.BaseURL)
	}
}

func TestResolveUsesThePublicServiceByDefault(t *testing.T) {
	flags := &CommonFlags{Endpoint: "01a28d97", ViewKey: "v"}

	target, err := flags.resolve()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if target.BaseURL != defaultBaseURL {
		t.Errorf("base URL: got %q, want %q", target.BaseURL, defaultBaseURL)
	}
}
