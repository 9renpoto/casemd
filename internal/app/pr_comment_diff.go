package app

import (
	"fmt"
	"io"

	"github.com/9renpoto/casemd/internal/core/domain"
)

// DiffSourcePair pairs a Markdown source path with its optional base reader and required head reader.
type DiffSourcePair struct {
	Name string
	Base io.Reader
	Head io.Reader
}

// PRCommentDiffer validates base and head Markdown inputs and extracts added or modified cases.
type PRCommentDiffer struct {
	parser MarkdownParser
}

// NewPRCommentDiffer wires a PRCommentDiffer with the shared Markdown parser.
func NewPRCommentDiffer(parser MarkdownParser) *PRCommentDiffer {
	return &PRCommentDiffer{parser: parser}
}

// Diff parses and validates all pairs, then returns only added and modified cases.
func (d *PRCommentDiffer) Diff(pairs []DiffSourcePair) ([]domain.DiffSource, error) {
	if len(pairs) == 0 {
		return nil, fmt.Errorf("no sources provided")
	}

	baseSources := make([]domain.SourceCases, 0, len(pairs))
	headSources := make([]domain.SourceCases, 0, len(pairs))
	var diagnostics []domain.Diagnostic

	for _, pair := range pairs {
		if pair.Head == nil {
			return nil, fmt.Errorf("head source %s is nil", pair.Name)
		}

		if pair.Base != nil {
			baseCases, baseDiagnostics, err := d.parseSide(pair.Name, pair.Base)
			if err != nil {
				return nil, err
			}
			diagnostics = append(diagnostics, baseDiagnostics...)
			baseSources = append(baseSources, domain.SourceCases{Name: pair.Name, Cases: baseCases})
		}

		headCases, headDiagnostics, err := d.parseSide(pair.Name, pair.Head)
		if err != nil {
			return nil, err
		}
		diagnostics = append(diagnostics, headDiagnostics...)
		headSources = append(headSources, domain.SourceCases{Name: pair.Name, Cases: headCases})
	}

	if len(diagnostics) > 0 {
		return nil, &ValidationError{Diagnostics: diagnostics}
	}

	return domain.DiffSources(baseSources, headSources), nil
}

func (d *PRCommentDiffer) parseSide(name string, r io.Reader) ([]domain.Case, []domain.Diagnostic, error) {
	cases, diagnostics, err := d.parser.ParseWithDiagnostics(name, r)
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", name, err)
	}
	return cases, diagnostics, nil
}
