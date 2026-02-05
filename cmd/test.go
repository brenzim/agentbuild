package cmd

import (
	"fmt"
	"os"

	"github.com/brenzim/agentbuild/detect"
	"github.com/brenzim/agentbuild/output"
	"github.com/brenzim/agentbuild/parser"
	"github.com/brenzim/agentbuild/runner"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test [-- extra-args]",
	Short: "Run tests",
	Long: `Run tests using the detected or specified build system.

Extra arguments after -- are passed through to the underlying build tool.

Examples:
  agentbuild test
  agentbuild test --system gradle
  agentbuild test -- --tests "com.example.MyTest"`,
	Run: runTest,
}

func init() {
	rootCmd.AddCommand(testCmd)
}

func runTest(cmd *cobra.Command, args []string) {
	workDir, err := getWorkDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	system, err := resolveSystem(workDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Create runner based on system
	var r runner.Runner
	switch system {
	case detect.Maven:
		r = runner.NewMavenRunner(workDir)
	default:
		fmt.Fprintf(os.Stderr, "runner not implemented for %s\n", system)
		os.Exit(1)
	}

	// Execute
	result, err := r.Run(runner.Test, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Handle --verbose (raw output passthrough)
	if flagVerbose {
		fmt.Print(string(result.Output))
		os.Exit(result.ExitCode)
	}

	// Parse
	var p parser.Parser
	switch system {
	case detect.Maven:
		p = parser.NewMavenParser()
	}
	parsed := p.Parse(result.Output, runner.Test)

	// Build result
	status := output.StatusOK
	if result.ExitCode != 0 {
		status = output.StatusFail
	}

	buildResult := output.BuildResult{
		Status:   status,
		Command:  runner.Test,
		System:   system,
		Elapsed:  result.Elapsed,
		Warnings: countWarnings(parsed.Issues),
		Errors:   countErrors(parsed.Issues),
		Issues:   filterIssues(parsed.Issues, flagShowWarnings),
		Tests:    parsed.TestResult,
	}

	// Format and output
	var f output.Formatter
	switch flagFormat {
	case "text":
		f = output.NewTextFormatter(flagMaxErrors, flagMaxTestFailures, flagShowWarnings)
	default:
		f = output.NewTextFormatter(flagMaxErrors, flagMaxTestFailures, flagShowWarnings)
	}

	fmt.Print(f.Format(buildResult))
	os.Exit(result.ExitCode)
}
