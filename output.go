package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// printSummary writes one capture to the output.
func printSummary(summary RequestSummary, asJSON bool) {
	if asJSON {
		encoded, err := json.Marshal(summary)
		if err == nil {
			fmt.Println(string(encoded))
		}

		return
	}

	verdict := summary.SignatureVerdict
	if summary.SignatureProvider != "" {
		verdict = summary.SignatureProvider + "/" + verdict
	}

	fmt.Printf("%s  %-7s %-40s %8d B  %3d  %s\n",
		summary.ReceivedAt.Local().Format("2006-01-02 15:04:05"),
		summary.Method,
		summary.Path,
		summary.BodySize,
		summary.ResponseStatus,
		verdict)
}

// printRelay writes the answer of the local server.
func printRelay(capture *CapturedRequest, target *url.URL, result *RelayResult, asJSON bool) {
	if asJSON {
		encoded, err := json.Marshal(struct {
			RequestID  string `json:"requestId"`
			Method     string `json:"method"`
			URL        string `json:"url"`
			Status     int    `json:"status"`
			DurationMs int64  `json:"durationMs"`
		}{
			RequestID:  capture.ID,
			Method:     capture.Method,
			URL:        target.String(),
			Status:     result.Status,
			DurationMs: result.Duration.Milliseconds(),
		})

		if err == nil {
			fmt.Println(string(encoded))
		}

		return
	}

	fmt.Printf("-> %s %s  %d  %d ms\n",
		capture.Method,
		BuildURL(target, capture),
		result.Status,
		result.Duration.Milliseconds())
}

// printReplay writes the answer of the service when it replays a capture.
func printReplay(result *ReplayResult, asJSON bool) {
	if asJSON {
		encoded, err := json.Marshal(result)
		if err == nil {
			fmt.Println(string(encoded))
		}

		return
	}

	fmt.Printf("%s  %d  %d ms\n", result.Status, result.ResponseStatus, result.DurationMs)

	if result.Error != "" {
		fmt.Fprintln(os.Stderr, "webhookery: "+result.Error)
	}
}

// warn writes a line that is not part of the output.
func warn(message string) {
	fmt.Fprintln(os.Stderr, "webhookery: "+strings.TrimSpace(message))
}
