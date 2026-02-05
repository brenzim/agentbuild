package output

import (
	"fmt"
	"strings"

	"github.com/brenzim/agentbuild/parser"
)

// TextFormatter formats build results as human-readable text
type TextFormatter struct {
	MaxErrors       int
	MaxTestFailures int
	ShowWarnings    bool
}

// NewTextFormatter creates a TextFormatter with the given options
func NewTextFormatter(maxErrors, maxTestFailures int, showWarnings bool) *TextFormatter {
	return &TextFormatter{
		MaxErrors:       maxErrors,
		MaxTestFailures: maxTestFailures,
		ShowWarnings:    showWarnings,
	}
}

// Format converts a BuildResult to human-readable text output
func (f *TextFormatter) Format(result BuildResult) string {
	var sb strings.Builder

	// Status line
	statusIcon := "OK"
	if result.Status == StatusFail {
		statusIcon = "FAIL"
	}

	elapsed := result.Elapsed.Seconds()

	if result.Tests != nil {
		// Test output format
		if result.Tests.KnownCounts {
			sb.WriteString(fmt.Sprintf("[%s] %s (%.1fs) | %d passed, %d failed, %d skipped\n",
				statusIcon, result.Command, elapsed,
				result.Tests.Passed, result.Tests.Failed, result.Tests.Skipped))
		} else {
			// Unknown totals - only show what we know
			sb.WriteString(fmt.Sprintf("[%s] %s (%.1fs) | tests: unknown totals",
				statusIcon, result.Command, elapsed))
			if len(result.Tests.Failures) > 0 {
				sb.WriteString(fmt.Sprintf(", %d failed", len(result.Tests.Failures)))
			}
			sb.WriteString("\n")
		}
	} else {
		// Compile/run output format
		if result.Status == StatusFail && result.Errors > 0 {
			sb.WriteString(fmt.Sprintf("[%s] %s (%.1fs) | errors: %d\n",
				statusIcon, result.Command, elapsed, result.Errors))
		} else if result.Warnings > 0 {
			sb.WriteString(fmt.Sprintf("[%s] %s (%.1fs) | warnings: %d\n",
				statusIcon, result.Command, elapsed, result.Warnings))
		} else {
			sb.WriteString(fmt.Sprintf("[%s] %s (%.1fs)\n",
				statusIcon, result.Command, elapsed))
		}
	}

	// Show warnings if requested (regardless of success/failure)
	if f.ShowWarnings && result.Warnings > 0 {
		sb.WriteString("\n")
		for _, issue := range result.Issues {
			if issue.Severity == parser.Warning {
				f.formatIssue(&sb, issue)
			}
		}
	}

	// Error details on failure
	if result.Status == StatusFail {
		// Add newline if we haven't already (from warnings)
		if !f.ShowWarnings || result.Warnings == 0 {
			sb.WriteString("\n")
		}

		// Show compilation errors
		errorCount := 0
		for _, issue := range result.Issues {
			if issue.Severity == parser.Error {
				if errorCount >= f.MaxErrors {
					remaining := result.Errors - f.MaxErrors
					if remaining > 0 {
						sb.WriteString(fmt.Sprintf("\n... and %d more errors\n", remaining))
					}
					break
				}
				f.formatIssue(&sb, issue)
				errorCount++
			}
		}

		// Show test failures
		if result.Tests != nil && len(result.Tests.Failures) > 0 {
			for i, failure := range result.Tests.Failures {
				if i >= f.MaxTestFailures {
					remaining := len(result.Tests.Failures) - f.MaxTestFailures
					if remaining > 0 {
						sb.WriteString(fmt.Sprintf("\n... and %d more test failures\n", remaining))
					}
					break
				}
				f.formatTestFailure(&sb, failure)
			}
		}
	}

	return sb.String()
}

func (f *TextFormatter) formatIssue(sb *strings.Builder, issue parser.Issue) {
	if issue.Line > 0 {
		sb.WriteString(fmt.Sprintf("%s:%d: %s: %s\n",
			issue.File, issue.Line, issue.Severity, issue.Message))
	} else {
		sb.WriteString(fmt.Sprintf("%s: %s: %s\n",
			issue.File, issue.Severity, issue.Message))
	}
}

func (f *TextFormatter) formatTestFailure(sb *strings.Builder, failure parser.TestFailure) {
	sb.WriteString(fmt.Sprintf("FAIL %s\n", failure.TestName))
	if failure.Message != "" {
		sb.WriteString(fmt.Sprintf("  %s\n", failure.Message))
	}
	if failure.Detail != "" {
		// Indent detail lines
		for _, line := range strings.Split(failure.Detail, "\n") {
			if line != "" {
				sb.WriteString(fmt.Sprintf("    %s\n", line))
			}
		}
	}
	sb.WriteString("\n")
}
