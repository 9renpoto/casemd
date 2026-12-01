package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/9renpoto/casemd/internal/app"
)

func newTestPRCommentTool(stdout, stderr *bytes.Buffer) *Tool {
	generator := app.NewPRCommentGenerator(coreParserAdapter{})
	return New(stdout, stderr, nil, nil, nil, nil, generator)
}

func writeNestedFile(t *testing.T, root, relPath, content string) string {
	t.Helper()
	fullPath := filepath.Join(root, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(fullPath), err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", fullPath, err)
	}
	return fullPath
}

func TestToolRunPRCommentHelpAndRequiredFlags(t *testing.T) {
	t.Run("help prints usage, flags, and validation rules", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		tool := newTestPRCommentTool(&stdout, &stderr)

		if err := tool.Run([]string{"pr-comment", "--help"}); err != nil {
			t.Fatalf("Run() error: %v", err)
		}
		if stdout.Len() != 0 {
			t.Fatalf("unexpected stdout: %q", stdout.String())
		}
		for _, want := range []string{
			"casemd pr-comment --input",
			"-input",
			"-base-dir",
			"-existing-comment",
			"-key",
			"-output",
			"-json",
			"Input format (casemd v1):",
		} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("help missing %q in:\n%s", want, stderr.String())
			}
		}
	})

	t.Run("missing input returns errMissingInput", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		tool := newTestPRCommentTool(&stdout, &stderr)

		err := tool.Run([]string{"pr-comment"})
		if !errors.Is(err, errMissingInput) {
			t.Fatalf("expected errMissingInput, got %v", err)
		}
	})

	t.Run("missing configured generator returns errMissingPRCommentGenerator", func(t *testing.T) {
		dir := t.TempDir()
		inputPath := writeMarkdown(t, dir, "notes.md", validMarkdown("Case"))
		var stdout, stderr bytes.Buffer
		tool := New(&stdout, &stderr, nil, nil, nil, nil, nil)

		err := tool.Run([]string{"pr-comment", "--input", inputPath})
		if !errors.Is(err, errMissingPRCommentGenerator) {
			t.Fatalf("expected errMissingPRCommentGenerator, got %v", err)
		}
	})
}

func TestToolRunPRCommentModes(t *testing.T) {
	t.Run("without base-dir writes markdown to stdout and normalizes source checked markers", func(t *testing.T) {
		dir := t.TempDir()
		writeNestedFile(t, dir, "scenarios/ui.md", "## Setup\n### Env\n#### Check\n1. Open page\n* [x] Page loads\n")
		t.Chdir(dir)

		var stdout, stderr bytes.Buffer
		tool := newTestPRCommentTool(&stdout, &stderr)
		if err := tool.Run([]string{"pr-comment", "--input", "scenarios/ui.md"}); err != nil {
			t.Fatalf("Run() error: %v", err)
		}
		if stderr.Len() != 0 {
			t.Fatalf("unexpected stderr: %q", stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{
			`<!-- casemd:pr-comment:v1 key="default" -->`,
			"Progress: 0 / 1 checkpoint (1 case)",
			"### `scenarios/ui.md`",
			"#### Setup > Env > Check",
			"1. Open page",
			"- [ ] Page loads",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q in:\n%s", want, out)
			}
		}
		if strings.Contains(out, "- [x]") {
			t.Fatalf("new output should not start checked:\n%s", out)
		}
	})

	t.Run("with base-dir diffs relative files, treats missing base as new, and preserves checked states", func(t *testing.T) {
		workDir := t.TempDir()
		baseDir := filepath.Join(workDir, "base")
		headDir := filepath.Join(workDir, "head")

		baseExisting := "## Setup\n### Env\n#### Stable\n1. Step\n* [ ] Stable check\n\n#### Modified\n1. Old step\n* [ ] Old check\n"
		headExisting := "## Setup\n### Env\n#### Stable\n1. Step\n* [ ] Stable check\n\n#### Modified\n1. New step\n* [ ] Old check\n\n#### Added\n1. Add step\n* [ ] Added check\n"
		headNewFile := "## Run\n### CLI\n#### NewFileCase\n1. Run\n* [ ] Runs\n"

		writeNestedFile(t, baseDir, "scenarios/existing.md", baseExisting)
		writeNestedFile(t, headDir, "scenarios/existing.md", headExisting)
		writeNestedFile(t, headDir, "scenarios/new.md", headNewFile)
		t.Chdir(headDir)

		// First run to capture initial comment, then simulate user checking off Added.
		var firstOut, firstErr bytes.Buffer
		tool := newTestPRCommentTool(&firstOut, &firstErr)
		if err := tool.Run([]string{
			"pr-comment",
			"--base-dir", baseDir,
			"--input", "scenarios/existing.md",
			"--input", "scenarios/new.md",
			"--key", "ci-smoke",
		}); err != nil {
			t.Fatalf("first Run() error: %v", err)
		}
		initial := firstOut.String()
		if strings.Contains(initial, "Stable") {
			t.Fatalf("unchanged case should be omitted:\n%s", initial)
		}
		if !strings.Contains(initial, "#### Setup > Env > Modified") || !strings.Contains(initial, "#### Setup > Env > Added") || !strings.Contains(initial, "#### Run > CLI > NewFileCase") {
			t.Fatalf("missing expected diff cases:\n%s", initial)
		}

		existingCommentPath := filepath.Join(workDir, "existing-comment.md")
		updatedExisting := strings.Replace(initial, "- [ ] Added check", "- [x] Added check", 1)
		if err := os.WriteFile(existingCommentPath, []byte(updatedExisting), 0o644); err != nil {
			t.Fatalf("write existing comment: %v", err)
		}

		// Second run with --existing-comment and --json to --output file.
		outputPath := filepath.Join(workDir, "out", "comment.json")
		var secondOut, secondErr bytes.Buffer
		tool2 := newTestPRCommentTool(&secondOut, &secondErr)
		if err := tool2.Run([]string{
			"pr-comment",
			"--base-dir", baseDir,
			"--input", "scenarios/existing.md",
			"--input", "scenarios/new.md",
			"--existing-comment", existingCommentPath,
			"--key", "ci-smoke",
			"--output", outputPath,
			"--json",
		}); err != nil {
			t.Fatalf("second Run() error: %v", err)
		}

		if got := secondOut.String(); !strings.Contains(got, "PR comment written to "+outputPath) {
			t.Fatalf("unexpected stdout confirmation: %q", got)
		}

		rawJSON, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("read json output: %v", err)
		}
		jsonStr := string(rawJSON)
		if strings.Contains(jsonStr, `\u003c`) || strings.Contains(jsonStr, `\u003e`) {
			t.Fatalf("JSON output should not HTML-escape angle brackets:\n%s", jsonStr)
		}

		var decoded app.PRCommentResult
		if err := json.Unmarshal(rawJSON, &decoded); err != nil {
			t.Fatalf("unmarshal json output: %v", err)
		}
		if !decoded.HasDiff || decoded.CaseCount != 3 || decoded.CheckpointCount != 3 || decoded.CheckedCount != 1 {
			t.Fatalf("unexpected decoded result: %+v", decoded)
		}
		if !strings.Contains(decoded.Body, `<!-- casemd:pr-comment:v1 key="ci-smoke" -->`) {
			t.Fatalf("missing custom key in body:\n%s", decoded.Body)
		}
		if !strings.Contains(decoded.Body, "- [x] Added check") {
			t.Fatalf("checked state was not preserved:\n%s", decoded.Body)
		}
	})

	t.Run("zero diff outputs has_diff false in json", func(t *testing.T) {
		workDir := t.TempDir()
		baseDir := filepath.Join(workDir, "base")
		headDir := filepath.Join(workDir, "head")
		content := validMarkdown("Same")
		writeNestedFile(t, baseDir, "notes.md", content)
		writeNestedFile(t, headDir, "notes.md", content)
		t.Chdir(headDir)

		var stdout, stderr bytes.Buffer
		tool := newTestPRCommentTool(&stdout, &stderr)
		if err := tool.Run([]string{"pr-comment", "--base-dir", baseDir, "--input", "notes.md", "--json"}); err != nil {
			t.Fatalf("Run() error: %v", err)
		}

		var decoded app.PRCommentResult
		if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal json: %v", err)
		}
		if decoded.HasDiff || decoded.CaseCount != 0 || decoded.CheckpointCount != 0 || decoded.CheckedCount != 0 {
			t.Fatalf("unexpected zero-diff result: %+v", decoded)
		}
		if !strings.Contains(decoded.Body, "No added or modified test cases compared to the base branch.") {
			t.Fatalf("unexpected zero-diff body: %q", decoded.Body)
		}
	})
}

func TestToolRunPRCommentRejectsInvalidPathsAndDiagnostics(t *testing.T) {
	t.Run("rejects absolute or escaping input paths when base-dir is set", func(t *testing.T) {
		workDir := t.TempDir()
		baseDir := filepath.Join(workDir, "base")
		absInput := writeNestedFile(t, workDir, "head/notes.md", validMarkdown("Case"))

		for _, badInput := range []string{absInput, "../notes.md"} {
			var stdout, stderr bytes.Buffer
			tool := newTestPRCommentTool(&stdout, &stderr)
			err := tool.Run([]string{"pr-comment", "--base-dir", baseDir, "--input", badInput})
			if err == nil {
				t.Fatalf("expected path validation error for %q", badInput)
			}
		}
	})

	t.Run("invalid head or base markdown prints diagnostics and writes no output", func(t *testing.T) {
		workDir := t.TempDir()
		baseDir := filepath.Join(workDir, "base")
		headDir := filepath.Join(workDir, "head")
		outputPath := filepath.Join(workDir, "out", "comment.md")

		writeNestedFile(t, baseDir, "notes.md", "## Setup\n### Env\n#### BrokenBase\n1. Step\n")
		writeNestedFile(t, headDir, "notes.md", validMarkdown("Head"))
		t.Chdir(headDir)

		var stdout, stderr bytes.Buffer
		tool := newTestPRCommentTool(&stdout, &stderr)
		err := tool.Run([]string{
			"pr-comment",
			"--base-dir", baseDir,
			"--input", "notes.md",
			"--output", outputPath,
		})
		var validationErr *app.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
		if !strings.Contains(stderr.String(), "notes.md:3: missing-checkpoints:") {
			t.Fatalf("stderr missing diagnostic:\n%s", stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("expected empty stdout on validation error, got %q", stdout.String())
		}
		if _, statErr := os.Stat(outputPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("output file should not be created on validation error: %v", statErr)
		}
	})
}
