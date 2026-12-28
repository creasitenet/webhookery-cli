package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// StreamEvent is one capture, as the live stream sends it.
type StreamEvent struct {
	RequestID         string    `json:"requestId"`
	ReceivedAt        time.Time `json:"receivedAt"`
	Method            string    `json:"method"`
	Path              string    `json:"path"`
	Query             string    `json:"query"`
	BodySize          int64     `json:"bodySize"`
	ContentType       string    `json:"contentType"`
	ResponseStatus    int       `json:"responseStatus"`
	SignatureVerdict  string    `json:"signatureVerdict"`
	SignatureProvider string    `json:"signatureProvider"`
}

// Summary gives the short form of the event.
func (e StreamEvent) Summary() RequestSummary {
	return RequestSummary{
		ID:                e.RequestID,
		ReceivedAt:        e.ReceivedAt,
		Method:            e.Method,
		Path:              e.Path,
		Query:             e.Query,
		BodySize:          e.BodySize,
		ContentType:       e.ContentType,
		ResponseStatus:    e.ResponseStatus,
		SignatureVerdict:  e.SignatureVerdict,
		SignatureProvider: e.SignatureProvider,
	}
}

// Stream is the live stream of the captures of an endpoint.
type Stream struct {
	response *http.Response
	reader   *bufio.Reader
	lastID   string
}

// OpenStream opens the live stream of an endpoint.
func (c *Client) OpenStream(ctx context.Context, endpoint, lastEventID string) (*Stream, error) {
	token, err := c.StreamToken(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("/api/endpoints/%s/stream?t=%s", url.PathEscape(endpoint), url.QueryEscape(token))

	request, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", "text/event-stream")

	if lastEventID != "" {
		request.Header.Set("Last-Event-ID", lastEventID)
	}

	response, err := c.stream.Do(request)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		return nil, fmt.Errorf("the stream answered %s", response.Status)
	}

	return &Stream{response: response, reader: bufio.NewReader(response.Body)}, nil
}

// Next gives the next capture. io.EOF ends the stream.
func (s *Stream) Next() (StreamEvent, error) {
	var data strings.Builder

	for {
		line, err := s.reader.ReadString('\n')
		if err != nil {
			return StreamEvent{}, err
		}

		line = strings.TrimRight(line, "\r\n")

		if line == "" {
			if data.Len() == 0 {
				continue
			}

			var event StreamEvent
			if err := json.Unmarshal([]byte(data.String()), &event); err != nil {
				data.Reset()
				continue
			}

			data.Reset()
			return event, nil
		}

		// A comment is a heartbeat: it carries nothing.
		if strings.HasPrefix(line, ":") {
			continue
		}

		field, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		value = strings.TrimPrefix(value, " ")

		switch field {
		case "id":
			s.lastID = value
		case "data":
			data.WriteString(value)
		}
	}
}

// Close ends the stream.
func (s *Stream) Close() error {
	return s.response.Body.Close()
}

// LastEventID is the id of the last capture seen, to resume the stream.
func (s *Stream) LastEventID() string {
	return s.lastID
}

// follow reads the live stream and calls onEvent for every capture. The
// stream is opened again when the service closes it, from the last event
// seen, so that nothing is missed.
func follow(ctx context.Context, client *Client, endpoint string, onEvent func(StreamEvent) error) error {
	lastID := ""
	failures := 0

	for {
		stream, err := client.OpenStream(ctx, endpoint, lastID)
		if err != nil {
			failures++

			if failures > 5 {
				return err
			}

			if err := sleep(ctx, time.Duration(failures)*time.Second); err != nil {
				return err
			}

			continue
		}

		failures = 0

		for {
			event, err := stream.Next()
			if err != nil {
				stream.Close()

				if ctx.Err() != nil {
					return ctx.Err()
				}

				break
			}

			lastID = event.RequestID

			if err := onEvent(event); err != nil {
				stream.Close()
				return err
			}
		}

		if err := sleep(ctx, time.Second); err != nil {
			return err
		}
	}
}

// sleep waits, unless the command is interrupted.
func sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
