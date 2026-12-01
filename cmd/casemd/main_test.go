package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/9renpoto/casemd/internal/app"
)

func TestRunPrintsVersion(t *testing.T) {
	originalVersion := version
	version = "v1.2.3"
	t.Cleanup(func() {
		version = originalVersion
	})

	for _, args := range [][]string{{"--version"}, {"version"}} {
		t.Run(args[0], func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			if err := run(args, &stdout, &stderr); err != nil {
				t.Fatalf("run(%q) returned an error: %v", args, err)
			}
			if got, want := stdout.String(), "v1.2.3\n"; got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
			if got := stderr.String(); got != "" {
				t.Errorf("stderr = %q, want empty", got)
			}
		})
	}
}

func TestRunPRComment(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "notes.md")
	content := "## Setup\n### Env\n#### Dependencies\n1. Install\n* [ ] Installed\n"
	if err := os.WriteFile(inputPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"pr-comment", "--input", inputPath, "--json"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(pr-comment) error: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}

	var decoded app.PRCommentResult
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if !decoded.HasDiff || decoded.CaseCount != 1 || decoded.CheckpointCount != 1 {
		t.Fatalf("unexpected result: %+v", decoded)
	}
	if !strings.Contains(decoded.Body, "- [ ] Installed") {
		t.Fatalf("body missing checkpoint: %q", decoded.Body)
	}
}
