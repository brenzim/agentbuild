package runner

import (
	"time"
)

// Command represents a build operation type
type Command string

const (
	Compile Command = "compile"
	Test    Command = "test"
	Run     Command = "run"
)

// String returns the string representation of the Command
func (c Command) String() string {
	return string(c)
}

// Result holds the output from a build command execution
type Result struct {
	Output   []byte
	ExitCode int
	Elapsed  time.Duration
}

// Runner defines the interface for executing build commands
type Runner interface {
	// Run executes the build command and returns the result.
	// extraArgs are passed through to the underlying build tool.
	Run(cmd Command, extraArgs []string) (*Result, error)
}
