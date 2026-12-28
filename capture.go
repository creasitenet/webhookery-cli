package main

import (
	"encoding/base64"
	"fmt"
	"time"
)

// Header is one header of a capture, as it was received. The same name can
// appear several times.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Body is the body of a capture, encoded for display.
type Body struct {
	Encoding  string `json:"encoding"`
	Data      string `json:"data"`
	Truncated bool   `json:"truncated"`
	Size      int64  `json:"size"`
	Sha256    string `json:"sha256"`
}

// Bytes gives the body as it was received.
func (b Body) Bytes() ([]byte, error) {
	switch b.Encoding {
	case "utf8":
		return []byte(b.Data), nil
	case "base64":
		return base64.StdEncoding.DecodeString(b.Data)
	default:
		return nil, fmt.Errorf("unknown body encoding %q", b.Encoding)
	}
}

// RequestSummary is a capture in the list, and in the live stream.
type RequestSummary struct {
	ID                string    `json:"id"`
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

// CapturedRequest is the detail of a capture.
type CapturedRequest struct {
	ID                string    `json:"id"`
	ReceivedAt        time.Time `json:"receivedAt"`
	Method            string    `json:"method"`
	Path              string    `json:"path"`
	Query             string    `json:"query"`
	Headers           []Header  `json:"headers"`
	Body              Body      `json:"body"`
	ContentType       string    `json:"contentType"`
	RemoteIP          string    `json:"remoteIp"`
	ResponseStatus    int       `json:"responseStatus"`
	SignatureVerdict  string    `json:"signatureVerdict"`
	SignatureProvider string    `json:"signatureProvider"`
}

// Summary gives the short form of a capture, for the list and the stream.
func (c *CapturedRequest) Summary() RequestSummary {
	return RequestSummary{
		ID:                c.ID,
		ReceivedAt:        c.ReceivedAt,
		Method:            c.Method,
		Path:              c.Path,
		Query:             c.Query,
		BodySize:          c.Body.Size,
		ContentType:       c.ContentType,
		ResponseStatus:    c.ResponseStatus,
		SignatureVerdict:  c.SignatureVerdict,
		SignatureProvider: c.SignatureProvider,
	}
}
