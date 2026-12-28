package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeService answers the calls of the CLI.
type fakeService struct {
	server       *httptest.Server
	mutex        sync.Mutex
	batches      [][]string
	lastEventIDs []string
	tokens       int
}

// frame builds an event of the live stream.
func frame(id string, payload map[string]any) string {
	encoded, _ := json.Marshal(payload)

	return "id: " + id + "\nevent: request\ndata: " + string(encoded) + "\n\n"
}

// newFakeService starts a service that serves the given batches of events,
// one batch per connection.
func newFakeService(t *testing.T, batches [][]string) *fakeService {
	t.Helper()

	fake := &fakeService{batches: batches}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/endpoints/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/stream-token"):
			fake.mutex.Lock()
			fake.tokens++
			fake.mutex.Unlock()

			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"token":"tok"}`)
		case strings.HasSuffix(r.URL.Path, "/stream"):
			fake.mutex.Lock()
			fake.lastEventIDs = append(fake.lastEventIDs, r.Header.Get("Last-Event-ID"))

			batch := []string{}
			if len(fake.batches) > 0 {
				batch = fake.batches[0]
				fake.batches = fake.batches[1:]
			}
			fake.mutex.Unlock()

			w.Header().Set("Content-Type", "text/event-stream")

			for _, event := range batch {
				io.WriteString(w, event)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	fake.server = httptest.NewServer(mux)
	t.Cleanup(fake.server.Close)

	return fake
}

func TestStreamReadsTheEvents(t *testing.T) {
	fake := newFakeService(t, [][]string{{
		": ping\n\n",
		frame("one", map[string]any{
			"requestId":      "one",
			"method":         "POST",
			"path":           "/hooks",
			"bodySize":       12,
			"bodySize2":      0,
			"verdict":        "verified",
			"provider":       "stripe",
			"responseStatus": 200,
		}),
	}})

	client := NewClient(Target{BaseURL: fake.server.URL, ViewKey: "v"})

	stream, err := client.OpenStream(context.Background(), "ep", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer stream.Close()

	event, err := stream.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if event.RequestID != "one" {
		t.Errorf("request id: got %q", event.RequestID)
	}

	if event.Method != "POST" {
		t.Errorf("method: got %q", event.Method)
	}

	if event.BodySize != 12 {
		t.Errorf("body size: got %d", event.BodySize)
	}

	if event.ResponseStatus != 200 {
		t.Errorf("response status: got %d", event.ResponseStatus)
	}

	if stream.LastEventID() != "one" {
		t.Errorf("last event id: got %q", stream.LastEventID())
	}
}

func TestFollowResumesAfterTheStreamEnds(t *testing.T) {
	fake := newFakeService(t, [][]string{
		{frame("one", map[string]any{"requestId": "one"})},
		{frame("two", map[string]any{"requestId": "two"})},
	})

	client := NewClient(Target{BaseURL: fake.server.URL, ViewKey: "v"})

	seen := []string{}

	err := follow(context.Background(), client, "ep", func(event StreamEvent) error {
		seen = append(seen, event.RequestID)

		if len(seen) == 2 {
			return errStop
		}

		return nil
	})
	if !errors.Is(err, errStop) {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(seen) != 2 || seen[0] != "one" || seen[1] != "two" {
		t.Fatalf("events: got %v", seen)
	}

	fake.mutex.Lock()
	defer fake.mutex.Unlock()

	if len(fake.lastEventIDs) != 2 {
		t.Fatalf("connections: got %d", len(fake.lastEventIDs))
	}

	if fake.lastEventIDs[0] != "" {
		t.Errorf("the first connection must not carry an event id: %q", fake.lastEventIDs[0])
	}

	if fake.lastEventIDs[1] != "one" {
		t.Errorf("the second connection must resume from the last event: %q", fake.lastEventIDs[1])
	}

	if fake.tokens < 2 {
		t.Errorf("a new token must be asked for at every connection: got %d", fake.tokens)
	}
}

func TestOpenStreamRefusesAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream-token") {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"token":"tok"}`)
			return
		}

		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient(Target{BaseURL: server.URL, ViewKey: "v"})

	if _, err := client.OpenStream(context.Background(), "ep", ""); err == nil {
		t.Error("a refused stream must be an error")
	}
}
