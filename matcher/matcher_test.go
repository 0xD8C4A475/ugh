package matcher

import (
	"regexp"
	"testing"
)

func makeTestPatterns() []*ErrorPattern {
	return []*ErrorPattern{
		{
			Tool:       "gcc",
			ID:         "gcc-undefined-ref",
			Regex:      `undefined reference to .+`,
			Title:      "undefined reference",
			Explain:    "Linker can't find symbol",
			Why:        "Missing library",
			Fix:        "$ gcc main.c -lmylib",
			Confidence: 0.95,
			Examples:   []string{"undefined reference to `pthread_create'"},
		},
		{
			Tool:       "python",
			ID:         "py-module-not-found",
			Regex:      `ModuleNotFoundError: No module named '([^']+)'`,
			Title:      "module not found",
			Explain:    "Module not installed",
			Why:        "Package not installed",
			Fix:        "$ pip install <module>",
			Confidence: 0.95,
			Examples:   []string{"ModuleNotFoundError: No module named 'requests'"},
		},
		{
			Tool:       "node",
			ID:         "npm-eresolve",
			Regex:      `ERESOLVE (could not resolve|unable to resolve)`,
			Title:      "dependency conflict",
			Explain:    "Conflicting deps",
			Why:        "Version conflict",
			Fix:        "$ npm install --legacy-peer-deps",
			Confidence: 0.95,
			Examples:   []string{"npm ERR! ERESOLVE could not resolve"},
		},
		{
			Tool:       "git",
			ID:         "git-not-a-repo",
			Regex:      `fatal: not a git repository`,
			Title:      "not a git repo",
			Explain:    "No .git folder",
			Why:        "Wrong directory",
			Fix:        "$ git init",
			Confidence: 0.95,
			Examples:   []string{"fatal: not a git repository (or any of the parent directories): .git"},
		},
	}
}

func TestNewMatcher(t *testing.T) {
	patterns := makeTestPatterns()
	m := NewMatcher(patterns)

	if m.TotalPatterns() != 4 {
		t.Errorf("expected 4 patterns, got %d", m.TotalPatterns())
	}

	tools := m.Tools()
	if len(tools) != 4 {
		t.Errorf("expected 4 tools, got %d", len(tools))
	}
}

func TestMatchGCC(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	input := "/usr/bin/ld: /tmp/ccxyz.o: in function `main':\nmain.c:(.text+0x15): undefined reference to `pthread_create'\ncollect2: error: ld returned 1 exit status"

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected at least one match for gcc error")
	}
	if results[0].Pattern.ID != "gcc-undefined-ref" {
		t.Errorf("expected gcc-undefined-ref, got %s", results[0].Pattern.ID)
	}
}

func TestMatchPython(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	input := "Traceback (most recent call last):\n  File \"main.py\", line 1, in <module>\n    import requests\nModuleNotFoundError: No module named 'requests'"

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected at least one match for python error")
	}
	found := false
	for _, r := range results {
		if r.Pattern.ID == "py-module-not-found" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected py-module-not-found in results")
	}
}

func TestMatchNode(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	input := "npm ERR! ERESOLVE could not resolve\nnpm ERR! While resolving: react@18.0.0"

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected at least one match for npm error")
	}
	if results[0].Pattern.ID != "npm-eresolve" {
		t.Errorf("expected npm-eresolve, got %s", results[0].Pattern.ID)
	}
}

func TestMatchGit(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	input := "fatal: not a git repository (or any of the parent directories): .git"

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected at least one match for git error")
	}
	if results[0].Pattern.ID != "git-not-a-repo" {
		t.Errorf("expected git-not-a-repo, got %s", results[0].Pattern.ID)
	}
}

func TestForceTool(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	// This input looks like gcc but we force python
	input := "undefined reference to `something'"

	results := m.Match(input, "python")
	if len(results) != 0 {
		t.Error("expected no matches when forcing wrong tool")
	}
}

func TestNoMatch(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	input := "this is just regular output, nothing to see here"

	results := m.Match(input, "")
	if len(results) != 0 {
		t.Errorf("expected no matches, got %d", len(results))
	}
}

func TestEmptyInput(t *testing.T) {
	m := NewMatcher(makeTestPatterns())
	results := m.Match("", "")
	if len(results) != 0 {
		t.Errorf("expected no matches for empty input, got %d", len(results))
	}
}

func TestMaxResults(t *testing.T) {
	// Create many patterns that all match
	var patterns []*ErrorPattern
	for i := 0; i < 10; i++ {
		patterns = append(patterns, &ErrorPattern{
			Tool:       "test",
			ID:         "test-" + string(rune('a'+i)),
			Regex:      `error`,
			Title:      "test error",
			Explain:    "test",
			Why:        "test",
			Fix:        "test",
			Confidence: float64(i) / 10.0,
			Examples:   []string{"error"},
		})
	}
	m := NewMatcher(patterns)
	results := m.Match("error: something went wrong", "")
	if len(results) > 3 {
		t.Errorf("expected at most 3 results, got %d", len(results))
	}
}

func TestDetectTools(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"main.c:10:5: error: implicit declaration of function 'printf'", "gcc"},
		{"Traceback (most recent call last):", "python"},
		{"npm ERR! code ERESOLVE", "node"},
		{"error[E0382]: borrow of moved value", "rustc"},
		{"./main.go:5:3: undefined: fmt", "go"},
		{"fatal: not a git repository", "git"},
		{"Cannot connect to the Docker daemon", "docker"},
		{"CrashLoopBackOff", "kubernetes"},
		{"java.lang.NullPointerException", "java"},
		{"error TS2304: Cannot find name", "typescript"},
		{"CMake Error: CMakeLists.txt not found", "cmake"},
		{"Makefile:5: *** missing separator.", "make"},
		{"bash: docker: command not found", "linux"},
		{"curl: (6) Could not resolve host: example.com", "network"},
	}

	for _, tt := range tests {
		tools := DetectTools(tt.input)
		found := false
		for _, tool := range tools {
			if tool == tt.expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("DetectTools(%q) = %v, expected to contain %q", tt.input, tools, tt.expected)
		}
	}
}

func TestResultsSortedByConfidence(t *testing.T) {
	patterns := []*ErrorPattern{
		{Tool: "test", ID: "low", Regex: `error`, Title: "low", Explain: "t", Why: "t", Fix: "t", Confidence: 0.3, Examples: []string{"error"}},
		{Tool: "test", ID: "high", Regex: `error happened`, Title: "high", Explain: "t", Why: "t", Fix: "t", Confidence: 0.9, Examples: []string{"error happened"}},
		{Tool: "test", ID: "mid", Regex: `error:`, Title: "mid", Explain: "t", Why: "t", Fix: "t", Confidence: 0.6, Examples: []string{"error:"}},
	}
	m := NewMatcher(patterns)
	results := m.Match("error happened here error: again", "")
	if len(results) < 2 {
		t.Fatal("expected at least 2 results")
	}
	if results[0].Pattern.Confidence < results[1].Pattern.Confidence {
		t.Error("results not sorted by confidence descending")
	}
}

func TestPatternRegexCompiles(t *testing.T) {
	// Verify all regex patterns in test data compile
	for _, p := range makeTestPatterns() {
		_, err := regexp.Compile(p.Regex)
		if err != nil {
			t.Errorf("pattern %s has invalid regex %q: %v", p.ID, p.Regex, err)
		}
	}
}
