package app

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/9renpoto/casemd/internal/core/domain"
)

func TestNormalizeCheckpointText(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "unchecked task list marker",
			raw:  "* [ ] Confirm output",
			want: "Confirm output",
		},
		{
			name: "checked task list marker",
			raw:  "* [x] Already checked",
			want: "Already checked",
		},
		{
			name: "preserves inline code and mixed-width text",
			raw:  "  * [ ] `山田 Taro 01` と Done が表示される。  ",
			want: "`山田 Taro 01` と Done が表示される。",
		},
		{
			name: "plain text trimmed",
			raw:  "  plain checkpoint  ",
			want: "plain checkpoint",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeCheckpointText(tt.raw); got != tt.want {
				t.Fatalf("NormalizeCheckpointText(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestRenderPRComment(t *testing.T) {
	caseA := domain.Case{
		MajorItem:       "Setup",
		MediumItem:      "Environment",
		MinorItem:       "Dependencies",
		ValidationSteps: []string{"Install required packages", "Confirm default configurations"},
		Checkpoints:     []string{"* [x] Packages installed successfully", "* [ ] Defaults match specification"},
	}
	caseB := domain.Case{
		MajorItem:       "Run",
		MediumItem:      "CLI",
		MinorItem:       "Export",
		ValidationSteps: []string{"Run export"},
		Checkpoints:     []string{"* [ ] CSV file exists"},
	}

	t.Run("zero diff nil sources", func(t *testing.T) {
		res := RenderPRComment(nil, PRCommentOptions{})
		if res.HasDiff {
			t.Fatalf("HasDiff = true, want false")
		}
		if res.CaseCount != 0 || res.CheckpointCount != 0 || res.CheckedCount != 0 {
			t.Fatalf("unexpected counts: %+v", res)
		}
		wantBody := "<!-- casemd:pr-comment:v1 key=\"default\" -->\n## Test Cases\n\nNo added or modified test cases compared to the base branch.\n"
		if res.Body != wantBody {
			t.Fatalf("Body =\n%s\nwant:\n%s", res.Body, wantBody)
		}
	})

	t.Run("custom key and whitespace key fallback", func(t *testing.T) {
		custom := RenderPRComment(nil, PRCommentOptions{Key: "web-ui"})
		if !strings.HasPrefix(custom.Body, "<!-- casemd:pr-comment:v1 key=\"web-ui\" -->\n") {
			t.Fatalf("unexpected custom key header: %q", custom.Body)
		}

		blank := RenderPRComment(nil, PRCommentOptions{Key: "   "})
		if !strings.HasPrefix(blank.Body, "<!-- casemd:pr-comment:v1 key=\"default\" -->\n") {
			t.Fatalf("unexpected default fallback header: %q", blank.Body)
		}
	})

	t.Run("single file and single case resets source checked markers", func(t *testing.T) {
		fp := domain.CaseFingerprint("scenarios/web-ui.md", 0, caseA)
		res := RenderPRComment([]domain.DiffSource{
			{
				Name: "./scenarios/web-ui.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fp},
				},
			},
		}, PRCommentOptions{})

		if !res.HasDiff || res.CaseCount != 1 || res.CheckpointCount != 2 || res.CheckedCount != 0 {
			t.Fatalf("unexpected result metadata: %+v", res)
		}

		want := "<!-- casemd:pr-comment:v1 key=\"default\" -->\n" +
			"## Test Cases\n\n" +
			"Progress: 0 / 2 checkpoints (1 case)\n\n" +
			"### `scenarios/web-ui.md`\n\n" +
			"#### Setup > Environment > Dependencies\n" +
			"<!-- casemd:case hash=\"" + fp + "\" -->\n" +
			"1. Install required packages\n" +
			"2. Confirm default configurations\n\n" +
			"- [ ] Packages installed successfully\n" +
			"- [ ] Defaults match specification\n"

		if res.Body != want {
			t.Fatalf("Body =\n%s\nwant:\n%s", res.Body, want)
		}
	})

	t.Run("singular checkpoint and plural cases formatting", func(t *testing.T) {
		single := RenderPRComment([]domain.DiffSource{
			{
				Name: "a.md",
				Cases: []domain.DiffCase{
					{Case: caseB, Status: domain.DiffStatusAdded, Fingerprint: "0123456789abcdef"},
				},
			},
		}, PRCommentOptions{})
		if !strings.Contains(single.Body, "Progress: 0 / 1 checkpoint (1 case)\n") {
			t.Fatalf("missing singular checkpoint summary in:\n%s", single.Body)
		}

		multi := RenderPRComment([]domain.DiffSource{
			{
				Name: "a.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: "1111111111111111"},
				},
			},
			{
				Name: "b.md",
				Cases: []domain.DiffCase{
					{Case: caseB, Status: domain.DiffStatusModified, Fingerprint: "2222222222222222"},
				},
			},
		}, PRCommentOptions{})
		if !multi.HasDiff || multi.CaseCount != 2 || multi.CheckpointCount != 3 || multi.CheckedCount != 0 {
			t.Fatalf("unexpected multi counts: %+v", multi)
		}
		if !strings.Contains(multi.Body, "Progress: 0 / 3 checkpoints (2 cases)\n") {
			t.Fatalf("missing plural progress summary in:\n%s", multi.Body)
		}
		if !strings.Contains(multi.Body, "### `a.md`\n") || !strings.Contains(multi.Body, "### `b.md`\n") {
			t.Fatalf("missing file sections in:\n%s", multi.Body)
		}
	})
}

func TestParseExistingPRCommentCheckboxesAndMerge(t *testing.T) {
	caseA := domain.Case{
		MajorItem:       "Setup",
		MediumItem:      "Environment",
		MinorItem:       "Dependencies",
		ValidationSteps: []string{"Install packages"},
		Checkpoints:     []string{"* [ ] Packages installed", "* [ ] Defaults match"},
	}
	caseB := domain.Case{
		MajorItem:       "Run",
		MediumItem:      "CLI",
		MinorItem:       "Export",
		ValidationSteps: []string{"Run export"},
		Checkpoints:     []string{"* [ ] File exists"},
	}
	fpA := domain.CaseFingerprint("notes.md", 0, caseA)
	fpB := domain.CaseFingerprint("notes.md", 0, caseB)

	t.Run("parses uppercase X and asterisk checkboxes per hash", func(t *testing.T) {
		body := strings.Join([]string{
			`<!-- casemd:pr-comment:v1 key="default" -->`,
			`## Test Cases`,
			``,
			`#### Setup > Environment > Dependencies`,
			`<!-- casemd:case hash="` + fpA + `" -->`,
			`1. Install packages`,
			``,
			`- [X] Packages installed`,
			`* [ ] Defaults match`,
			``,
			`#### Run > CLI > Export`,
			`<!-- casemd:case hash="` + fpB + `" -->`,
			`1. Run export`,
			``,
			`* [x] File exists`,
		}, "\n")

		got := ParseExistingPRCommentCheckboxes(body)
		want := map[string][]bool{
			fpA: {true, false},
			fpB: {true},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseExistingPRCommentCheckboxes() = %#v, want %#v", got, want)
		}
	})

	t.Run("round-trip preserves checked state on unchanged cases and resets modified case", func(t *testing.T) {
		initial := RenderPRComment([]domain.DiffSource{
			{
				Name: "notes.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fpA},
					{Case: caseB, Status: domain.DiffStatusAdded, Fingerprint: fpB},
				},
			},
		}, PRCommentOptions{})

		checkedBody := strings.Replace(initial.Body, "- [ ] Packages installed", "- [x] Packages installed", 1)
		checkedBody = strings.Replace(checkedBody, "- [ ] File exists", "- [x] File exists", 1)

		caseBModified := caseB
		caseBModified.ValidationSteps = []string{"Run export with --json"}
		fpBModified := domain.CaseFingerprint("notes.md", 0, caseBModified)

		rerendered := RenderPRComment([]domain.DiffSource{
			{
				Name: "notes.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fpA},
					{Case: caseBModified, Status: domain.DiffStatusModified, Fingerprint: fpBModified},
				},
			},
		}, PRCommentOptions{ExistingComment: checkedBody})

		if rerendered.CheckedCount != 1 || rerendered.CheckpointCount != 3 || rerendered.CaseCount != 2 {
			t.Fatalf("unexpected merged counts: %+v", rerendered)
		}
		if !strings.Contains(rerendered.Body, "Progress: 1 / 3 checkpoints (2 cases)\n") {
			t.Fatalf("unexpected progress line in:\n%s", rerendered.Body)
		}
		if !strings.Contains(rerendered.Body, "- [x] Packages installed\n- [ ] Defaults match\n") {
			t.Fatalf("unchanged case did not preserve checkbox states:\n%s", rerendered.Body)
		}
		if !strings.Contains(rerendered.Body, "- [ ] File exists\n") {
			t.Fatalf("modified case did not reset checkbox state:\n%s", rerendered.Body)
		}
	})

	t.Run("adding new case preserves existing checked case", func(t *testing.T) {
		existing := "#### Setup > Environment > Dependencies\n<!-- casemd:case hash=\"" + fpA + "\" -->\n1. Install packages\n\n- [x] Packages installed\n- [x] Defaults match\n"
		rerendered := RenderPRComment([]domain.DiffSource{
			{
				Name: "notes.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fpA},
					{Case: caseB, Status: domain.DiffStatusAdded, Fingerprint: fpB},
				},
			},
		}, PRCommentOptions{ExistingComment: existing})

		if rerendered.CheckedCount != 2 || rerendered.CheckpointCount != 3 {
			t.Fatalf("unexpected counts after adding new case: %+v", rerendered)
		}
		if !strings.Contains(rerendered.Body, "- [ ] File exists\n") {
			t.Fatalf("new case should start unchecked:\n%s", rerendered.Body)
		}
	})

	t.Run("mismatched checkbox count under matching hash safely resets case", func(t *testing.T) {
		tampered := "<!-- casemd:case hash=\"" + fpA + "\" -->\n- [x] Packages installed\n"
		rerendered := RenderPRComment([]domain.DiffSource{
			{
				Name: "notes.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fpA},
				},
			},
		}, PRCommentOptions{ExistingComment: tampered})

		if rerendered.CheckedCount != 0 {
			t.Fatalf("CheckedCount = %d, want 0 when existing checkbox count mismatches", rerendered.CheckedCount)
		}
		if strings.Contains(rerendered.Body, "- [x]") {
			t.Fatalf("expected all checkboxes unchecked on count mismatch:\n%s", rerendered.Body)
		}
	})

	t.Run("malformed or unrelated existing comment falls back cleanly", func(t *testing.T) {
		rerendered := RenderPRComment([]domain.DiffSource{
			{
				Name: "notes.md",
				Cases: []domain.DiffCase{
					{Case: caseA, Status: domain.DiffStatusAdded, Fingerprint: fpA},
				},
			},
		}, PRCommentOptions{ExistingComment: "Some random PR comment\n- [x] Unrelated task\n"})

		if rerendered.CheckedCount != 0 {
			t.Fatalf("CheckedCount = %d, want 0", rerendered.CheckedCount)
		}
	})
}

func TestPRCommentGenerator_Generate(t *testing.T) {
	baseMarkdown := `## Setup
### Environment
#### Existing
1. Step 1
* [ ] Check 1
`
	headMarkdown := `## Setup
### Environment
#### Existing
1. Step 1
* [ ] Check 1

#### New Case
1. Run command
* [x] Output matches
`

	generator := NewPRCommentGenerator(&realParserAdapter{})

	t.Run("end-to-end diff render and json serialization", func(t *testing.T) {
		first, err := generator.Generate([]DiffSourcePair{
			{
				Name: "scenarios/app.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(headMarkdown),
			},
		}, PRCommentOptions{Key: "smoke"})
		if err != nil {
			t.Fatalf("Generate() unexpected error: %v", err)
		}
		if !first.HasDiff || first.CaseCount != 1 || first.CheckpointCount != 1 || first.CheckedCount != 0 {
			t.Fatalf("unexpected first result: %+v", first)
		}

		checked := strings.Replace(first.Body, "- [ ] Output matches", "- [x] Output matches", 1)
		second, err := generator.Generate([]DiffSourcePair{
			{
				Name: "scenarios/app.md",
				Base: strings.NewReader(baseMarkdown),
				Head: strings.NewReader(headMarkdown),
			},
		}, PRCommentOptions{Key: "smoke", ExistingComment: checked})
		if err != nil {
			t.Fatalf("Generate() second call unexpected error: %v", err)
		}
		if second.CheckedCount != 1 {
			t.Fatalf("second CheckedCount = %d, want 1", second.CheckedCount)
		}

		rawJSON, err := json.Marshal(second)
		if err != nil {
			t.Fatalf("json.Marshal() error: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(rawJSON, &decoded); err != nil {
			t.Fatalf("json.Unmarshal() error: %v", err)
		}
		for _, field := range []string{"has_diff", "case_count", "checkpoint_count", "checked_count", "body"} {
			if _, ok := decoded[field]; !ok {
				t.Fatalf("JSON output missing field %q: %s", field, string(rawJSON))
			}
		}
	})

	t.Run("invalid markdown returns ValidationError", func(t *testing.T) {
		_, err := generator.Generate([]DiffSourcePair{
			{
				Name: "scenarios/bad.md",
				Head: strings.NewReader("## Setup\n### Environment\n#### Missing\n"),
			},
		}, PRCommentOptions{})
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
	})

	t.Run("rejects unsafe keys", func(t *testing.T) {
		for _, badKey := range []string{"bad\"key", "bad-->key", "bad\nkey", "bad\rkey"} {
			_, err := generator.Generate([]DiffSourcePair{
				{Name: "scenarios/app.md", Head: strings.NewReader(headMarkdown)},
			}, PRCommentOptions{Key: badKey})
			if err == nil {
				t.Fatalf("expected error for key %q", badKey)
			}
		}
	})
}
