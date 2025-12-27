package maze

import (
	"strings"
	"testing"
)

func TestWriteHTML(t *testing.T) {
	// Initialize a small board
	b := InitialiseBoard(5, 5)

	var sb strings.Builder
	err := WriteHTML(&sb, b)
	if err != nil {
		t.Fatalf("WriteHTML failed: %v", err)
	}

	output := sb.String()

	// 1. Verify HTML5 DocType and basic tags
	if !strings.Contains(output, "<!DOCTYPE html>") {
		t.Error("Output missing DOCTYPE declaration")
	}
}
