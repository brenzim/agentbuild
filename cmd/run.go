package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/brenzim/agentbuild/detect"
	"github.com/brenzim/agentbuild/output"
	"github.com/brenzim/agentbuild/parser"
	"github.com/brenzim/agentbuild/runner"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [-- extra-args]",
	Short: "Run the project",
	Long: `Run the project using the detected or specified build system.

Extra arguments after -- are passed through to the underlying build tool.

For Maven projects, this executes 'mvn exec:java'. You can pass
-Dexec.mainClass=... and -Dexec.args=... via -- to configure execution.

Examples:
  agentbuild run
  agentbuild run --system npm
  agentbuild run -- -Dexec.mainClass=com.example.Main`,
	Run: runRun,
}

func init() {
	rootCmd.AddCommand(runCmd)
}

func runRun(cmd *cobra.Command, args []string) {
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
	result, err := r.Run(runner.Run, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Check for exec-maven-plugin missing error
	if result.ExitCode != 0 && system == detect.Maven {
		outputStr := string(result.Output)
		if strings.Contains(outputStr, "No plugin found for prefix 'exec'") ||
			strings.Contains(outputStr, "exec-maven-plugin") {
			fmt.Fprintln(os.Stderr, "hint: project may need exec-maven-plugin configured in pom.xml")
		}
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
	parsed := p.Parse(result.Output, runner.Run)

	// Build result
	status := output.StatusOK
	if result.ExitCode != 0 {
		status = output.StatusFail
	}

	buildResult := output.BuildResult{
		Status:   status,
		Command:  runner.Run,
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
