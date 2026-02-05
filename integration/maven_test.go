//go:build integration
// +build integration

package integration

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

var (
	// Path to agentbuild binary (built during test setup)
	agentbuildBin string
	// Path to testdata directory
	testdataDir string
	// Maven user home for isolated repo/cache
	mavenUserHome string
	// Maven local repo path
	mavenRepoLocal string
)

func TestMain(m *testing.M) {
	// Check if Maven is available
	if _, err := exec.LookPath("mvn"); err != nil {
		println("Skipping integration tests: Maven not found in PATH")
		os.Exit(0)
	}

	// Get project root directory
	wd, err := os.Getwd()
	if err != nil {
		println("Failed to get working directory:", err.Error())
		os.Exit(1)
	}
	projectRoot := filepath.Dir(wd) // integration/ -> project root
	testdataDir = filepath.Join(projectRoot, "testdata")

	// Isolated Maven repo/cache to reduce flakiness and network dependence
	tmpHome, err := os.MkdirTemp("", "agentbuild-m2-")
	if err != nil {
		println("Failed to create temp Maven home:", err.Error())
		os.Exit(1)
	}
	mavenUserHome = tmpHome
	mavenRepoLocal = filepath.Join(tmpHome, "repo")
	if err := os.MkdirAll(mavenRepoLocal, 0755); err != nil {
		println("Failed to create temp Maven repo:", err.Error())
		os.Exit(1)
	}

	// Build agentbuild binary
	agentbuildBin = filepath.Join(projectRoot, binaryName("agentbuild.test"))
	cmd := exec.Command("go", "build", "-o", agentbuildBin, ".")
	cmd.Dir = projectRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		println("Failed to build agentbuild:", err.Error())
		println(string(output))
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	os.Remove(agentbuildBin)
	if mavenUserHome != "" {
		os.RemoveAll(mavenUserHome)
	}

	os.Exit(code)
}

func binaryName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

// runAgentbuild executes agentbuild with the given arguments and returns stdout, stderr, and exit code
func runAgentbuild(t *testing.T, args ...string) (string, string, int) {
	t.Helper()

	cmd := exec.Command(agentbuildBin, args...)
	cmd.Env = append(os.Environ(), mavenEnv()...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("Failed to run agentbuild: %v", err)
	}

	return stdout.String(), stderr.String(), exitCode
}

func mavenEnv() []string {
	env := []string{
		"LC_ALL=C",
		"LANG=C",
	}
	if mavenUserHome != "" {
		env = append(env, fmt.Sprintf("MAVEN_USER_HOME=%s", mavenUserHome))
	}
	if mavenRepoLocal != "" {
		opts := strings.TrimSpace(os.Getenv("MAVEN_OPTS"))
		repoOpt := fmt.Sprintf("-Dmaven.repo.local=%s", mavenRepoLocal)
		if opts == "" {
			opts = repoOpt
		} else {
			opts = opts + " " + repoOpt
		}
		env = append(env, fmt.Sprintf("MAVEN_OPTS=%s", opts))
	}
	return env
}

// cleanMavenProject removes target directory to ensure fresh build
func cleanMavenProject(t *testing.T, projectDir string) {
	t.Helper()
	targetDir := filepath.Join(projectDir, "target")
	if err := os.RemoveAll(targetDir); err != nil {
		t.Fatalf("Failed to remove target dir: %v", err)
	}
}

func requireTestSummary(t *testing.T, output string) (int, int, int) {
	t.Helper()
	re := regexp.MustCompile(`(\d+) passed, (\d+) failed, (\d+) skipped`)
	matches := re.FindStringSubmatch(output)
	if len(matches) < 4 {
		t.Fatalf("Could not find test counts in output: %s", output)
	}
	passed, _ := strconv.Atoi(matches[1])
	failed, _ := strconv.Atoi(matches[2])
	skipped, _ := strconv.Atoi(matches[3])
	return passed, failed, skipped
}

// --- Clean Project Tests ---

func TestMaven_CleanCompile(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-clean")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "compile", "--dir", projectDir)
	output := stdout + stderr

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d\nOutput: %s", exitCode, output)
	}
	if !strings.Contains(output, "[OK]") {
		t.Errorf("Expected [OK] in output, got: %s", output)
	}
	if !strings.Contains(output, "compile") {
		t.Errorf("Expected 'compile' in output, got: %s", output)
	}
}

func TestMaven_CleanTest(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-clean")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "test", "--dir", projectDir)
	output := stdout + stderr

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d\nOutput: %s", exitCode, output)
	}
	if !strings.Contains(output, "[OK]") {
		t.Errorf("Expected [OK] in output, got: %s", output)
	}
	// Should show passing tests
	if !strings.Contains(output, "passed") {
		t.Errorf("Expected 'passed' in output, got: %s", output)
	}
	passed, failed, skipped := requireTestSummary(t, output)
	if passed != 2 || failed != 0 || skipped != 0 {
		t.Errorf("Expected 2 passed, 0 failed, 0 skipped; got %d passed, %d failed, %d skipped\nOutput: %s", passed, failed, skipped, output)
	}
}

// --- Compile Error Tests ---

func TestMaven_CompileErrors(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-compile-errors")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "compile", "--dir", projectDir)
	output := stdout + stderr

	if exitCode == 0 {
		t.Errorf("Expected non-zero exit code, got 0\nOutput: %s", output)
	}
	if !strings.Contains(output, "[FAIL]") {
		t.Errorf("Expected [FAIL] in output, got: %s", output)
	}
	if !strings.Contains(output, "errors: 3") {
		t.Errorf("Expected 'errors: 3' in output, got: %s", output)
	}
	// Should show file:line format
	if !strings.Contains(output, "BrokenCode.java:") {
		t.Errorf("Expected 'BrokenCode.java:' in output, got: %s", output)
	}
}

func TestMaven_CompileErrors_MaxErrors(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-compile-errors")
	cleanMavenProject(t, projectDir)

	stdout, stderr, _ := runAgentbuild(t, "compile", "--dir", projectDir, "--max-errors", "2")
	output := stdout + stderr

	// Should show 2 errors and truncation message
	if strings.Count(output, "BrokenCode.java:") != 2 {
		t.Errorf("Expected 2 errors shown with --max-errors 2, got %d\nOutput: %s", strings.Count(output, "BrokenCode.java:"), output)
	}
	if !strings.Contains(output, "... and 1 more errors") {
		t.Errorf("Expected truncation message in output, got: %s", output)
	}
}

func TestMaven_CompileErrors_Deduplication(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-compile-errors")
	cleanMavenProject(t, projectDir)

	stdout, stderr, _ := runAgentbuild(t, "compile", "--dir", projectDir)
	output := stdout + stderr

	// Count occurrences of each error line - should be deduplicated
	// The file has 3 distinct errors, so we should see "errors: 3" (not 6)
	re := regexp.MustCompile(`errors:\s*(\d+)`)
	matches := re.FindStringSubmatch(output)
	if len(matches) < 2 {
		t.Fatalf("Could not find error count in output: %s", output)
	}
	// Maven outputs errors twice, but we deduplicate them
	// So the count should be 3 (one per method)
	if matches[1] != "3" {
		t.Errorf("Expected 3 deduplicated errors, got %s\nOutput: %s", matches[1], output)
	}
	if strings.Count(output, "BrokenCode.java:") != 3 {
		t.Errorf("Expected 3 error lines, got %d\nOutput: %s", strings.Count(output, "BrokenCode.java:"), output)
	}
}

// --- Warning Tests ---

func TestMaven_Warnings(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-warnings")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "compile", "--dir", projectDir, "--show-warnings")
	output := stdout + stderr

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d\nOutput: %s", exitCode, output)
	}
	if !strings.Contains(output, "[OK]") {
		t.Errorf("Expected [OK] in output, got: %s", output)
	}
	if !strings.Contains(output, "warnings: 1") {
		t.Errorf("Expected 'warnings: 1' in output, got: %s", output)
	}
	// With --show-warnings, should show warning details
	if !strings.Contains(output, "WarningUser.java:") {
		t.Errorf("Expected warning file location in output, got: %s", output)
	}
	if !strings.Contains(output, "deprecated") {
		t.Errorf("Expected 'deprecated' in warning message, got: %s", output)
	}
}

func TestMaven_Warnings_NoFlag(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-warnings")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "compile", "--dir", projectDir)
	output := stdout + stderr

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d\nOutput: %s", exitCode, output)
	}
	// Without --show-warnings, should show count but not details
	if !strings.Contains(output, "warnings: 1") {
		t.Errorf("Expected 'warnings: 1' count in output, got: %s", output)
	}
	// Should NOT show warning details without flag
	if strings.Contains(output, "WarningUser.java:") {
		t.Errorf("Should not show warning details without --show-warnings flag, got: %s", output)
	}
}

// --- Test Failure Tests ---

func TestMaven_TestFailures(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-test-failures")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "test", "--dir", projectDir)
	output := stdout + stderr

	if exitCode == 0 {
		t.Errorf("Expected non-zero exit code, got 0\nOutput: %s", output)
	}
	if !strings.Contains(output, "[FAIL]") {
		t.Errorf("Expected [FAIL] in output, got: %s", output)
	}
	// Should show test counts
	if !strings.Contains(output, "passed") {
		t.Errorf("Expected 'passed' in output, got: %s", output)
	}
	if !strings.Contains(output, "failed") {
		t.Errorf("Expected 'failed' in output, got: %s", output)
	}
	// Should show failure details
	if !strings.Contains(output, "FAIL") {
		t.Errorf("Expected 'FAIL' prefix for test failures, got: %s", output)
	}
}

func TestMaven_TestFailures_CountAccuracy(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-test-failures")
	cleanMavenProject(t, projectDir)

	stdout, stderr, _ := runAgentbuild(t, "test", "--dir", projectDir)
	output := stdout + stderr

	// Exact counts for this fixture
	passed, failed, skipped := requireTestSummary(t, output)
	if passed != 3 || failed != 3 || skipped != 1 {
		t.Errorf("Expected 3 passed, 3 failed, 1 skipped; got %d passed, %d failed, %d skipped\nOutput: %s", passed, failed, skipped, output)
	}
}

func TestMaven_TestFailures_MaxTestFailures(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-test-failures")
	cleanMavenProject(t, projectDir)

	stdout, stderr, _ := runAgentbuild(t, "test", "--dir", projectDir, "--max-test-failures", "1")
	output := stdout + stderr

	// Should show truncation message if there are more than 1 failure
	// Count FAIL occurrences (one per displayed failure)
	failCount := strings.Count(output, "\nFAIL ")
	if failCount > 1 {
		t.Errorf("Expected at most 1 failure shown with --max-test-failures 1, got %d\nOutput: %s", failCount, output)
	}
	if !strings.Contains(output, "... and") || !strings.Contains(output, "more test failures") {
		t.Errorf("Expected truncation message for test failures, got: %s", output)
	}
}

// --- Verbose Mode Tests ---

func TestMaven_VerboseMode(t *testing.T) {
	projectDir := filepath.Join(testdataDir, "maven-clean")
	cleanMavenProject(t, projectDir)

	stdout, stderr, exitCode := runAgentbuild(t, "compile", "--dir", projectDir, "--verbose")
	output := stdout + stderr

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", exitCode)
	}
	// Verbose mode should show raw Maven output
	if !strings.Contains(output, "[INFO]") {
		t.Errorf("Expected raw Maven output with [INFO] tags, got: %s", output)
	}
	if !strings.Contains(output, "BUILD SUCCESS") {
		t.Errorf("Expected 'BUILD SUCCESS' in verbose output, got: %s", output)
	}
}
