package slots

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDumpCampaignLargeBodyFlushes guards against the buffer-not-flushed
// regression: a body larger than bufio's default 4KiB buffer must be fully
// persisted, otherwise the file would be truncated ("不完整").
func TestDumpCampaignLargeBodyFlushes(t *testing.T) {
	body := strings.Repeat("slot=a counter=12\n", 512) // ~8.5KiB > 4096
	path := filepath.Join(t.TempDir(), "campaign.txt")
	if err := DumpCampaign(path, body); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != body {
		t.Fatalf("body truncated: got %d want %d bytes", len(b), len(body))
	}
}

// TestDumpCampaignCreatesNestedDir verifies MkdirAll runs so a dump into a
// not-yet-existing nested directory succeeds.
func TestDumpCampaignCreatesNestedDir(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sub", "deep", "campaign.txt")
	if err := DumpCampaign(path, "slot=b counter=7\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("campaign not written: %v", err)
	}
}
