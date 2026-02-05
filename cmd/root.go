package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Global flag values
var (
	flagSystem          string
	flagFormat          string
	flagDir             string
	flagMaxErrors       int
	flagMaxTestFailures int
	flagShowWarnings    bool
	flagVerbose         bool
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "agentbuild",
	Short: "Build tool output filter for AI agents",
	Long: `AgentBuild wraps common build systems and returns concise,
structured output optimized for AI agent consumption.

It auto-detects the build system in the current project and filters
output down to what actually matters: pass/fail status, error counts,
and relevant error messages.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagSystem, "system", "",
		"Override auto-detection (maven, gradle, npm, cargo)")
	rootCmd.PersistentFlags().StringVar(&flagFormat, "format", "text",
		"Output format: text or json")
	rootCmd.PersistentFlags().StringVar(&flagDir, "dir", "",
		"Working directory (default: current directory)")
	rootCmd.PersistentFlags().IntVar(&flagMaxErrors, "max-errors", 10,
		"Maximum number of errors to display")
	rootCmd.PersistentFlags().IntVar(&flagMaxTestFailures, "max-test-failures", 5,
		"Maximum number of test failures to display")
	rootCmd.PersistentFlags().BoolVar(&flagShowWarnings, "show-warnings", false,
		"Include warnings in output")
	rootCmd.PersistentFlags().BoolVar(&flagVerbose, "verbose", false,
		"Pass through raw output unfiltered")
}

// getWorkDir returns the working directory to use for detection and execution
func getWorkDir() (string, error) {
	if flagDir != "" {
		info, err := os.Stat(flagDir)
		if err != nil {
			return "", fmt.Errorf("cannot access directory %s: %w", flagDir, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("%s is not a directory", flagDir)
		}
		return flagDir, nil
	}
	return os.Getwd()
}
