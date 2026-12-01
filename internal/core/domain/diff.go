package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"path"
	"slices"
	"strconv"
	"strings"
)

// DiffStatus describes why a test case appears in a base-versus-head diff.
type DiffStatus string

const (
	// DiffStatusAdded indicates a case that was not present at that occurrence in the base input.
	DiffStatusAdded DiffStatus = "added"
	// DiffStatusModified indicates a case whose steps or checkpoints changed from the base input.
	DiffStatusModified DiffStatus = "modified"
)

// CaseKey identifies a test case by its three-level heading hierarchy.
type CaseKey struct {
	MajorItem  string
	MediumItem string
	MinorItem  string
}

// SourceCases groups parsed cases under their source path.
type SourceCases struct {
	Name  string
	Cases []Case
}

// DiffCase pairs a changed or added case with its diff status and deterministic fingerprint.
type DiffCase struct {
	Case        Case
	Status      DiffStatus
	Fingerprint string
}

// DiffSource groups diffed cases under their head source path.
type DiffSource struct {
	Name  string
	Cases []DiffCase
}

// NormalizeSourcePath canonicalizes a source path so equivalent path spellings match.
func NormalizeSourcePath(name string) string {
	slashPath := strings.ReplaceAll(name, "\\", "/")
	cleaned := path.Clean(slashPath)
	if cleaned == "." {
		return ""
	}
	return strings.TrimPrefix(cleaned, "./")
}

// CaseFingerprint computes a short, deterministic hex identifier for a case at a source occurrence.
func CaseFingerprint(sourceName string, occurrence int, aCase Case) string {
	h := sha256.New()
	writeLengthPrefixedField(h, "casemd:case:v1")
	writeLengthPrefixedField(h, NormalizeSourcePath(sourceName))
	writeLengthPrefixedField(h, strconv.Itoa(occurrence))
	writeLengthPrefixedField(h, aCase.MajorItem)
	writeLengthPrefixedField(h, aCase.MediumItem)
	writeLengthPrefixedField(h, aCase.MinorItem)
	writeLengthPrefixedField(h, strconv.Itoa(len(aCase.ValidationSteps)))
	for _, step := range aCase.ValidationSteps {
		writeLengthPrefixedField(h, step)
	}
	writeLengthPrefixedField(h, strconv.Itoa(len(aCase.Checkpoints)))
	for _, checkpoint := range aCase.Checkpoints {
		writeLengthPrefixedField(h, checkpoint)
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum[:8])
}

func writeLengthPrefixedField(h hash.Hash, value string) {
	_, _ = h.Write([]byte(strconv.Itoa(len(value))))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write([]byte(value))
	_, _ = h.Write([]byte("\n"))
}

// DiffSources compares base and head sources by normalized path and heading hierarchy,
// returning added and modified cases in head order while omitting unchanged and deleted cases.
func DiffSources(base, head []SourceCases) []DiffSource {
	baseIndex := indexBaseSources(base)
	var diffSources []DiffSource

	for _, headSource := range head {
		baseByKey := baseIndex[NormalizeSourcePath(headSource.Name)]
		seen := make(map[CaseKey]int)
		var diffCases []DiffCase

		for _, headCase := range headSource.Cases {
			key := caseKey(headCase)
			occ := seen[key]
			seen[key] = occ + 1

			baseMatches := baseByKey[key]
			if occ >= len(baseMatches) {
				diffCases = append(diffCases, DiffCase{
					Case:        headCase,
					Status:      DiffStatusAdded,
					Fingerprint: CaseFingerprint(headSource.Name, occ, headCase),
				})
				continue
			}

			if !casesEqual(baseMatches[occ], headCase) {
				diffCases = append(diffCases, DiffCase{
					Case:        headCase,
					Status:      DiffStatusModified,
					Fingerprint: CaseFingerprint(headSource.Name, occ, headCase),
				})
			}
		}

		if len(diffCases) > 0 {
			diffSources = append(diffSources, DiffSource{
				Name:  headSource.Name,
				Cases: diffCases,
			})
		}
	}

	return diffSources
}

func indexBaseSources(base []SourceCases) map[string]map[CaseKey][]Case {
	index := make(map[string]map[CaseKey][]Case, len(base))
	for _, src := range base {
		norm := NormalizeSourcePath(src.Name)
		byKey := index[norm]
		if byKey == nil {
			byKey = make(map[CaseKey][]Case, len(src.Cases))
			index[norm] = byKey
		}
		for _, aCase := range src.Cases {
			key := caseKey(aCase)
			byKey[key] = append(byKey[key], aCase)
		}
	}
	return index
}

func caseKey(aCase Case) CaseKey {
	return CaseKey{
		MajorItem:  aCase.MajorItem,
		MediumItem: aCase.MediumItem,
		MinorItem:  aCase.MinorItem,
	}
}

func casesEqual(a, b Case) bool {
	return a.MajorItem == b.MajorItem &&
		a.MediumItem == b.MediumItem &&
		a.MinorItem == b.MinorItem &&
		slices.Equal(a.ValidationSteps, b.ValidationSteps) &&
		slices.Equal(a.Checkpoints, b.Checkpoints)
}
