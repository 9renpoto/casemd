package app

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/9renpoto/casemd/internal/core/domain"
	"github.com/9renpoto/casemd/internal/core/parser"
)

type realParserAdapter struct{}

func (p *realParserAdapter) ParseWithDiagnostics(source string, r io.Reader) ([]domain.Case, []domain.Diagnostic, error) {
	return parser.ParseWithDiagnostics(source, r)
}

func TestPRCommentDiffer_Diff(t *testing.T) {
	baseMarkdown := `# Sheet
## Setup
### Environment
#### Dependencies
1. Install packages
* [ ] Packages installed

#### Old Case
1. Legacy step
* [ ] Legacy check

## Execution
### Workflow
#### Run
1. Run command
* [ ] Exit code is 0
`

	headMarkdown := `# Sheet
## Setup
### Environment
#### Dependencies
1. Install packages
* [ ] Packages installed

#### Added Case
1. Run new check
* [ ] New check passes

## Execution
### Workflow
#### Run
1. Run command with --json
* [ ] Exit code is 0
* [ ] JSON is valid
`

	differ := NewPRCommentDiffer(&realParserAdapter{})

	t.Run("new file treats base as empty", func(t *testing.T) {
		got, err := differ.Diff([]DiffSourcePair{
			{Name: "scenarios/new.md", Base: nil, Head: strings.NewReader(headMarkdown)},
		})
		if err != nil {
			t.Fatalf("Diff() unexpected error: %v", err)
		}
		if len(got) != 1 || len(got[0].Cases) != 3 {
			t.Fatalf("Diff() = %#v, want 1 source with 3 added cases", got)
		}
		for _, c := range got[0].Cases {
			if c.Status != domain.DiffStatusAdded {
				t.Fatalf("case %q status = %q, want %q", c.Case.MinorItem, c.Status, domain.DiffStatusAdded)
			}
			if c.Fingerprint == "" {
				t.Fatalf("case %q missing fingerprint", c.Case.MinorItem)
			}
		}
	})

	t.Run("base and head extracts added and modified cases while omitting unchanged and deleted", func(t *testing.T) {
		got, err := differ.Diff([]DiffSourcePair{
			{
				Name: "scenarios/web-ui.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(headMarkdown),
			},
		})
		if err != nil {
			t.Fatalf("Diff() unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d sources, want 1", len(got))
		}
		if got[0].Name != "scenarios/web-ui.md" {
			t.Fatalf("source name = %q, want %q", got[0].Name, "scenarios/web-ui.md")
		}
		if len(got[0].Cases) != 2 {
			t.Fatalf("got %d diff cases, want 2: %#v", len(got[0].Cases), got[0].Cases)
		}

		added := got[0].Cases[0]
		if added.Status != domain.DiffStatusAdded || added.Case.MinorItem != "Added Case" {
			t.Fatalf("first diff case = %#v, want Added Case (added)", added)
		}
		modified := got[0].Cases[1]
		if modified.Status != domain.DiffStatusModified || modified.Case.MinorItem != "Run" {
			t.Fatalf("second diff case = %#v, want Run (modified)", modified)
		}
		if !reflect.DeepEqual(modified.Case.ValidationSteps, []string{"Run command with --json"}) {
			t.Fatalf("modified steps = %#v", modified.Case.ValidationSteps)
		}
		if !reflect.DeepEqual(modified.Case.Checkpoints, []string{"* [ ] Exit code is 0", "* [ ] JSON is valid"}) {
			t.Fatalf("modified checkpoints = %#v", modified.Case.Checkpoints)
		}
	})

	t.Run("zero diff returns empty slice", func(t *testing.T) {
		got, err := differ.Diff([]DiffSourcePair{
			{
				Name: "scenarios/same.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(baseMarkdown),
			},
		})
		if err != nil {
			t.Fatalf("Diff() unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("Diff() = %#v, want empty", got)
		}
	})

	t.Run("multiple pairs omit unchanged files", func(t *testing.T) {
		got, err := differ.Diff([]DiffSourcePair{
			{
				Name: "scenarios/unchanged.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(baseMarkdown),
			},
			{
				Name: "scenarios/changed.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(headMarkdown),
			},
		})
		if err != nil {
			t.Fatalf("Diff() unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].Name != "scenarios/changed.md" {
			t.Fatalf("Diff() = %#v, want only scenarios/changed.md", got)
		}
	})
}

func TestPRCommentDiffer_ErrorsAndValidation(t *testing.T) {
	validMarkdown := `## Major
### Medium
#### Case
1. Step
* [ ] Check
`
	invalidMarkdown := `## Major
### Medium
#### Broken Case
1. Missing checkpoint
`

	t.Run("empty pairs returns error", func(t *testing.T) {
		differ := NewPRCommentDiffer(&realParserAdapter{})
		if _, err := differ.Diff(nil); err == nil {
			t.Fatalf("expected error for empty pairs")
		}
	})

	t.Run("nil head reader returns error", func(t *testing.T) {
		differ := NewPRCommentDiffer(&realParserAdapter{})
		if _, err := differ.Diff([]DiffSourcePair{{Name: "notes.md", Head: nil}}); err == nil {
			t.Fatalf("expected error for nil head reader")
		}
	})

	t.Run("invalid head markdown returns ValidationError", func(t *testing.T) {
		differ := NewPRCommentDiffer(&realParserAdapter{})
		_, err := differ.Diff([]DiffSourcePair{
			{Name: "notes.md", Base: strings.NewReader(validMarkdown), Head: strings.NewReader(invalidMarkdown)},
		})
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
		if len(validationErr.Diagnostics) == 0 || validationErr.Diagnostics[0].Rule != domain.RuleMissingCheckpoints {
			t.Fatalf("unexpected diagnostics: %+v", validationErr.Diagnostics)
		}
	})

	t.Run("invalid base markdown returns ValidationError", func(t *testing.T) {
		differ := NewPRCommentDiffer(&realParserAdapter{})
		_, err := differ.Diff([]DiffSourcePair{
			{Name: "notes.md", Base: strings.NewReader(invalidMarkdown), Head: strings.NewReader(validMarkdown)},
		})
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError for invalid base, got %v", err)
		}
		if len(validationErr.Diagnostics) == 0 || validationErr.Diagnostics[0].Rule != domain.RuleMissingCheckpoints {
			t.Fatalf("unexpected diagnostics: %+v", validationErr.Diagnostics)
		}
	})

	t.Run("parser error propagates", func(t *testing.T) {
		differ := NewPRCommentDiffer(&mockCaseParser{err: errors.New("read failed")})
		_, err := differ.Diff([]DiffSourcePair{
			{Name: "notes.md", Base: strings.NewReader(""), Head: strings.NewReader("")},
		})
		if err == nil || !strings.Contains(err.Error(), "read failed") {
			t.Fatalf("expected wrapped parser error, got %v", err)
		}
	})
}
