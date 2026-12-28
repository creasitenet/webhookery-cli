package main

import (
	"strings"
	"testing"
)

func TestVersionString(t *testing.T) {
	line := versionString()

	if !strings.HasPrefix(line, "webhookery ") {
		t.Errorf("version line: got %q", line)
	}

	if !strings.Contains(line, version) {
		t.Errorf("version line %q does not carry the version", line)
	}
}
