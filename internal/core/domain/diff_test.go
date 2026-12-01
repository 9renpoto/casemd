package domain

import (
	"reflect"
	"regexp"
	"testing"
)

func TestNormalizeSourcePath(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "relative path without dot prefix",
			input: "scenarios/web-ui.md",
			want:  "scenarios/web-ui.md",
		},
		{
			name:  "leading dot slash stripped",
			input: "./scenarios/web-ui.md",
			want:  "scenarios/web-ui.md",
		},
		{
			name:  "backslashes normalized to forward slashes",
			input: `scenarios\web-ui.md`,
			want:  "scenarios/web-ui.md",
		},
		{
			name:  "nested dot segments cleaned",
			input: `./docs/../scenarios/./nested/suite.md`,
			want:  "scenarios/nested/suite.md",
		},
		{
			name:  "root dot cleans to empty",
			input: ".",
			want:  "",
		},
		{
			name:  "empty stays empty",
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeSourcePath(tt.input); got != tt.want {
				t.Fatalf("NormalizeSourcePath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestCaseFingerprint(t *testing.T) {
	baseCase := Case{
		MajorItem:       "Setup",
		MediumItem:      "Environment",
		MinorItem:       "Dependencies",
		ValidationSteps: []string{"Install packages", "Verify defaults"},
		Checkpoints:     []string{"* [ ] Packages installed", "* [ ] Defaults match"},
	}

	fp := CaseFingerprint("scenarios/web-ui.md", 0, baseCase)
	if matched, _ := regexp.MatchString(`^[0-9a-f]{16}$`, fp); !matched {
		t.Fatalf("CaseFingerprint() = %q, want 16 lowercase hex chars", fp)
	}

	// Deterministic across repeated calls and normalized source paths.
	if got := CaseFingerprint("scenarios/web-ui.md", 0, baseCase); got != fp {
		t.Fatalf("CaseFingerprint() not deterministic: %q vs %q", got, fp)
	}
	if got := CaseFingerprint("./scenarios/web-ui.md", 0, baseCase); got != fp {
		t.Fatalf("normalized dot-slash path changed fingerprint: %q vs %q", got, fp)
	}
	if got := CaseFingerprint(`scenarios\web-ui.md`, 0, baseCase); got != fp {
		t.Fatalf("normalized backslash path changed fingerprint: %q vs %q", got, fp)
	}

	// Sensitive to every identifying field.
	mutations := []struct {
		name       string
		source     string
		occurrence int
		mutate     func(Case) Case
	}{
		{
			name:   "source name",
			source: "scenarios/other.md",
			mutate: func(c Case) Case { return c },
		},
		{
			name:       "occurrence index",
			source:     "scenarios/web-ui.md",
			occurrence: 1,
			mutate:     func(c Case) Case { return c },
		},
		{
			name:   "major heading",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case { c.MajorItem = "Other"; return c },
		},
		{
			name:   "medium heading",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case { c.MediumItem = "Other"; return c },
		},
		{
			name:   "minor heading",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case { c.MinorItem = "Other"; return c },
		},
		{
			name:   "step text",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case { c.ValidationSteps = []string{"Install packages", "Changed"}; return c },
		},
		{
			name:   "step order",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case {
				c.ValidationSteps = []string{"Verify defaults", "Install packages"}
				return c
			},
		},
		{
			name:   "checkpoint text",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case { c.Checkpoints = []string{"* [ ] Packages installed", "* [ ] Changed"}; return c },
		},
		{
			name:   "checkpoint order",
			source: "scenarios/web-ui.md",
			mutate: func(c Case) Case {
				c.Checkpoints = []string{"* [ ] Defaults match", "* [ ] Packages installed"}
				return c
			},
		},
	}

	for _, tc := range mutations {
		t.Run("sensitive to "+tc.name, func(t *testing.T) {
			got := CaseFingerprint(tc.source, tc.occurrence, tc.mutate(baseCase))
			if got == fp {
				t.Fatalf("fingerprint collided after changing %s: %q", tc.name, got)
			}
		})
	}

	t.Run("resistant to step boundary collision", func(t *testing.T) {
		single := Case{
			MajorItem:       "A",
			MediumItem:      "B",
			MinorItem:       "C",
			ValidationSteps: []string{"a\nb"},
			Checkpoints:     []string{"* [ ] ok"},
		}
		split := Case{
			MajorItem:       "A",
			MediumItem:      "B",
			MinorItem:       "C",
			ValidationSteps: []string{"a", "b"},
			Checkpoints:     []string{"* [ ] ok"},
		}
		if CaseFingerprint("a.md", 0, single) == CaseFingerprint("a.md", 0, split) {
			t.Fatalf("expected distinct fingerprints for single multiline step vs two steps")
		}
	})

	t.Run("resistant to heading boundary collision", func(t *testing.T) {
		first := Case{
			MajorItem:       "a",
			MediumItem:      "b:c",
			MinorItem:       "d",
			ValidationSteps: []string{"1"},
			Checkpoints:     []string{"* [ ] ok"},
		}
		second := Case{
			MajorItem:       "a:b",
			MediumItem:      "c",
			MinorItem:       "d",
			ValidationSteps: []string{"1"},
			Checkpoints:     []string{"* [ ] ok"},
		}
		if CaseFingerprint("a.md", 0, first) == CaseFingerprint("a.md", 0, second) {
			t.Fatalf("expected distinct fingerprints across heading boundary splits")
		}
	})
}

func TestDiffSources(t *testing.T) {
	caseA := Case{
		MajorItem:       "Setup",
		MediumItem:      "Env",
		MinorItem:       "Deps",
		ValidationSteps: []string{"Install", "Verify"},
		Checkpoints:     []string{"* [ ] Installed", "* [ ] Verified"},
	}
	caseB := Case{
		MajorItem:       "Run",
		MediumItem:      "CLI",
		MinorItem:       "Export",
		ValidationSteps: []string{"Run export"},
		Checkpoints:     []string{"* [ ] File exists"},
	}
	caseC := Case{
		MajorItem:       "Cleanup",
		MediumItem:      "Temp",
		MinorItem:       "Remove",
		ValidationSteps: []string{"Delete temp"},
		Checkpoints:     []string{"* [ ] Clean"},
	}

	tests := []struct {
		name     string
		base     []SourceCases
		head     []SourceCases
		want     []DiffSource
		checkFPs func(t *testing.T, got []DiffSource)
	}{
		{
			name: "new file includes all cases as added",
			base: nil,
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{Case: caseA, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("notes.md", 0, caseA)},
						{Case: caseB, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("notes.md", 0, caseB)},
					},
				},
			},
		},
		{
			name: "unchanged file is omitted",
			base: []SourceCases{{Name: "./notes.md", Cases: []Case{caseA, caseB}}},
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			want: nil,
		},
		{
			name: "added case in existing file",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA}}},
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{Case: caseB, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("notes.md", 0, caseB)},
					},
				},
			},
		},
		{
			name: "modified step returns full case with all steps and checkpoints",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			head: []SourceCases{{
				Name: "notes.md",
				Cases: []Case{
					{
						MajorItem:       caseA.MajorItem,
						MediumItem:      caseA.MediumItem,
						MinorItem:       caseA.MinorItem,
						ValidationSteps: []string{"Install", "Configure", "Verify"},
						Checkpoints:     append([]string(nil), caseA.Checkpoints...),
					},
					caseB,
				},
			}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{
							Case: Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       caseA.MinorItem,
								ValidationSteps: []string{"Install", "Configure", "Verify"},
								Checkpoints:     caseA.Checkpoints,
							},
							Status: DiffStatusModified,
							Fingerprint: CaseFingerprint("notes.md", 0, Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       caseA.MinorItem,
								ValidationSteps: []string{"Install", "Configure", "Verify"},
								Checkpoints:     caseA.Checkpoints,
							}),
						},
					},
				},
			},
		},
		{
			name: "modified checkpoint returns full case with all steps and checkpoints",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA}}},
			head: []SourceCases{{
				Name: "notes.md",
				Cases: []Case{
					{
						MajorItem:       caseA.MajorItem,
						MediumItem:      caseA.MediumItem,
						MinorItem:       caseA.MinorItem,
						ValidationSteps: append([]string(nil), caseA.ValidationSteps...),
						Checkpoints:     []string{"* [ ] Installed", "* [ ] Verified", "* [ ] Logged"},
					},
				},
			}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{
							Case: Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       caseA.MinorItem,
								ValidationSteps: caseA.ValidationSteps,
								Checkpoints:     []string{"* [ ] Installed", "* [ ] Verified", "* [ ] Logged"},
							},
							Status: DiffStatusModified,
							Fingerprint: CaseFingerprint("notes.md", 0, Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       caseA.MinorItem,
								ValidationSteps: caseA.ValidationSteps,
								Checkpoints:     []string{"* [ ] Installed", "* [ ] Verified", "* [ ] Logged"},
							}),
						},
					},
				},
			},
		},
		{
			name: "deleted case is omitted",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseA}}},
			want: nil,
		},
		{
			name: "renamed heading treats old as deleted and new as added",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA}}},
			head: []SourceCases{{
				Name: "notes.md",
				Cases: []Case{
					{
						MajorItem:       caseA.MajorItem,
						MediumItem:      caseA.MediumItem,
						MinorItem:       "Dependencies Renamed",
						ValidationSteps: caseA.ValidationSteps,
						Checkpoints:     caseA.Checkpoints,
					},
				},
			}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{
							Case: Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       "Dependencies Renamed",
								ValidationSteps: caseA.ValidationSteps,
								Checkpoints:     caseA.Checkpoints,
							},
							Status: DiffStatusAdded,
							Fingerprint: CaseFingerprint("notes.md", 0, Case{
								MajorItem:       caseA.MajorItem,
								MediumItem:      caseA.MediumItem,
								MinorItem:       "Dependencies Renamed",
								ValidationSteps: caseA.ValidationSteps,
								Checkpoints:     caseA.Checkpoints,
							}),
						},
					},
				},
			},
		},
		{
			name: "reordered distinct unchanged cases are omitted",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseB}}},
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseB, caseA}}},
			want: nil,
		},
		{
			name: "duplicate keys matched by occurrence index",
			base: []SourceCases{{Name: "notes.md", Cases: []Case{caseA}}},
			head: []SourceCases{{Name: "notes.md", Cases: []Case{caseA, caseA}}},
			want: []DiffSource{
				{
					Name: "notes.md",
					Cases: []DiffCase{
						{Case: caseA, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("notes.md", 1, caseA)},
					},
				},
			},
			checkFPs: func(t *testing.T, got []DiffSource) {
				t.Helper()
				if got[0].Cases[0].Fingerprint == CaseFingerprint("notes.md", 0, caseA) {
					t.Fatalf("duplicate occurrence reused index 0 fingerprint")
				}
			},
		},
		{
			name: "multiple files omit unchanged and base-only deleted files while keeping head order",
			base: []SourceCases{
				{Name: "unchanged.md", Cases: []Case{caseA}},
				{Name: "deleted.md", Cases: []Case{caseC}},
				{Name: "changed.md", Cases: []Case{caseA}},
			},
			head: []SourceCases{
				{Name: "unchanged.md", Cases: []Case{caseA}},
				{Name: "changed.md", Cases: []Case{caseA, caseB}},
				{Name: "new.md", Cases: []Case{caseC}},
			},
			want: []DiffSource{
				{
					Name: "changed.md",
					Cases: []DiffCase{
						{Case: caseB, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("changed.md", 0, caseB)},
					},
				},
				{
					Name: "new.md",
					Cases: []DiffCase{
						{Case: caseC, Status: DiffStatusAdded, Fingerprint: CaseFingerprint("new.md", 0, caseC)},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DiffSources(tt.base, tt.head)
			if len(tt.want) == 0 {
				if len(got) != 0 {
					t.Fatalf("DiffSources() = %#v, want empty", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DiffSources() = %#v, want %#v", got, tt.want)
			}
			if tt.checkFPs != nil {
				tt.checkFPs(t, got)
			}
		})
	}
}
