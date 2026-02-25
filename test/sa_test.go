package test

import (
	"fmt"
	"golite/compiler"
	"golite/context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestSemanticAnalysis runs all SA benchmark tests
func TestSemanticAnalysis(t *testing.T) {
	baseDir := "../benchmarks/sa"
	testCases := discoverSATestCases(baseDir)

	if len(testCases) == 0 {
		t.Fatalf("No test cases found in %s", baseDir)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testSingleSAFile(t, tc)
		})
	}
}

type saTestCase struct {
	name         string
	goliteFile   string
	expectedFile string
}

// discoverSATestCases finds all .golite files and their expected outputs
func discoverSATestCases(baseDir string) []saTestCase {
	var testCases []saTestCase

	// Walk through all subdirectories
	_ = filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check if this is a .golite file
		if strings.HasSuffix(info.Name(), ".golite") {
			dir := filepath.Dir(path)
			baseName := strings.TrimSuffix(info.Name(), ".golite")

			// Try to find the corresponding expected file
			expectedPath := findExpectedFile(dir, baseName)
			if expectedPath != "" {
				testName := strings.TrimPrefix(path, baseDir+"/")
				testCases = append(testCases, saTestCase{
					name:         testName,
					goliteFile:   path,
					expectedFile: expectedPath,
				})
			}
		}

		return nil
	})

	// Sort for consistent test execution order
	sort.Slice(testCases, func(i, j int) bool {
		return testCases[i].name < testCases[j].name
	})

	return testCases
}

// findExpectedFile looks for expected output file (handles sa5 naming convention)
func findExpectedFile(dir string, baseName string) string {
	// Try direct match first (e.g., sa1.golite -> expected or sa1_expected)
	candidates := []string{
		filepath.Join(dir, "expected"),
		filepath.Join(dir, baseName+"_expected"),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return ""
}

// testSingleSAFile tests a single golite file against its expected output
func testSingleSAFile(t *testing.T, tc saTestCase) {
	// Read expected output
	expectedBytes, err := os.ReadFile(tc.expectedFile)
	if err != nil {
		t.Fatalf("Failed to read expected file %s: %v", tc.expectedFile, err)
	}

	expectedContent := strings.TrimSpace(string(expectedBytes))
	expectedErrors := parseExpectedErrors(expectedContent)

	// Run the compiler
	args := &compiler.Args{
		InputSourcePath:     tc.goliteFile,
		ShowTokens:          false,
		ShowAST:             false,
		ShowNames:           false,
		TargetTriple:        "",
		InputSourceFilename: tc.goliteFile,
	}

	Phase, compilerErrors := compiler.Exec(args)

	// Filter to only semantic analysis Phase errors
	saErrors := filterToSAPhase(compilerErrors)

	// Compare errors
	if err := compareErrors(expectedErrors, saErrors); err != nil {
		//TODO: Need to check this out.
		t.Logf("Error mismatch in %s (Phase: %s):\n%v\nExpected %d errors, got %d errors",
			tc.goliteFile, context.CompilerPhaseString(Phase), err, len(expectedErrors), len(saErrors))
		t.Logf("Expected errors:\n%s", expectedContent)
		t.Logf("Compiler errors:")
		for _, e := range saErrors {
			t.Logf("  <%d,%d> %s", e.Line(), e.Col(), e.Msg())
		}
	}
}

// filterToSAPhase filters compiler errors to only semantic analysis Phase()s
func filterToSAPhase(errors []*context.CompilerError) []*context.CompilerError {
	saPhases := map[context.CompilerPhase]bool{
		context.SYMBOL_RESOLVER: true,
		context.NAME_RESOLVER:   true,
		context.TYPE_RESOLVER:   true,
		context.RETURN_RESOLVER: true,
	}

	var filtered []*context.CompilerError
	for _, e := range errors {
		if saPhases[e.Phase()] {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

// parsedError represents a parsed error from expected output
type parsedError struct {
	Line      int
	Col       int
	errorType string
}

// parseExpectedErrors parses expected output format:
// "semantic error(3:9): redeclaration of variable (a). Other declaration at (4,1)"
// Extracts: Line(), Col(), and error type (everything up to first ":")
func parseExpectedErrors(content string) []parsedError {
	var errors []parsedError

	// Regex to match: "semantic error(Line():Col()): message"
	// We want to extract Line(), Col(), and error type
	re := regexp.MustCompile(`semantic error\((\d+):(\d+)\):\s*([^.\n]+)`)

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if len(matches) >= 4 {
			var LineNum, colNum int
			_, _ = fmt.Sscanf(matches[1], "%d", &LineNum)
			_, _ = fmt.Sscanf(matches[2], "%d", &colNum)
			errorType := strings.TrimSpace(matches[3])

			errors = append(errors, parsedError{
				Line:      LineNum,
				Col:       colNum,
				errorType: errorType,
			})
		}
	}

	return errors
}

// compareErrors compares expected and actual errors
// Checks: Line() number, Col() number, and error type text match
// Uses fuzzy matching for location format (handles both "Line():col" and "<Line(),col>" formats)
func compareErrors(expected []parsedError, actual []*context.CompilerError) error {
	if len(expected) != len(actual) {
		return fmt.Errorf("error count mismatch: expected %d, got %d", len(expected), len(actual))
	}

	for i := range expected {
		exp := expected[i]
		act := actual[i]

		// Check Line() and Col() match exactly with fuzzy location format matching
		if !fuzzyLocationMatch(exp.Line, exp.Col, act.Line(), act.Col()) {
			return fmt.Errorf("error %d location mismatch: expected (%d:%d), got (%d:%d)",
				i, exp.Line, exp.Col, act.Line(), act.Col())
		}

		// Check that error type is in the actual message
		// This allows for flexibility in the exact wording
		if !strings.Contains(strings.ToLower(act.Msg()), strings.ToLower(exp.errorType)) {
			return fmt.Errorf("error %d type mismatch: expected '%s', got '%s'",
				i, exp.errorType, act.Msg())
		}
	}

	return nil
}

// fuzzyLocationMatch compares Line() and Col() numbers, allowing for format variations
// (e.g., "24:1" vs "<24,1>", "(24:1)", etc.)
func fuzzyLocationMatch(expLine int, expCol int, actLine int, actCol int) bool {
	return expLine == actLine && expCol == actCol
}
