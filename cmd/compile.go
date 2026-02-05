package cmd

import (
	"fmt"
	"os"

	"github.com/brenzim/agentbuild/detect"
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

	// TODO: T1.1/T1.2 - implement actual runner execution
	fmt.Printf("Detected build system: %s\n", system)
	fmt.Printf("Working directory: %s\n", workDir)
	fmt.Printf("Command: compile\n")
	if len(args) > 0 {
		fmt.Printf("Extra args: %v\n", args)
	}
}

// resolveSystem returns the build system to use, either from --system flag
// or by auto-detection
func resolveSystem(workDir string) (detect.BuildSystem, error) {
	if flagSystem != "" {
		return detect.FromString(flagSystem)
	}
	return detect.Detect(workDir)
}
