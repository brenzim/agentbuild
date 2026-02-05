package cmd

import "github.com/brenzim/agentbuild/parser"

// countWarnings returns the number of warning issues
func countWarnings(issues []parser.Issue) int {
	count := 0
	for _, issue := range issues {
		if issue.Severity == parser.Warning {
			count++
		}
	}
	return count
}

// countErrors returns the number of error issues
func countErrors(issues []parser.Issue) int {
	count := 0
	for _, issue := range issues {
		if issue.Severity == parser.Error {
			count++
		}
	}
	return count
}

// filterIssues returns issues filtered by showWarnings flag.
// Note: max limits are handled in the formatter to keep counts accurate.
func filterIssues(issues []parser.Issue, showWarnings bool) []parser.Issue {
	if showWarnings {
		return issues
	}

	filtered := make([]parser.Issue, 0, len(issues))
	for _, issue := range issues {
		if issue.Severity == parser.Error {
			filtered = append(filtered, issue)
		}
	}
	return filtered
}
