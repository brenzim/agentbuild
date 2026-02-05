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

var compileCmd = &cobra.Command{
	Use:   "compile [-- extra-args]",
	Short: "Compile the project",
	Long: `Compile the project using the detected or specified build system.

Extra arguments after -- are passed through to the underlying build tool.

Examples:
  agentbuild compile
  agentbuild compile --system maven
  agentbuild compile -- -pl :my-module`,
	Run: runCompile,
}

func init() {
	rootCmd.AddCommand(compileCmd)
}

func runCompile(cmd *cobra.Command, args []string) {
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
	result, err := r.Run(runner.Compile, args)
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
	parsed := p.Parse(result.Output, runner.Compile)

	// Build result
	status := output.StatusOK
	if result.ExitCode != 0 {
		status = output.StatusFail
	}

	buildResult := output.BuildResult{
		Status:   status,
		Command:  runner.Compile,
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

// resolveSystem returns the build system to use, either from --system flag
// or by auto-detection
func resolveSystem(workDir string) (detect.BuildSystem, error) {
	if flagSystem != "" {
		return detect.FromString(flagSystem)
	}
	return detect.Detect(workDir)
}
