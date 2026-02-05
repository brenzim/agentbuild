package parser

import "github.com/brenzim/agentbuild/runner"

// Severity indicates the importance level of an issue
type Severity string

const (
	Warning Severity = "warning"
	Error   Severity = "error"
)

// Issue represents a single compilation error or warning
type Issue struct {
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Column   int      `json:"column,omitempty"`
	Message  string   `json:"message"`
}

// TestFailure represents a single test that failed
type TestFailure struct {
	TestName string `json:"test_name"`
	Message  string `json:"message"`
	Detail   string `json:"detail,omitempty"` // truncated stack trace or assertion detail
}

// TestResult holds aggregated test execution results
type TestResult struct {
	Passed      int           `json:"passed"`
	Failed      int           `json:"failed"`
	Skipped     int           `json:"skipped"`
	Failures    []TestFailure `json:"failures,omitempty"`
	KnownCounts bool          `json:"known_counts,omitempty"` // false if counts could not be parsed
}

// ParseResult holds the parsed output from a build command
type ParseResult struct {
	Issues     []Issue     // compilation errors and warnings
	TestResult *TestResult // non-nil only for test commands
}

// Parser defines the interface for parsing build tool output
type Parser interface {
	// Parse extracts structured information from raw build output.
	// The cmd parameter indicates what type of output to expect.
	Parse(output []byte, cmd runner.Command) ParseResult
}
