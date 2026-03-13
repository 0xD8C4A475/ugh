package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/0xD8C4A475/ugh/matcher"
)

const (
	reset     = "\033[0m"
	bold      = "\033[1m"
	dim       = "\033[2m"
	cyan      = "\033[36m"
	yellow    = "\033[33m"
	green     = "\033[32m"
	blue      = "\033[34m"
	magenta   = "\033[35m"
	white     = "\033[37m"
	brightWht = "\033[97m"
	bgDark    = "\033[48;5;236m"
)

const boxWidth = 72

// FormatPretty writes pretty-printed results to w.
func FormatPretty(w io.Writer, results []matcher.MatchResult, noColor bool) {
	for i, r := range results {
		if i > 0 {
			fmt.Fprintln(w)
		}
		formatBox(w, r.Pattern, noColor)
	}
}

func c(color string, noColor bool) string {
	if noColor {
		return ""
	}
	return color
}

func formatBox(w io.Writer, p *matcher.ErrorPattern, noColor bool) {
	header := fmt.Sprintf(" %s · %s ", p.Tool, p.Title)
	headerLen := len(header)

	topPad := boxWidth - headerLen - 4
	if topPad < 1 {
		topPad = 1
	}

	// Top border
	fmt.Fprintf(w, " %s╭─%s%s%s %s╮%s\n",
		c(dim+white, noColor),
		c(reset+bold+magenta, noColor), p.Tool,
		c(reset+dim+white, noColor),
		c(bold+white, noColor)+p.Title+c(reset+dim+white, noColor)+" "+strings.Repeat("─", topPad),
		c(reset, noColor))

	// Empty line
	printBoxLine(w, "", noColor)

	// WHAT
	printSection(w, "WHAT", p.Explain, cyan, noColor)

	printBoxLine(w, "", noColor)

	// WHY
	printSection(w, "WHY", p.Why, yellow, noColor)

	printBoxLine(w, "", noColor)

	// FIX
	printFixSection(w, p.Fix, noColor)

	printBoxLine(w, "", noColor)

	// DOC
	if p.DocURL != "" {
		label := fmt.Sprintf("  %s%sDOC%s   %s%s%s",
			c(bold+blue, noColor), "", c(reset, noColor),
			c(blue, noColor), p.DocURL, c(reset, noColor))
		printBoxLine(w, label, noColor)
		printBoxLine(w, "", noColor)
	}

	// Bottom border
	fmt.Fprintf(w, " %s╰%s╯%s\n",
		c(dim+white, noColor),
		strings.Repeat("─", boxWidth-2),
		c(reset, noColor))
}

func printBoxLine(w io.Writer, content string, noColor bool) {
	if content == "" {
		fmt.Fprintf(w, " %s│%s%s%s│%s\n",
			c(dim+white, noColor), c(reset, noColor),
			strings.Repeat(" ", boxWidth-2),
			c(dim+white, noColor), c(reset, noColor))
	} else {
		// content already has its own formatting; just wrap in box borders
		fmt.Fprintf(w, " %s│%s%s\n",
			c(dim+white, noColor), c(reset, noColor), content)
	}
}

func printSection(w io.Writer, label, text, color string, noColor bool) {
	wrapped := wrapText(text, boxWidth-12)
	for i, line := range wrapped {
		if i == 0 {
			content := fmt.Sprintf("  %s%s%s%s   %s",
				c(bold+color, noColor), label, c(reset, noColor),
				strings.Repeat(" ", 4-len(label)%5+1),
				line)
			printBoxLine(w, content, noColor)
		} else {
			content := fmt.Sprintf("  %s%s",
				strings.Repeat(" ", 8),
				line)
			printBoxLine(w, content, noColor)
		}
	}
}

func printFixSection(w io.Writer, fix string, noColor bool) {
	lines := strings.Split(fix, "\n")
	first := true
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		var content string
		if strings.HasPrefix(trimmed, "$ ") {
			// Command line — highlight it
			cmd := trimmed[2:]
			if first {
				content = fmt.Sprintf("  %s%sFIX%s    %s%s$ %s%s",
					c(bold+green, noColor), "", c(reset, noColor),
					c(bgDark+brightWht, noColor), "", cmd, c(reset, noColor))
				first = false
			} else {
				content = fmt.Sprintf("  %s%s%s$ %s%s",
					strings.Repeat(" ", 8),
					c(bgDark+brightWht, noColor), "", cmd, c(reset, noColor))
			}
		} else {
			wrapped := wrapText(trimmed, boxWidth-12)
			for j, wl := range wrapped {
				if first && j == 0 {
					content = fmt.Sprintf("  %s%sFIX%s    %s",
						c(bold+green, noColor), "", c(reset, noColor), wl)
					first = false
				} else {
					content = fmt.Sprintf("  %s%s",
						strings.Repeat(" ", 8), wl)
				}
				printBoxLine(w, content, noColor)
			}
			continue
		}
		printBoxLine(w, content, noColor)
	}
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		width = 60
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	current := words[0]
	for _, word := range words[1:] {
		if len(current)+1+len(word) > width {
			lines = append(lines, current)
			current = word
		} else {
			current += " " + word
		}
	}
	lines = append(lines, current)
	return lines
}

// JSONOutput represents the JSON output format.
type JSONOutput struct {
	Matches []JSONMatch `json:"matches"`
}

// JSONMatch represents a single match in JSON format.
type JSONMatch struct {
	Tool       string  `json:"tool"`
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Explain    string  `json:"explain"`
	Why        string  `json:"why"`
	Fix        string  `json:"fix"`
	DocURL     string  `json:"doc_url,omitempty"`
	Confidence float64 `json:"confidence"`
	MatchedAt  int     `json:"matched_at_line"`
}

// FormatJSON writes JSON output to w.
func FormatJSON(w io.Writer, results []matcher.MatchResult) error {
	out := JSONOutput{}
	for _, r := range results {
		out.Matches = append(out.Matches, JSONMatch{
			Tool:       r.Pattern.Tool,
			ID:         r.Pattern.ID,
			Title:      r.Pattern.Title,
			Explain:    r.Pattern.Explain,
			Why:        r.Pattern.Why,
			Fix:        r.Pattern.Fix,
			DocURL:     r.Pattern.DocURL,
			Confidence: r.Pattern.Confidence,
			MatchedAt:  r.MatchedAt,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
