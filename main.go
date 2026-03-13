package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/0xD8C4A475/ugh/matcher"
	"github.com/0xD8C4A475/ugh/output"
	"github.com/0xD8C4A475/ugh/patterns"
)

var version = "1.0.0"

func main() {
	listFlag := flag.Bool("list", false, "List all supported tools")
	toolFlag := flag.String("tool", "", "Force a specific tool (skip auto-detect)")
	jsonFlag := flag.Bool("json", false, "Output as JSON")
	noColorFlag := flag.Bool("no-color", false, "Disable colors")
	statsFlag := flag.Bool("stats", false, "Show pattern database stats")
	versionFlag := flag.Bool("version", false, "Show version")
	flag.Parse()

	allPatterns := patterns.All()
	m := matcher.NewMatcher(allPatterns)

	if *versionFlag {
		fmt.Printf("ugh v%s\n", version)
		os.Exit(0)
	}

	if *statsFlag {
		printStats(m)
		os.Exit(0)
	}

	if *listFlag {
		printList(m)
		os.Exit(0)
	}

	// Read stdin
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ugh: error reading stdin: %v\n", err)
		os.Exit(1)
	}

	inputStr := strings.TrimSpace(string(input))
	if inputStr == "" {
		fmt.Fprintln(os.Stderr, "ugh: no input received. Pipe an error message into ugh:")
		fmt.Fprintln(os.Stderr, "  $ gcc main.c 2>&1 | ugh")
		fmt.Fprintln(os.Stderr, "  $ npm install 2>&1 | ugh")
		os.Exit(1)
	}

	results := m.Match(inputStr, *toolFlag)

	if len(results) == 0 {
		fmt.Fprintln(os.Stderr, "ugh: no matching pattern found for this error.")
		fmt.Fprintln(os.Stderr, "Try `ugh --list` to see supported tools.")
		os.Exit(1)
	}

	if *jsonFlag {
		if err := output.FormatJSON(os.Stdout, results); err != nil {
			fmt.Fprintf(os.Stderr, "ugh: error encoding JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		output.FormatPretty(os.Stdout, results, *noColorFlag)
	}
}

func printStats(m *matcher.Matcher) {
	fmt.Printf("ugh error database v%s\n\n", version)

	tools := m.Tools()
	total := m.TotalPatterns()

	// Sort tools by count descending
	type toolCount struct {
		name  string
		count int
	}
	var sorted []toolCount
	for name, count := range tools {
		sorted = append(sorted, toolCount{name, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].count > sorted[j].count
	})

	fmt.Printf("Tools supported:    %d\n", len(tools))
	fmt.Printf("Total patterns:     %d\n\n", total)

	for _, tc := range sorted {
		fmt.Printf("  %-16s %d patterns\n", tc.name, tc.count)
	}
}

func printList(m *matcher.Matcher) {
	tools := m.Tools()
	type toolCount struct {
		name  string
		count int
	}
	var sorted []toolCount
	for name, count := range tools {
		sorted = append(sorted, toolCount{name, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].name < sorted[j].name
	})

	fmt.Println("Supported tools:")
	for _, tc := range sorted {
		fmt.Printf("  %-16s (%d patterns)\n", tc.name, tc.count)
	}
}
