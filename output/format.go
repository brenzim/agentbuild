package output

import (
	"encoding/json"
	"time"

	"github.com/brenzim/agentbuild/detect"
	"github.com/brenzim/agentbuild/parser"
	"github.com/brenzim/agentbuild/runner"
)

// Status represents the outcome of a build command
type Status string

const (
	StatusOK   Status = "ok"
	StatusFail Status = "fail"
)

// BuildResult holds all information about a build execution
type BuildResult struct {
	Status   Status             `json:"status"`
	Command  runner.Command     `json:"command"`
	System   detect.BuildSystem `json:"system"`
	Elapsed  time.Duration      `json:"-"`
	Warnings int                `json:"warnings"`
	Errors   int                `json:"errors"`
	Issues   []parser.Issue     `json:"error_details,omitempty"`
	Tests    *parser.TestResult `json:"test_result,omitempty"`
}

// ElapsedSeconds returns elapsed time as float seconds for JSON output
func (r BuildResult) ElapsedSeconds() float64 {
	return r.Elapsed.Seconds()
}

// MarshalJSON implements custom JSON marshaling to output elapsed_seconds as float
func (r BuildResult) MarshalJSON() ([]byte, error) {
	type Alias BuildResult
	return json.Marshal(&struct {
		Alias
		ElapsedSeconds float64 `json:"elapsed_seconds"`
	}{
		Alias:          Alias(r),
		ElapsedSeconds: r.Elapsed.Seconds(),
	})
}

// Formatter defines the interface for formatting build results
type Formatter interface {
	// Format converts a BuildResult into a string for output
	Format(result BuildResult) string
}
