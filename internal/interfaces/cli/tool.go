package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/9renpoto/casemd/internal/app"
	"github.com/9renpoto/casemd/internal/core/domain"
)

var (
	errMissingInput                = errors.New("missing required flag: --input; specify --input <file.md> (repeat for multiple files)")
	errMissingOutput               = errors.New("missing output destination; specify --csv-output <file.csv>, --spreadsheet-output <file.xlsx>, or --google-spreadsheet-title <title>; to check the format only, run casemd validate --input <file.md>")
	errMissingValidator            = errors.New("validation requested but validator is not configured")
	errMissingCSVConverter         = errors.New("csv output requested but converter is not configured")
	errMissingSpreadsheetConverter = errors.New("spreadsheet output requested but converter is not configured")
	errMissingGoogleConverter      = errors.New("Google Spreadsheet creation is unavailable; set GOOGLE_SHEETS_ACCESS_TOKEN to an OAuth access token with the https://www.googleapis.com/auth/spreadsheets scope and retry; check any initialization warning on standard error")
	errMissingPRCommentGenerator   = errors.New("PR comment generation requested but generator is not configured")
)

// Converter drives Markdown transformations from the CLI layer.
type Converter interface {
	Convert(sources []app.Source, output io.Writer) error
}

// Validator checks Markdown sources without producing artifacts.
type Validator interface {
	Validate(sources []app.Source) ([]domain.Diagnostic, error)
}

// GoogleSpreadsheetCreator drives Google Sheets creation from the CLI layer.
type GoogleSpreadsheetCreator interface {
	Create(ctx context.Context, title string, sources []app.Source) (string, error)
}

// PRCommentGenerator renders diff-based PR checklist comments from Markdown sources.
type PRCommentGenerator interface {
	Generate(pairs []app.DiffSourcePair, opts app.PRCommentOptions) (app.PRCommentResult, error)
}

// Tool represents the CLI adapter that receives user input and dispatches commands.
type Tool struct {
	stdout               io.Writer
	stderr               io.Writer
	validator            Validator
	csvConverter         Converter
	spreadsheetConverter Converter
	googleConverter      GoogleSpreadsheetCreator
	prCommentGenerator   PRCommentGenerator
}

// New creates a CLI tool with the provided output streams and conversion use case.
func New(stdout, stderr io.Writer, validator Validator, csvConverter, spreadsheetConverter Converter, googleConverter GoogleSpreadsheetCreator, prCommentGenerator PRCommentGenerator) *Tool {
	return &Tool{stdout: stdout, stderr: stderr, validator: validator, csvConverter: csvConverter, spreadsheetConverter: spreadsheetConverter, googleConverter: googleConverter, prCommentGenerator: prCommentGenerator}
}

// Run parses CLI arguments, validates required options, and executes the conversion pipeline.
func (t *Tool) Run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "validate":
			return t.runValidate(args[1:])
		case "pr-comment":
			return t.runPRComment(args[1:])
		}
	}
	return t.runConvert(args)
}

func (t *Tool) runValidate(args []string) error {
	fs := flag.NewFlagSet("casemd validate", flag.ContinueOnError)
	fs.SetOutput(t.stderr)

	var inputPaths multiValueFlag
	fs.Var(&inputPaths, "input", "Path to the Markdown source file (repeat flag for multiple files)")
	fs.Usage = func() {
		fmt.Fprintf(t.stderr, "Validate Markdown inspection sheets without generating output artifacts.\n\n")
		fmt.Fprintf(t.stderr, "Usage:\n  casemd validate --input <file> [--input <file> ...]\n\nFlags:\n")
		fs.PrintDefaults()
		printValidationHelp(t.stderr)
	}

	help, err := parseFlagSet(fs, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(inputPaths) == 0 {
		fs.Usage()
		return errMissingInput
	}

	inputs, err := readInputFiles([]string(inputPaths))
	if err != nil {
		return err
	}
	if err := t.validateInputs(inputs); err != nil {
		return err
	}
	_, err = fmt.Fprintf(t.stdout, "Validation passed: %d input file(s) conform to the casemd v1 format.\n", len(inputs))
	return err
}

func (t *Tool) runConvert(args []string) (err error) {
	fs := flag.NewFlagSet("casemd", flag.ContinueOnError)
	fs.SetOutput(t.stderr)

	var inputPaths multiValueFlag
	var csvOutputPath string
	var spreadsheetOutputPath string
	var googleSpreadsheetTitle string

	fs.Var(&inputPaths, "input", "Path to the Markdown source file (repeat flag for multiple files)")
	fs.StringVar(&csvOutputPath, "csv-output", "", "Path to the CSV destination file")
	fs.StringVar(&spreadsheetOutputPath, "spreadsheet-output", "", "Path to the spreadsheet destination file")
	fs.StringVar(&googleSpreadsheetTitle, "google-spreadsheet-title", "", "Title for the Google Spreadsheet to create")

	fs.Usage = func() {
		fmt.Fprintf(t.stderr, "casemd converts Markdown inspection sheets into CSV files, Excel workbooks, and Google Spreadsheets.\n\n")
		fmt.Fprintf(t.stderr, "Usage:\n  casemd --input <file> [--input <file> ...] <output flags>\n  casemd validate --input <file> [--input <file> ...]\n  casemd pr-comment --input <file> [--input <file> ...] [flags]\n  casemd serve [address]\n  casemd --version\n\nFlags:\n")
		fs.PrintDefaults()
		fmt.Fprint(t.stderr, "\nConversion:\n  Specify at least one output flag; multiple output formats may be requested together.\n  Each input becomes a separate XLSX worksheet. Existing output files are overwritten.\n  Google Sheets requires GOOGLE_SHEETS_ACCESS_TOKEN with the spreadsheets OAuth scope.\n\nExamples:\n  casemd --input notes.md --csv-output build/notes.csv\n  casemd --input notes.md --spreadsheet-output build/notes.xlsx\n  casemd validate --input notes.md\n  casemd pr-comment --base-dir /tmp/base --input notes.md --json\n\nWeb UI:\n  casemd serve defaults to :3000; set CASEMD_WEB_ADDR or pass an address.\n")
		printValidationHelp(t.stderr)
	}

	help, parseErr := parseFlagSet(fs, args)
	if parseErr != nil {
		return parseErr
	}
	if help {
		return nil
	}

	if len(inputPaths) == 0 {
		fs.Usage()
		return errMissingInput
	}

	if csvOutputPath == "" && spreadsheetOutputPath == "" && googleSpreadsheetTitle == "" {
		fs.Usage()
		return errMissingOutput
	}

	inputs, readErr := readInputFiles([]string(inputPaths))
	if readErr != nil {
		return readErr
	}
	if validationErr := t.validateInputs(inputs); validationErr != nil {
		return validationErr
	}

	if csvOutputPath != "" {
		if t.csvConverter == nil {
			return errMissingCSVConverter
		}
		if err := ensureParentDirectory(csvOutputPath); err != nil {
			return err
		}

		csvFile, createErr := os.Create(csvOutputPath)
		if createErr != nil {
			return fmt.Errorf("create CSV output file: %w", createErr)
		}
		if convertErr := t.csvConverter.Convert(inputs.asSources(), csvFile); convertErr != nil {
			if closeErr := csvFile.Close(); closeErr != nil {
				return fmt.Errorf("close CSV output file: %w", closeErr)
			}
			return fmt.Errorf("convert markdown to CSV: %w", convertErr)
		}
		if closeErr := csvFile.Close(); closeErr != nil {
			return fmt.Errorf("close CSV output file: %w", closeErr)
		}
		fmt.Fprintf(t.stdout, "CSV written to %s\n", csvOutputPath)
	}

	if spreadsheetOutputPath != "" {
		if t.spreadsheetConverter == nil {
			return errMissingSpreadsheetConverter
		}
		if err := ensureParentDirectory(spreadsheetOutputPath); err != nil {
			return err
		}

		spreadsheetFile, createErr := os.Create(spreadsheetOutputPath)
		if createErr != nil {
			return fmt.Errorf("create spreadsheet output file: %w", createErr)
		}
		if convertErr := t.spreadsheetConverter.Convert(inputs.asSources(), spreadsheetFile); convertErr != nil {
			if closeErr := spreadsheetFile.Close(); closeErr != nil {
				return fmt.Errorf("close spreadsheet output file: %w", closeErr)
			}
			return fmt.Errorf("convert markdown to spreadsheet: %w", convertErr)
		}
		if closeErr := spreadsheetFile.Close(); closeErr != nil {
			return fmt.Errorf("close spreadsheet output file: %w", closeErr)
		}
		fmt.Fprintf(t.stdout, "Spreadsheet written to %s\n", spreadsheetOutputPath)
	}

	if googleSpreadsheetTitle != "" {
		if t.googleConverter == nil {
			return errMissingGoogleConverter
		}

		id, err := t.googleConverter.Create(context.Background(), googleSpreadsheetTitle, inputs.asSources())
		if err != nil {
			return fmt.Errorf("create google spreadsheet: %w", err)
		}
		fmt.Fprintf(t.stdout, "Google Spreadsheet created with ID %s\n", id)
	}

	return nil
}

func parseFlagSet(fs *flag.FlagSet, args []string) (bool, error) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return true, nil
		}
		return false, err
	}
	if fs.NArg() > 0 {
		return false, fmt.Errorf("unexpected positional arguments: %v; pass Markdown paths with --input <file.md>; run %s --help for usage", fs.Args(), fs.Name())
	}
	return false, nil
}

func printValidationHelp(output io.Writer) {
	fmt.Fprint(output, "\nInput format (casemd v1):\n  Optional # document title, once before the hierarchy.\n  ## major item > ### medium item > #### test case; heading titles must be nonempty.\n  Each major item needs a medium item; each medium item needs a test case.\n  Each test case needs an ordered step (1. Action) and a checkpoint (* [ ] Expected result).\n  Heading levels 5 and 6 are unsupported.\n\nValidation:\n  casemd validate --input notes.md --input follow-up.md\n  Success is reported on standard output. Diagnostics go to standard error as\n  file:line: rule: message, followed by a suggested correction when available.\n  Fix all diagnostics, then run validation again. Validation generates no artifacts.\n  Conversion checks the same rules before creating output files or Google Sheets.\n\nExit codes:\n  0  Command succeeded (including help and version).\n  1  Invalid input, invalid arguments, or an execution error.\n")
}

func (t *Tool) validateInputs(inputs inputCollection) error {
	if t.validator == nil {
		return errMissingValidator
	}
	diagnostics, err := t.validator.Validate(inputs.asSources())
	if err != nil {
		return err
	}
	if len(diagnostics) == 0 {
		return nil
	}

	t.printDiagnostics(diagnostics)
	return &app.ValidationError{Diagnostics: diagnostics}
}

func (t *Tool) printDiagnostics(diagnostics []domain.Diagnostic) {
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(t.stderr, "%s:%d: %s: %s\n", diagnostic.Source, diagnostic.Line, diagnostic.Rule, diagnostic.Message)
		if diagnostic.Suggestion != "" {
			fmt.Fprintf(t.stderr, "  suggestion: %s\n", diagnostic.Suggestion)
		}
	}
}

func (t *Tool) runPRComment(args []string) error {
	fs := flag.NewFlagSet("casemd pr-comment", flag.ContinueOnError)
	fs.SetOutput(t.stderr)

	var inputPaths multiValueFlag
	var baseDir string
	var existingCommentPath string
	var key string
	var outputPath string
	var jsonOutput bool

	fs.Var(&inputPaths, "input", "Path to the Markdown source file (repeat flag for multiple files)")
	fs.StringVar(&baseDir, "base-dir", "", "Directory containing base-branch Markdown files at matching relative --input paths")
	fs.StringVar(&existingCommentPath, "existing-comment", "", "Path to an existing PR comment file to preserve checked states")
	fs.StringVar(&key, "key", app.DefaultPRCommentKey, "Identifier key embedded in the PR comment marker")
	fs.StringVar(&outputPath, "output", "", "Path to write the rendered output instead of standard output")
	fs.BoolVar(&jsonOutput, "json", false, "Emit JSON metadata and rendered body instead of raw Markdown")

	fs.Usage = func() {
		fmt.Fprintf(t.stderr, "Generate a diff-based GitHub PR checklist comment from Markdown inspection sheets.\n\n")
		fmt.Fprintf(t.stderr, "Usage:\n  casemd pr-comment --input <file> [--input <file> ...] [flags]\n\nFlags:\n")
		fs.PrintDefaults()
		printValidationHelp(t.stderr)
	}

	help, err := parseFlagSet(fs, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(inputPaths) == 0 {
		fs.Usage()
		return errMissingInput
	}
	if t.prCommentGenerator == nil {
		return errMissingPRCommentGenerator
	}

	existingComment := ""
	if existingCommentPath != "" {
		raw, err := os.ReadFile(existingCommentPath)
		if err != nil {
			return fmt.Errorf("open existing comment file %s: %w", existingCommentPath, err)
		}
		existingComment = string(raw)
	}

	pairs, err := readDiffSourcePairs([]string(inputPaths), baseDir)
	if err != nil {
		return err
	}

	result, err := t.prCommentGenerator.Generate(pairs, app.PRCommentOptions{
		Key:             key,
		ExistingComment: existingComment,
	})
	if err != nil {
		var validationErr *app.ValidationError
		if errors.As(err, &validationErr) {
			t.printDiagnostics(validationErr.Diagnostics)
		}
		return err
	}

	payload, err := formatPRCommentOutput(result, jsonOutput)
	if err != nil {
		return err
	}

	if outputPath != "" {
		if err := ensureParentDirectory(outputPath); err != nil {
			return err
		}
		if err := os.WriteFile(outputPath, payload, 0o644); err != nil {
			return fmt.Errorf("write PR comment output file: %w", err)
		}
		_, err = fmt.Fprintf(t.stdout, "PR comment written to %s\n", outputPath)
		return err
	}

	_, err = t.stdout.Write(payload)
	return err
}

func formatPRCommentOutput(result app.PRCommentResult, jsonOutput bool) ([]byte, error) {
	if !jsonOutput {
		return []byte(result.Body), nil
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		return nil, fmt.Errorf("encode PR comment JSON: %w", err)
	}
	return buf.Bytes(), nil
}

func readDiffSourcePairs(inputPaths []string, baseDir string) ([]app.DiffSourcePair, error) {
	pairs := make([]app.DiffSourcePair, 0, len(inputPaths))
	for _, inputPath := range inputPaths {
		var baseReader io.Reader
		if baseDir != "" {
			if err := validateRelativeBaseInput(inputPath); err != nil {
				return nil, err
			}
			basePath := filepath.Join(baseDir, inputPath)
			baseData, err := os.ReadFile(basePath)
			if err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					return nil, fmt.Errorf("open base input file %s: %w", basePath, err)
				}
			} else {
				baseReader = bytes.NewReader(baseData)
			}
		}

		headData, err := os.ReadFile(inputPath)
		if err != nil {
			return nil, fmt.Errorf("open input file %s: %w", inputPath, err)
		}

		pairs = append(pairs, app.DiffSourcePair{
			Name: inputPath,
			Base: baseReader,
			Head: bytes.NewReader(headData),
		})
	}
	return pairs, nil
}

func validateRelativeBaseInput(inputPath string) error {
	if filepath.IsAbs(inputPath) {
		return fmt.Errorf("input path %q must be relative when --base-dir is set", inputPath)
	}
	cleaned := filepath.Clean(inputPath)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("input path %q must stay within --base-dir", inputPath)
	}
	return nil
}

type multiValueFlag []string

func (m *multiValueFlag) String() string {
	return strings.Join(*m, ",")
}

func (m *multiValueFlag) Set(value string) error {
	if value == "" {
		return errors.New("input path cannot be empty; specify --input <file.md>")
	}
	*m = append(*m, value)
	return nil
}

type inputCollection []inputFile

type inputFile struct {
	name string
	data []byte
}

func readInputFiles(paths []string) (inputCollection, error) {
	inputs := make([]inputFile, 0, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("open input file %s: %w", path, err)
		}
		inputs = append(inputs, inputFile{name: path, data: content})
	}
	return inputCollection(inputs), nil
}

func (c inputCollection) asSources() []app.Source {
	sources := make([]app.Source, 0, len(c))
	for _, input := range c {
		sources = append(sources, app.Source{Name: input.name, Reader: bytes.NewReader(input.data)})
	}
	return sources
}

func ensureParentDirectory(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	return nil
}
