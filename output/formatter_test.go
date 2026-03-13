package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/0xD8C4A475/ugh/matcher"
)

func makeTestResults() []matcher.MatchResult {
	return []matcher.MatchResult{
		{
			Pattern: &matcher.ErrorPattern{
				Tool:       "gcc",
				ID:         "gcc-undefined-ref",
				Title:      "undefined reference to symbol",
				Explain:    "The linker can't find the implementation of a function you're calling.",
				Why:        "You forgot to link a library or compile a source file.",
				Fix:        "Add the library flag:\n$ gcc main.c -lpthread",
				DocURL:     "https://gcc.gnu.org/onlinedocs/gcc/Link-Options.html",
				Confidence: 0.95,
			},
			Line:      "undefined reference to `pthread_create'",
			MatchedAt: 3,
		},
	}
}

func TestFormatPrettyNoColor(t *testing.T) {
	var buf bytes.Buffer
	results := makeTestResults()

	FormatPretty(&buf, results, true)

	output := buf.String()
	if !strings.Contains(output, "gcc") {
		t.Error("expected tool name 'gcc' in output")
	}
	if !strings.Contains(output, "undefined reference") {
		t.Error("expected title in output")
	}
	if !strings.Contains(output, "WHAT") {
		t.Error("expected WHAT section in output")
	}
	if !strings.Contains(output, "WHY") {
		t.Error("expected WHY section in output")
	}
	if !strings.Contains(output, "FIX") {
		t.Error("expected FIX section in output")
	}
	if !strings.Contains(output, "DOC") {
		t.Error("expected DOC section in output")
	}
	if !strings.Contains(output, "https://") {
		t.Error("expected URL in output")
	}
}

func TestFormatPrettyWithColor(t *testing.T) {
	var buf bytes.Buffer
	results := makeTestResults()

	FormatPretty(&buf, results, false)

	output := buf.String()
	if !strings.Contains(output, "\033[") {
		t.Error("expected ANSI escape codes in colored output")
	}
}

func TestFormatJSON(t *testing.T) {
	var buf bytes.Buffer
	results := makeTestResults()

	err := FormatJSON(&buf, results)
	if err != nil {
		t.Fatalf("FormatJSON error: %v", err)
	}

	var jsonOut JSONOutput
	if err := json.Unmarshal(buf.Bytes(), &jsonOut); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if len(jsonOut.Matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(jsonOut.Matches))
	}
	if jsonOut.Matches[0].Tool != "gcc" {
		t.Errorf("expected tool 'gcc', got %q", jsonOut.Matches[0].Tool)
	}
	if jsonOut.Matches[0].ID != "gcc-undefined-ref" {
		t.Errorf("expected ID 'gcc-undefined-ref', got %q", jsonOut.Matches[0].ID)
	}
	if jsonOut.Matches[0].Confidence != 0.95 {
		t.Errorf("expected confidence 0.95, got %f", jsonOut.Matches[0].Confidence)
	}
}

func TestFormatMultipleResults(t *testing.T) {
	var buf bytes.Buffer
	results := []matcher.MatchResult{
		{
			Pattern: &matcher.ErrorPattern{
				Tool: "gcc", ID: "gcc-1", Title: "first error",
				Explain: "test", Why: "test", Fix: "$ fix1",
				Confidence: 0.9,
			},
			Line: "error 1", MatchedAt: 1,
		},
		{
			Pattern: &matcher.ErrorPattern{
				Tool: "gcc", ID: "gcc-2", Title: "second error",
				Explain: "test", Why: "test", Fix: "$ fix2",
				Confidence: 0.8,
			},
			Line: "error 2", MatchedAt: 2,
		},
	}

	FormatPretty(&buf, results, true)
	output := buf.String()

	if !strings.Contains(output, "first error") {
		t.Error("expected first error in output")
	}
	if !strings.Contains(output, "second error") {
		t.Error("expected second error in output")
	}
}

func TestWrapText(t *testing.T) {
	text := "This is a long sentence that should be wrapped at some point to fit within the box"
	lines := wrapText(text, 40)
	for _, line := range lines {
		if len(line) > 45 { // some tolerance for word boundaries
			t.Errorf("line too long: %q (%d chars)", line, len(line))
		}
	}
}

func TestWrapTextEmpty(t *testing.T) {
	lines := wrapText("", 40)
	if len(lines) != 1 || lines[0] != "" {
		t.Errorf("expected single empty string, got %v", lines)
	}
}
