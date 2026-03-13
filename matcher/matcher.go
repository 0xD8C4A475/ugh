package matcher

import (
	"regexp"
	"sort"
	"strings"
)

// ErrorPattern represents a single error pattern that can be matched.
type ErrorPattern struct {
	Tool       string   // "gcc", "npm", "docker", etc.
	ID         string   // unique ID like "gcc-undefined-ref"
	Regex      string   // regex to match the error line
	Title      string   // short human-readable title
	Explain    string   // 1-3 sentence explanation
	Why        string   // why this commonly happens
	Fix        string   // exact steps/commands to fix it
	DocURL     string   // link to relevant docs
	Confidence float64  // 0.0-1.0 match confidence
	Examples   []string // example error messages this matches

	compiled *regexp.Regexp
}

// MatchResult holds a matched pattern and the line that matched.
type MatchResult struct {
	Pattern   *ErrorPattern
	Line      string
	MatchedAt int // line number in original input
}

// Matcher holds compiled patterns and performs matching.
type Matcher struct {
	patterns []*ErrorPattern
	byTool   map[string][]*ErrorPattern
}

// NewMatcher creates a new Matcher from a list of patterns.
func NewMatcher(patterns []*ErrorPattern) *Matcher {
	m := &Matcher{
		patterns: patterns,
		byTool:   make(map[string][]*ErrorPattern),
	}
	for _, p := range patterns {
		p.compiled = regexp.MustCompile(p.Regex)
		m.byTool[p.Tool] = append(m.byTool[p.Tool], p)
	}
	return m
}

// toolDetectors maps tool names to regexes that detect that tool's output.
var toolDetectors = []struct {
	Tool  string
	Regex *regexp.Regexp
}{
	{"gcc", regexp.MustCompile(`(?i)(\w+\.\w+:\d+:\d+: (error|warning|note):|undefined reference to|collect2: error|/usr/bin/ld:)`)},
	{"clang", regexp.MustCompile(`(?i)(use of undeclared identifier|no matching function for call to|candidate function not viable|non-void function does not return)`)},
	{"python", regexp.MustCompile(`(?i)(Traceback \(most recent call last\)|File ".*", line \d+|ModuleNotFoundError|ImportError|SyntaxError|IndentationError|TypeError|AttributeError|KeyError|IndexError|ValueError|NameError|ZeroDivisionError|RecursionError|UnicodeDecodeError|FileNotFoundError|PermissionError|ConnectionRefusedError|JSONDecodeError)`)},
	{"pip", regexp.MustCompile(`(?i)(pip|Could not find a version that satisfies|externally-managed-environment|ERROR: Could not install packages)`)},
	{"node", regexp.MustCompile(`(?i)(npm ERR!|ERR_MODULE_NOT_FOUND|Cannot find module|ERESOLVE|EACCES.*npm|ENOENT.*package\.json|ELIFECYCLE|ENOSPC.*file watchers|EADDRINUSE|SyntaxError: Cannot use import statement outside a module|FATAL ERROR:.*heap)`)},
	{"rustc", regexp.MustCompile(`(?i)(error\[E\d{4}\]|cargo:|failed to select a version)`)},
	{"go", regexp.MustCompile(`(?i)(\./\w+\.go:\d+:\d+:|imported and not used|declared and not used|no required module provides)`)},
	{"docker", regexp.MustCompile(`(?i)(Cannot connect to the Docker daemon|COPY failed|port is already allocated|no space left on device.*docker|manifest.*not found|OCI runtime|Error response from daemon|exec format error.*docker|failed to solve)`)},
	{"git", regexp.MustCompile(`(?i)(fatal: not a git repository|fatal: refusing to merge|error: failed to push some refs|CONFLICT \(content\)|fatal: remote origin already exists|error: pathspec|detached HEAD|error: cannot lock ref|warning: LF will be replaced by CRLF)`)},
	{"kubernetes", regexp.MustCompile(`(?i)(CrashLoopBackOff|ImagePullBackOff|OOMKilled|CreateContainerConfigError|error:.*kubectl|Error from server|the server doesn't have a resource type)`)},
	{"java", regexp.MustCompile(`(?i)(cannot find symbol|ClassNotFoundException|NoClassDefFoundError|OutOfMemoryError.*Java heap|StackOverflowError|NullPointerException|ConcurrentModificationException|UnsupportedClassVersionError|error: class.*is public.*should be declared)`)},
	{"typescript", regexp.MustCompile(`(?i)(TS\d{4}:)`)},
	{"cmake", regexp.MustCompile(`(?i)(CMake Error|Could NOT find|No CMAKE_C_COMPILER|CMakeLists\.txt.*not found)`)},
	{"make", regexp.MustCompile(`(?i)(No rule to make target|missing separator|recipe for target.*failed|\*\*\* \[.*\] Error \d)`)},
	{"linux", regexp.MustCompile(`(?i)(command not found|Permission denied|No space left on device|Too many open files|Segmentation fault|Killed$|bad interpreter|E: Unable to locate package|dpkg was interrupted|GLIBC_)`)},
	{"network", regexp.MustCompile(`(?i)(Could not resolve host|Connection refused|Connection timed out|SSL connect error|SSLCertVerificationError|CERT_HAS_EXPIRED|UNABLE_TO_VERIFY_LEAF_SIGNATURE|Connection reset by peer|Name or service not known)`)},
}

// DetectTools analyzes the input and returns which tools likely produced the errors.
func DetectTools(input string) []string {
	seen := make(map[string]bool)
	var tools []string
	for _, d := range toolDetectors {
		if d.Regex.MatchString(input) {
			if !seen[d.Tool] {
				seen[d.Tool] = true
				tools = append(tools, d.Tool)
			}
		}
	}
	return tools
}

// Match analyzes the full input and returns matched patterns sorted by confidence.
func (m *Matcher) Match(input string, forceTool string) []MatchResult {
	lines := strings.Split(input, "\n")
	fullInput := input

	var candidatePatterns []*ErrorPattern
	if forceTool != "" {
		candidatePatterns = m.byTool[forceTool]
	} else {
		tools := DetectTools(fullInput)
		if len(tools) > 0 {
			for _, t := range tools {
				candidatePatterns = append(candidatePatterns, m.byTool[t]...)
			}
		} else {
			candidatePatterns = m.patterns
		}
	}

	seen := make(map[string]bool)
	var results []MatchResult

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		for _, p := range candidatePatterns {
			if seen[p.ID] {
				continue
			}
			if p.compiled.MatchString(line) || p.compiled.MatchString(fullInput) {
				seen[p.ID] = true
				results = append(results, MatchResult{
					Pattern:   p,
					Line:      line,
					MatchedAt: i + 1,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Pattern.Confidence > results[j].Pattern.Confidence
	})

	if len(results) > 3 {
		results = results[:3]
	}

	return results
}

// Tools returns a sorted list of all tool names with pattern counts.
func (m *Matcher) Tools() map[string]int {
	counts := make(map[string]int)
	for tool, patterns := range m.byTool {
		counts[tool] = len(patterns)
	}
	return counts
}

// TotalPatterns returns the total number of patterns.
func (m *Matcher) TotalPatterns() int {
	return len(m.patterns)
}
