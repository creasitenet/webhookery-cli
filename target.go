package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// defaultBaseURL is the public service. A local stack is reached with
// --base-url or WEBHOOKERY_BASE_URL.
const defaultBaseURL = "https://webhookery.com"

// CommonFlags are the flags every command shares: where the captures are
// read from, and how they are printed.
type CommonFlags struct {
	URL      string
	Endpoint string
	ViewKey  string
	APIKey   string
	BaseURL  string
	JSON     bool
}

func (f *CommonFlags) add(fs *flag.FlagSet) {
	fs.StringVar(&f.URL, "url", "", "inspection URL of the bin")
	fs.StringVar(&f.Endpoint, "endpoint", "", "id of the endpoint to read")
	fs.StringVar(&f.ViewKey, "view-key", "", "view key of the bin")
	fs.StringVar(&f.APIKey, "api-key", "", "API key (wk_...)")
	fs.StringVar(&f.BaseURL, "base-url", "", "address of the service")
	fs.BoolVar(&f.JSON, "json", false, "print the captures as JSON lines")
}

// Target is the bin the CLI reads: the address of the service, the endpoint,
// and the credential that opens it.
type Target struct {
	BaseURL  string
	Endpoint string
	ViewKey  string
	APIKey   string
}

// BinURL is what the page of a bin gives: the address of the service, the id
// of the endpoint, and the view key, which sits in the fragment and never
// reaches the server.
type BinURL struct {
	BaseURL  string
	Endpoint string
	ViewKey  string
}

// ParseBinURL reads the inspection URL of a bin.
func ParseBinURL(raw string) (BinURL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return BinURL{}, fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return BinURL{}, errors.New("the URL must be absolute, for example https://webhookery.com/e/<id>")
	}

	result := BinURL{BaseURL: parsed.Scheme + "://" + parsed.Host}

	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	for i, part := range parts {
		if part == "e" && i+1 < len(parts) {
			result.Endpoint = parts[i+1]
			break
		}
	}

	if result.Endpoint == "" && len(parts) == 1 && parts[0] != "" {
		result.Endpoint = parts[0]
	}

	// The fragment carries the view key and the ingestion token, separated
	// by a dot. Only the key is of any use here.
	if parsed.Fragment != "" {
		key, _, _ := strings.Cut(parsed.Fragment, ".")
		result.ViewKey = key
	}

	return result, nil
}

// resolve turns the flags and the environment into a target.
func (f *CommonFlags) resolve() (Target, error) {
	target := Target{
		BaseURL: firstNonEmpty(f.BaseURL, os.Getenv("WEBHOOKERY_BASE_URL"), defaultBaseURL),
		APIKey:  firstNonEmpty(f.APIKey, os.Getenv("WEBHOOKERY_API_KEY")),
		ViewKey: firstNonEmpty(f.ViewKey, os.Getenv("WEBHOOKERY_VIEW_KEY")),
	}

	if raw := firstNonEmpty(f.URL, os.Getenv("WEBHOOKERY_URL")); raw != "" {
		parsed, err := ParseBinURL(raw)
		if err != nil {
			return Target{}, err
		}

		target.BaseURL = parsed.BaseURL
		target.Endpoint = parsed.Endpoint

		if parsed.ViewKey != "" {
			target.ViewKey = parsed.ViewKey
		}
	}

	if f.Endpoint != "" {
		target.Endpoint = f.Endpoint
	}

	if target.Endpoint == "" {
		return Target{}, errors.New("no endpoint to read: give --url or --endpoint")
	}

	if target.ViewKey == "" && target.APIKey == "" {
		return Target{}, errors.New("no credential: give --url with the view key, --view-key or --api-key")
	}

	return target, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}
