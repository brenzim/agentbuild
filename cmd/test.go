package cmd

import (
	"fmt"
	"os"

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

	// TODO: T1.1/T1.2 - implement actual runner execution
	fmt.Printf("Detected build system: %s\n", system)
	fmt.Printf("Working directory: %s\n", workDir)
	fmt.Printf("Command: test\n")
	if len(args) > 0 {
		fmt.Printf("Extra args: %v\n", args)
	}
}
