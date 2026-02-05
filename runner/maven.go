package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// MavenRunner implements Runner for Maven projects
type MavenRunner struct {
	workDir string
	mvnCmd  string
	useBat  bool // true if using .cmd/.bat wrapper on Windows
}

// NewMavenRunner creates a MavenRunner for the given working directory.
// It prefers ./mvnw wrapper over mvn command if present.
func NewMavenRunner(workDir string) *MavenRunner {
	r := &MavenRunner{workDir: workDir}
	r.mvnCmd, r.useBat = r.findMavenCommand()
	return r
}

// findMavenCommand determines the maven command to use.
// Returns the command path and whether it's a batch file.
func (r *MavenRunner) findMavenCommand() (string, bool) {
	// Check for wrappers in order of preference
	if runtime.GOOS == "windows" {
		// Windows: only use .cmd or .bat wrappers (shell scripts won't work)
		wrappers := []string{"mvnw.cmd", "mvnw.bat"}
		for _, w := range wrappers {
			path := filepath.Join(r.workDir, w)
			if _, err := os.Stat(path); err == nil {
				absPath, _ := filepath.Abs(path)
				return absPath, true
			}
		}
		// Note: if only mvnw (shell script) exists, fall back to mvn in PATH
	} else {
		// Unix: check for mvnw
		path := filepath.Join(r.workDir, "mvnw")
		if info, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			// Check if executable
			if info.Mode()&0111 == 0 {
				// Not executable - we'll detect this in Run() with a better error
				return absPath, false
			}
			return absPath, false
		}
	}

	// Fall back to mvn in PATH
	return "mvn", false
}

// Run executes a Maven command and returns the result.
func (r *MavenRunner) Run(cmd Command, extraArgs []string) (*Result, error) {
	// Verify maven is available
	if r.mvnCmd == "mvn" {
		if _, err := exec.LookPath("mvn"); err != nil {
			return nil, fmt.Errorf("maven not found in PATH")
		}
	} else {
		// Using wrapper - check it exists and is executable (Unix)
		info, err := os.Stat(r.mvnCmd)
		if err != nil {
			return nil, fmt.Errorf("maven wrapper not found: %s", r.mvnCmd)
		}
		if runtime.GOOS != "windows" && info.Mode()&0111 == 0 {
			return nil, fmt.Errorf("maven wrapper is not executable: %s (try: chmod +x %s)", r.mvnCmd, filepath.Base(r.mvnCmd))
		}
	}

	// Map command to maven goal
	var args []string
	switch cmd {
	case Compile:
		args = []string{"compile"}
	case Test:
		args = []string{"test"}
	case Run:
		args = []string{"exec:java"}
	default:
		return nil, fmt.Errorf("unknown command: %s", cmd)
	}

	// Append extra args
	args = append(args, extraArgs...)

	// Build exec.Command
	var execCmd *exec.Cmd
	if r.useBat {
		// Windows batch files need to be run via cmd /c
		cmdArgs := append([]string{"/c", r.mvnCmd}, args...)
		execCmd = exec.Command("cmd", cmdArgs...)
	} else {
		execCmd = exec.Command(r.mvnCmd, args...)
	}

	execCmd.Dir = r.workDir

	// Capture combined stdout+stderr
	start := time.Now()
	output, err := execCmd.CombinedOutput()
	elapsed := time.Since(start)

	// Get exit code
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			// Command failed to start
			return nil, fmt.Errorf("failed to execute maven: %w", err)
		}
	}

	return &Result{
		Output:   output,
		ExitCode: exitCode,
		Elapsed:  elapsed,
	}, nil
}
