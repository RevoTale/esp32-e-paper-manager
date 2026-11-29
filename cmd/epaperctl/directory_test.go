package main

import (
	"os"
	"testing"
)

func TestFlashDirectoryReportsMissingSegment(t *testing.T) {
	_, err := readPackage(t.TempDir())
	if !os.IsNotExist(err) {
		t.Fatalf("expected missing segment: %v", err)
	}
}
