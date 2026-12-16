package app

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	if err := Run(&buf); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}
	if got, want := buf.String(), "nz-audio-envoy: started\n"; got != want {
		t.Errorf("Run output = %q, want %q", got, want)
	}
}
