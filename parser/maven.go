package parser

import (
	"bufio"
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/brenzim/agentbuild/runner"
)

// Regex patterns for Maven output parsing
var (
	// Compilation error: [ERROR] /path/File.java:[10,5] message
	errorPattern = regexp.MustCompile(`\[ERROR\]\s+(.+?):\[(\d+)(?:,(\d+))?\]\s+(.+)`)

	// Warning: [WARNING] /path/File.java:[10,5] message
	warningPattern = regexp.MustCompile(`\[WARNING\]\s+(.+?):\[(\d+)(?:,(\d+))?\]\s+(.+)`)

	// Test summary: Tests run: 5, Failures: 1, Errors: 2, Skipped: 1
	// Per-class summaries have "-- in ClassName" suffix, final summary does not
	testSummaryPattern = regexp.MustCompile(`(?:\[INFO\]|\[ERROR\])?\s*Tests run:\s*(\d+),\s*Failures:\s*(\d+),\s*Errors:\s*(\d+),\s*Skipped:\s*(\d+)`)

	// Pattern to detect per-class summary (has "-- in" suffix)
	perClassSummaryPattern = regexp.MustCompile(`--\s+in\s+\S+`)

	// Failure section headers
	failureSectionHeaders = regexp.MustCompile(`^\s*(?:\[ERROR\]\s+)?(?:Failed tests:|Failures:|Errors:)\s*$`)

	// Section terminators - end failure section on these (anchored to line start)
	sectionTerminators = regexp.MustCompile(`^\s*(?:\[INFO\]|\[ERROR\])?\s*(?:Tests run:|Results:)`)

	// Test failure line patterns - supports:
	// - testMethod(com.example.Test): message
	// - TestClass.testMethod:15 message
	// - testMethod[1](com.example.Test): message (parameterized)
	// - testMethod[param1, param2](com.example.Test): message
	// - display name with spaces #1: message
	// Test names can contain: letters, numbers, _, $, ., (), [], #, spaces, hyphens, commas
	testFailurePattern = regexp.MustCompile(`^\s*(?:\[ERROR\]\s+)?([A-Za-z0-9_$#\[\], .-]+(?:\([^)]*\))?(?::\d+)?)\s*[:\s]+(.+)$`)
)

// MavenParser implements Parser for Maven output
type MavenParser struct{}

// NewMavenParser creates a new MavenParser
func NewMavenParser() *MavenParser {
	return &MavenParser{}
}

// Parse extracts structured information from Maven build output
func (p *MavenParser) Parse(output []byte, cmd runner.Command) ParseResult {
	result := ParseResult{}

	// Use scanner with increased buffer for long Maven lines
	scanner := bufio.NewScanner(bytes.NewReader(output))
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024) // 1MB max line length

	// Track seen issues to avoid duplicates (Maven outputs errors twice)
	seenIssues := make(map[string]bool)

	var testResult *TestResult
	if cmd == runner.Test {
		testResult = &TestResult{
			KnownCounts: false,
		}
	}

	inFailureSection := false
	var currentFailure *TestFailure
	detailLines := 0
	const maxDetailLines = 5

	for scanner.Scan() {
		line := scanner.Text()

		// Parse compilation errors and warnings (with deduplication)
		p.parseIssue(line, &result, seenIssues)

		// Parse test-specific output
		if cmd == runner.Test {
			// Check for test summary (also ends failure section)
			if matches := testSummaryPattern.FindStringSubmatch(line); matches != nil {
				// Save current failure before ending section
				if currentFailure != nil && currentFailure.TestName != "" {
					testResult.Failures = append(testResult.Failures, *currentFailure)
					currentFailure = nil
				}
				inFailureSection = false

				// Skip per-class summaries (have "-- in ClassName" suffix)
				// Only use final summary lines for accurate totals
				if perClassSummaryPattern.MatchString(line) {
					continue
				}

				run, _ := strconv.Atoi(matches[1])
				failures, _ := strconv.Atoi(matches[2])
				errors, _ := strconv.Atoi(matches[3])
				skipped, _ := strconv.Atoi(matches[4])

				// Sum counts across multiple summaries (multi-module builds)
				testResult.Passed += run - failures - errors - skipped
				testResult.Failed += failures + errors
				testResult.Skipped += skipped
				testResult.KnownCounts = true
				continue
			}

			// Check for failure section header
			if failureSectionHeaders.MatchString(line) {
				// Save current failure if any
				if currentFailure != nil && currentFailure.TestName != "" {
					testResult.Failures = append(testResult.Failures, *currentFailure)
				}
				currentFailure = nil
				detailLines = 0
				inFailureSection = true
				continue
			}

			// Exit failure section on section terminators (Results:) or blank line
			if inFailureSection {
				trimmed := strings.TrimSpace(line)

				// Check for section terminator (Results:)
				if sectionTerminators.MatchString(line) && !testSummaryPattern.MatchString(line) {
					// Save current failure
					if currentFailure != nil && currentFailure.TestName != "" {
						testResult.Failures = append(testResult.Failures, *currentFailure)
					}
					currentFailure = nil
					inFailureSection = false
					continue
				}

				// Blank line ends section
				if trimmed == "" {
					// Save current failure
					if currentFailure != nil && currentFailure.TestName != "" {
						testResult.Failures = append(testResult.Failures, *currentFailure)
					}
					currentFailure = nil
					inFailureSection = false
					continue
				}

				// Try to match a failure line
				if matches := testFailurePattern.FindStringSubmatch(line); matches != nil {
					testName := strings.TrimSpace(matches[1])
					message := strings.TrimSpace(matches[2])

					// Avoid matching lines that look like stack traces or generic messages
					if !strings.HasPrefix(testName, "at ") && len(testName) > 0 {
						// Save previous failure if any
						if currentFailure != nil && currentFailure.TestName != "" {
							testResult.Failures = append(testResult.Failures, *currentFailure)
						}
						currentFailure = &TestFailure{
							TestName: testName,
							Message:  message,
						}
						detailLines = 0
						continue
					}
				}

				// Add detail lines to current failure
				// Skip: "at ..." stack traces (unless no other detail), bare [INFO]/[ERROR] spacer lines
				if currentFailure != nil && detailLines < maxDetailLines {
					trimmedLine := strings.TrimSpace(line)
					isStackTrace := strings.HasPrefix(trimmedLine, "at ")
					isBareTag := trimmedLine == "[INFO]" || trimmedLine == "[ERROR]"

					if !isBareTag && (!isStackTrace || currentFailure.Detail == "") {
						if currentFailure.Detail != "" {
							currentFailure.Detail += "\n"
						}
						currentFailure.Detail += trimmedLine
						detailLines++
					}
				}
			}
		}
	}

	// Save any remaining failure
	if currentFailure != nil && currentFailure.TestName != "" {
		testResult.Failures = append(testResult.Failures, *currentFailure)
	}

	// Only include test result for test commands
	if cmd == runner.Test {
		// If we have failures but no known counts, still return the result
		if testResult.KnownCounts || len(testResult.Failures) > 0 {
			result.TestResult = testResult
		}
	}

	return result
}

// issueKey generates a unique key for deduplication
func issueKey(file string, line int, message string) string {
	return file + ":" + strconv.Itoa(line) + ":" + message
}

// parseIssue extracts errors and warnings from a line
func (p *MavenParser) parseIssue(line string, result *ParseResult, seen map[string]bool) {
	// Try error pattern
	if matches := errorPattern.FindStringSubmatch(line); matches != nil {
		issue := Issue{
			Severity: Error,
			File:     matches[1],
			Message:  matches[4],
		}
		if lineNum, err := strconv.Atoi(matches[2]); err == nil {
			issue.Line = lineNum
		}
		if matches[3] != "" {
			if col, err := strconv.Atoi(matches[3]); err == nil {
				issue.Column = col
			}
		}
		// Deduplicate by file:line:message
		key := issueKey(issue.File, issue.Line, issue.Message)
		if !seen[key] {
			seen[key] = true
			result.Issues = append(result.Issues, issue)
		}
		return
	}

	// Try warning pattern
	if matches := warningPattern.FindStringSubmatch(line); matches != nil {
		issue := Issue{
			Severity: Warning,
			File:     matches[1],
			Message:  matches[4],
		}
		if lineNum, err := strconv.Atoi(matches[2]); err == nil {
			issue.Line = lineNum
		}
		if matches[3] != "" {
			if col, err := strconv.Atoi(matches[3]); err == nil {
				issue.Column = col
			}
		}
		// Deduplicate by file:line:message
		key := issueKey(issue.File, issue.Line, issue.Message)
		if !seen[key] {
			seen[key] = true
			result.Issues = append(result.Issues, issue)
		}
	}
}
