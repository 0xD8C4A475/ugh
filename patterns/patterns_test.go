package patterns

import (
	"regexp"
	"testing"

	"github.com/0xD8C4A475/ugh/matcher"
)

func TestAllPatternsRegexCompile(t *testing.T) {
	all := All()
	for _, p := range all {
		_, err := regexp.Compile(p.Regex)
		if err != nil {
			t.Errorf("pattern %s (%s) has invalid regex %q: %v", p.ID, p.Tool, p.Regex, err)
		}
	}
}

func TestAllPatternsHaveRequiredFields(t *testing.T) {
	all := All()
	for _, p := range all {
		if p.Tool == "" {
			t.Errorf("pattern %s has empty Tool", p.ID)
		}
		if p.ID == "" {
			t.Errorf("pattern with tool %s has empty ID", p.Tool)
		}
		if p.Regex == "" {
			t.Errorf("pattern %s has empty Regex", p.ID)
		}
		if p.Title == "" {
			t.Errorf("pattern %s has empty Title", p.ID)
		}
		if p.Explain == "" {
			t.Errorf("pattern %s has empty Explain", p.ID)
		}
		if p.Why == "" {
			t.Errorf("pattern %s has empty Why", p.ID)
		}
		if p.Fix == "" {
			t.Errorf("pattern %s has empty Fix", p.ID)
		}
		if p.Confidence <= 0 || p.Confidence > 1.0 {
			t.Errorf("pattern %s has invalid Confidence: %f", p.ID, p.Confidence)
		}
	}
}

func TestNoDuplicateIDs(t *testing.T) {
	all := All()
	seen := make(map[string]bool)
	for _, p := range all {
		if seen[p.ID] {
			t.Errorf("duplicate pattern ID: %s", p.ID)
		}
		seen[p.ID] = true
	}
}

func TestExamplesMatchRegex(t *testing.T) {
	all := All()
	for _, p := range all {
		re := regexp.MustCompile(p.Regex)
		for _, example := range p.Examples {
			if !re.MatchString(example) {
				t.Errorf("pattern %s: example %q does not match regex %q", p.ID, example, p.Regex)
			}
		}
	}
}

func TestPatternCount(t *testing.T) {
	all := All()
	if len(all) < 200 {
		t.Errorf("expected at least 200 patterns, got %d", len(all))
	}
}

func TestToolCoverage(t *testing.T) {
	all := All()
	tools := make(map[string]int)
	for _, p := range all {
		tools[p.Tool]++
	}

	expectedTools := []string{
		"gcc", "clang", "python", "pip", "node", "rustc",
		"go", "docker", "git", "kubernetes", "java",
		"typescript", "cmake", "make", "linux", "network",
	}

	for _, tool := range expectedTools {
		if tools[tool] == 0 {
			t.Errorf("no patterns found for tool %q", tool)
		}
	}
}

func TestFullPipelineGCC(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `/usr/bin/ld: /tmp/ccxyz.o: in function ` + "`main':" + `
main.c:(.text+0x15): undefined reference to ` + "`pthread_create'" + `
collect2: error: ld returned 1 exit status`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for gcc linker error")
	}

	found := false
	for _, r := range results {
		if r.Pattern.ID == "gcc-undefined-ref" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected gcc-undefined-ref pattern to match")
	}
}

func TestFullPipelinePython(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `Traceback (most recent call last):
  File "main.py", line 1, in <module>
    import pandas
ModuleNotFoundError: No module named 'pandas'`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for python error")
	}

	found := false
	for _, r := range results {
		if r.Pattern.ID == "py-module-not-found" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected py-module-not-found pattern to match")
	}
}

func TestFullPipelineNode(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `npm ERR! code ERESOLVE
npm ERR! ERESOLVE could not resolve
npm ERR!
npm ERR! While resolving: @angular/core@15.0.0`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for npm error")
	}
}

func TestFullPipelineGit(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `fatal: not a git repository (or any of the parent directories): .git`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for git error")
	}
	if results[0].Pattern.ID != "git-not-a-repo" {
		t.Errorf("expected git-not-a-repo, got %s", results[0].Pattern.ID)
	}
}

func TestFullPipelineDocker(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for docker error")
	}
}

func TestFullPipelineRust(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `error[E0382]: borrow of moved value: ` + "`s`" + `
 --> src/main.rs:5:20
  |
3 |     let s = String::from("hello");
  |         - move occurs because ` + "`s`" + ` has type ` + "`String`"

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for rust error")
	}
}

func TestFullPipelineKubernetes(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := `myapp-7d4b9f8c-xyz   0/1     CrashLoopBackOff   5          10m`

	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected matches for k8s error")
	}
}

func TestEdgeCaseEmptyInput(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)
	results := m.Match("", "")
	if len(results) != 0 {
		t.Errorf("expected no matches for empty input, got %d", len(results))
	}
}

func TestEdgeCaseLongInput(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	// Generate a very long input with one error at the end
	longInput := ""
	for i := 0; i < 1000; i++ {
		longInput += "some normal output line that is not an error\n"
	}
	longInput += "ModuleNotFoundError: No module named 'numpy'\n"

	results := m.Match(longInput, "")
	if len(results) == 0 {
		t.Fatal("expected match even in long input")
	}
}

func TestEdgeCaseUnicodeInput(t *testing.T) {
	all := All()
	m := matcher.NewMatcher(all)

	input := "エラー: fatal: not a git repository\n日本語テスト"
	results := m.Match(input, "")
	if len(results) == 0 {
		t.Fatal("expected match with unicode content")
	}
}
