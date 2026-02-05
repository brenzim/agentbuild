package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [-- extra-args]",
	Short: "Run the project",
	Long: `Run the project using the detected or specified build system.

Extra arguments after -- are passed through to the underlying build tool.

Examples:
  agentbuild run
  agentbuild run --system npm
  agentbuild run -- --port 8080`,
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

	// TODO: T1.1/T1.2 - implement actual runner execution
	fmt.Printf("Detected build system: %s\n", system)
	fmt.Printf("Working directory: %s\n", workDir)
	fmt.Printf("Command: run\n")
	if len(args) > 0 {
		fmt.Printf("Extra args: %v\n", args)
	}
}
