package app

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/9renpoto/casemd/internal/core/domain"
)

// DefaultPRCommentKey is used to identify the PR comment when no explicit key is supplied.
const DefaultPRCommentKey = "default"

var (
	sourceTaskPrefixRegex = regexp.MustCompile(`^\*\s+\[[ xX]\]\s+`)
	caseHashMarkerRegex   = regexp.MustCompile(`^\s*<!--\s*casemd:case\s+hash="([0-9a-f]+)"\s*-->\s*$`)
	markdownHeadingRegex  = regexp.MustCompile(`^\s*#{1,6}\s+`)
	commentCheckboxRegex  = regexp.MustCompile(`^\s*[-*]\s+\[([ xX])\]\s+`)
)

// PRCommentOptions configures PR comment rendering and checkbox state preservation.
type PRCommentOptions struct {
	Key             string
	ExistingComment string
}

// PRCommentResult holds the rendered PR checklist comment and summary counts.
type PRCommentResult struct {
	HasDiff         bool   `json:"has_diff"`
	CaseCount       int    `json:"case_count"`
	CheckpointCount int    `json:"checkpoint_count"`
	CheckedCount    int    `json:"checked_count"`
	Body            string `json:"body"`
}

// PRCommentGenerator orchestrates base-versus-head diffing and PR checklist comment rendering.
type PRCommentGenerator struct {
	differ *PRCommentDiffer
}

// NewPRCommentGenerator wires a PRCommentGenerator with the shared Markdown parser.
func NewPRCommentGenerator(parser MarkdownParser) *PRCommentGenerator {
	return &PRCommentGenerator{differ: NewPRCommentDiffer(parser)}
}

// Generate validates sources, extracts added or modified cases, and renders a PR checklist comment.
func (g *PRCommentGenerator) Generate(pairs []DiffSourcePair, opts PRCommentOptions) (PRCommentResult, error) {
	if err := validatePRCommentKey(opts.Key); err != nil {
		return PRCommentResult{}, err
	}

	diffSources, err := g.differ.Diff(pairs)
	if err != nil {
		return PRCommentResult{}, err
	}

	return RenderPRComment(diffSources, opts), nil
}

func validatePRCommentKey(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if strings.ContainsAny(trimmed, "\n\r\"") || strings.Contains(trimmed, "-->") {
		return fmt.Errorf("invalid PR comment key %q: must not contain quotes, newlines, or -->", raw)
	}
	return nil
}

// NormalizeCheckpointText strips any source Markdown task-list marker and trims surrounding whitespace.
func NormalizeCheckpointText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	return strings.TrimSpace(sourceTaskPrefixRegex.ReplaceAllString(trimmed, ""))
}

// ParseExistingPRCommentCheckboxes extracts ordered checkbox states keyed by hidden case fingerprint markers.
func ParseExistingPRCommentCheckboxes(body string) map[string][]bool {
	states := make(map[string][]bool)
	if strings.TrimSpace(body) == "" {
		return states
	}

	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	currentHash := ""
	for _, line := range strings.Split(normalized, "\n") {
		if matches := caseHashMarkerRegex.FindStringSubmatch(line); len(matches) == 2 {
			currentHash = matches[1]
			if _, exists := states[currentHash]; !exists {
				states[currentHash] = []bool{}
			}
			continue
		}
		if markdownHeadingRegex.MatchString(line) {
			currentHash = ""
			continue
		}
		if currentHash == "" {
			continue
		}
		if matches := commentCheckboxRegex.FindStringSubmatch(line); len(matches) == 2 {
			checked := strings.EqualFold(matches[1], "x")
			states[currentHash] = append(states[currentHash], checked)
		}
	}

	return states
}

// RenderPRComment formats diffed test cases into a single GitHub PR checklist comment,
// restoring checked states from an existing comment when a case fingerprint matches.
func RenderPRComment(sources []domain.DiffSource, opts PRCommentOptions) PRCommentResult {
	key := strings.TrimSpace(opts.Key)
	if key == "" {
		key = DefaultPRCommentKey
	}

	if len(sources) == 0 {
		body := fmt.Sprintf("<!-- casemd:pr-comment:v1 key=%q -->\n## Test Cases\n\nNo added or modified test cases compared to the base branch.\n", key)
		return PRCommentResult{
			HasDiff: false,
			Body:    body,
		}
	}

	existing := ParseExistingPRCommentCheckboxes(opts.ExistingComment)
	caseCount := 0
	checkpointCount := 0
	checkedCount := 0
	resolvedStates := make([][][]bool, len(sources))

	for i, src := range sources {
		resolvedStates[i] = make([][]bool, len(src.Cases))
		for j, dc := range src.Cases {
			caseCount++
			nCheckpoints := len(dc.Case.Checkpoints)
			checkpointCount += nCheckpoints

			caseStates := make([]bool, nCheckpoints)
			if prev, ok := existing[dc.Fingerprint]; ok && len(prev) == nCheckpoints {
				copy(caseStates, prev)
				for _, checked := range caseStates {
					if checked {
						checkedCount++
					}
				}
			}
			resolvedStates[i][j] = caseStates
		}
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "<!-- casemd:pr-comment:v1 key=%q -->\n", key)
	builder.WriteString("## Test Cases\n\n")
	fmt.Fprintf(
		&builder,
		"Progress: %d / %d %s (%d %s)\n",
		checkedCount,
		checkpointCount,
		pluralize(checkpointCount, "checkpoint", "checkpoints"),
		caseCount,
		pluralize(caseCount, "case", "cases"),
	)

	for i, src := range sources {
		displayPath := domain.NormalizeSourcePath(src.Name)
		if displayPath == "" {
			displayPath = src.Name
		}
		fmt.Fprintf(&builder, "\n### `%s`\n", displayPath)

		for j, dc := range src.Cases {
			fmt.Fprintf(&builder, "\n#### %s > %s > %s\n", dc.Case.MajorItem, dc.Case.MediumItem, dc.Case.MinorItem)
			fmt.Fprintf(&builder, "<!-- casemd:case hash=%q -->\n", dc.Fingerprint)
			for stepIdx, step := range dc.Case.ValidationSteps {
				fmt.Fprintf(&builder, "%d. %s\n", stepIdx+1, step)
			}
			builder.WriteByte('\n')
			for cpIdx, rawCheckpoint := range dc.Case.Checkpoints {
				mark := " "
				if resolvedStates[i][j][cpIdx] {
					mark = "x"
				}
				fmt.Fprintf(&builder, "- [%s] %s\n", mark, NormalizeCheckpointText(rawCheckpoint))
			}
		}
	}

	return PRCommentResult{
		HasDiff:         true,
		CaseCount:       caseCount,
		CheckpointCount: checkpointCount,
		CheckedCount:    checkedCount,
		Body:            builder.String(),
	}
}

func pluralize(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
