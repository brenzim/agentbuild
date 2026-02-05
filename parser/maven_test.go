package parser

import (
	"testing"

	"github.com/brenzim/agentbuild/runner"
)

func TestMavenParser_CompilationErrors(t *testing.T) {
	output := `[INFO] Scanning for projects...
[INFO] --- maven-compiler-plugin:3.8.1:compile (default-compile) @ myapp ---
[ERROR] /Users/dev/myapp/src/main/java/App.java:[15,9] error: cannot find symbol
  symbol:   variable foo
  location: class App
[ERROR] /Users/dev/myapp/src/main/java/App.java:[20,5] error: ';' expected
[INFO] BUILD FAILURE`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if len(result.Issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(result.Issues))
	}

	// First error
	if result.Issues[0].Severity != Error {
		t.Errorf("expected Error severity, got %s", result.Issues[0].Severity)
	}
	if result.Issues[0].File != "/Users/dev/myapp/src/main/java/App.java" {
		t.Errorf("unexpected file: %s", result.Issues[0].File)
	}
	if result.Issues[0].Line != 15 {
		t.Errorf("expected line 15, got %d", result.Issues[0].Line)
	}
	if result.Issues[0].Column != 9 {
		t.Errorf("expected column 9, got %d", result.Issues[0].Column)
	}

	// Second error
	if result.Issues[1].Line != 20 {
		t.Errorf("expected line 20, got %d", result.Issues[1].Line)
	}
	if result.Issues[1].Column != 5 {
		t.Errorf("expected column 5, got %d", result.Issues[1].Column)
	}
}

func TestMavenParser_Warnings(t *testing.T) {
	output := `[INFO] Scanning for projects...
[WARNING] /Users/dev/myapp/src/main/java/App.java:[10,1] warning: [deprecation] oldMethod() in OldClass has been deprecated
[INFO] BUILD SUCCESS`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(result.Issues))
	}

	if result.Issues[0].Severity != Warning {
		t.Errorf("expected Warning severity, got %s", result.Issues[0].Severity)
	}
	if result.Issues[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Issues[0].Line)
	}
	if result.Issues[0].Column != 1 {
		t.Errorf("expected column 1, got %d", result.Issues[0].Column)
	}
}

func TestMavenParser_TestSummary(t *testing.T) {
	output := `[INFO] --- maven-surefire-plugin:2.22.2:test (default-test) @ myapp ---
[INFO] Running com.example.AppTest
[INFO] Tests run: 5, Failures: 1, Errors: 0, Skipped: 1
[INFO] BUILD FAILURE`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	if !result.TestResult.KnownCounts {
		t.Error("expected KnownCounts to be true")
	}
	if result.TestResult.Passed != 3 {
		t.Errorf("expected 3 passed, got %d", result.TestResult.Passed)
	}
	if result.TestResult.Failed != 1 {
		t.Errorf("expected 1 failed, got %d", result.TestResult.Failed)
	}
	if result.TestResult.Skipped != 1 {
		t.Errorf("expected 1 skipped, got %d", result.TestResult.Skipped)
	}
}

func TestMavenParser_TestSummaryMultiModule(t *testing.T) {
	output := `[INFO] Results:
[INFO] Tests run: 3, Failures: 0, Errors: 0, Skipped: 0
[INFO] Results:
[INFO] Tests run: 5, Failures: 1, Errors: 1, Skipped: 0
[INFO] BUILD FAILURE`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	// Sum: run=8, failures=1, errors=1, skipped=0
	// passed = 8 - 1 - 1 - 0 = 6
	// failed = 1 + 1 = 2
	if result.TestResult.Passed != 6 {
		t.Errorf("expected 6 passed (summed), got %d", result.TestResult.Passed)
	}
	if result.TestResult.Failed != 2 {
		t.Errorf("expected 2 failed (summed), got %d", result.TestResult.Failed)
	}
}

func TestMavenParser_TestFailures(t *testing.T) {
	output := `[INFO] --- maven-surefire-plugin:2.22.2:test (default-test) @ myapp ---
[INFO] Running com.example.AppTest
[ERROR] testAdd(com.example.AppTest)  Time elapsed: 0.001 s  <<< FAILURE!
java.lang.AssertionError: expected:<4> but was:<5>
    at org.junit.Assert.fail(Assert.java:89)
    at com.example.AppTest.testAdd(AppTest.java:15)

[INFO] Results:
[INFO]
[ERROR] Failures:
[ERROR]   AppTest.testAdd:15 expected:<4> but was:<5>
[INFO]
[ERROR] Tests run: 3, Failures: 1, Errors: 0, Skipped: 0
[INFO] BUILD FAILURE`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	if len(result.TestResult.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(result.TestResult.Failures))
	}

	failure := result.TestResult.Failures[0]
	if failure.TestName != "AppTest.testAdd:15" {
		t.Errorf("unexpected test name: %s", failure.TestName)
	}
	if failure.Message != "expected:<4> but was:<5>" {
		t.Errorf("unexpected message: %s", failure.Message)
	}
}

func TestMavenParser_TestFailuresAlternateFormat(t *testing.T) {
	output := `[INFO] Results:
[INFO]
[ERROR] Failed tests:
[ERROR]   testMethodName(com.example.MyTest): assertion failed
[INFO]
[ERROR] Tests run: 1, Failures: 1, Errors: 0, Skipped: 0`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	if len(result.TestResult.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(result.TestResult.Failures))
	}

	failure := result.TestResult.Failures[0]
	if failure.TestName != "testMethodName(com.example.MyTest)" {
		t.Errorf("unexpected test name: %s", failure.TestName)
	}
	if failure.Message != "assertion failed" {
		t.Errorf("unexpected message: %s", failure.Message)
	}
}

func TestMavenParser_NoTestResult(t *testing.T) {
	output := `[INFO] BUILD SUCCESS`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	// No summary found and no failures = nil TestResult
	if result.TestResult != nil {
		t.Errorf("expected nil TestResult, got %+v", result.TestResult)
	}
}

func TestMavenParser_CompileNoTestResult(t *testing.T) {
	output := `[INFO] BUILD SUCCESS`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if result.TestResult != nil {
		t.Errorf("expected nil TestResult for Compile, got %+v", result.TestResult)
	}
}

func TestMavenParser_WindowsPath(t *testing.T) {
	output := `[ERROR] C:\Users\dev\myapp\src\main\java\App.java:[10,5] error: cannot find symbol`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(result.Issues))
	}

	if result.Issues[0].File != "C:\\Users\\dev\\myapp\\src\\main\\java\\App.java" {
		t.Errorf("unexpected file path: %s", result.Issues[0].File)
	}
}

func TestMavenParser_ErrorWithoutColumn(t *testing.T) {
	output := `[ERROR] /path/to/File.java:[10] some error message`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(result.Issues))
	}

	if result.Issues[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Issues[0].Line)
	}
	if result.Issues[0].Column != 0 {
		t.Errorf("expected column 0 (unset), got %d", result.Issues[0].Column)
	}
}

func TestMavenParser_ParameterizedTestFailures(t *testing.T) {
	output := `[INFO] Results:
[ERROR] Failures:
[ERROR]   testAdd[0](com.example.ParamTest): expected 4 but was 5
[ERROR]   testAdd[1, 2](com.example.ParamTest): expected 6 but was 7
[ERROR]   display name #1: assertion failed
[ERROR]   test-with-hyphen: failed

[ERROR] Tests run: 4, Failures: 4, Errors: 0, Skipped: 0`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	if len(result.TestResult.Failures) != 4 {
		t.Fatalf("expected 4 failures, got %d", len(result.TestResult.Failures))
	}

	// Check parameterized test with [0]
	if result.TestResult.Failures[0].TestName != "testAdd[0](com.example.ParamTest)" {
		t.Errorf("unexpected test name for parameterized[0]: %s", result.TestResult.Failures[0].TestName)
	}

	// Check parameterized test with [1, 2]
	if result.TestResult.Failures[1].TestName != "testAdd[1, 2](com.example.ParamTest)" {
		t.Errorf("unexpected test name for parameterized[1,2]: %s", result.TestResult.Failures[1].TestName)
	}

	// Check display name with # and spaces
	if result.TestResult.Failures[2].TestName != "display name #1" {
		t.Errorf("unexpected test name for display name: %s", result.TestResult.Failures[2].TestName)
	}

	// Check test with hyphen
	if result.TestResult.Failures[3].TestName != "test-with-hyphen" {
		t.Errorf("unexpected test name for hyphenated: %s", result.TestResult.Failures[3].TestName)
	}
}

func TestMavenParser_FailureSectionWithInfoSpacers(t *testing.T) {
	// Bare [INFO]/[ERROR] spacer lines within failure sections should be ignored
	// They should not end the section or pollute failure details
	output := `[ERROR] Failures:
[ERROR]   AppTest.testOne:10 first failure
[INFO]
[ERROR]
[ERROR]   AppTest.testTwo:20 second failure
[ERROR] Tests run: 5, Failures: 2, Errors: 0, Skipped: 0`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	// Both failures should be captured - bare spacer lines don't end section
	if len(result.TestResult.Failures) != 2 {
		t.Errorf("expected 2 failures captured, got %d", len(result.TestResult.Failures))
	}

	// Verify spacer lines didn't pollute details
	for i, f := range result.TestResult.Failures {
		if f.Detail == "[INFO]" || f.Detail == "[ERROR]" {
			t.Errorf("failure %d has spacer line in detail: %q", i, f.Detail)
		}
	}

	if result.TestResult.Failed != 2 {
		t.Errorf("expected 2 failed from summary, got %d", result.TestResult.Failed)
	}
}

func TestMavenParser_FailureSectionEndsOnResults(t *testing.T) {
	// Ensure failure section ends on "Results:" line
	output := `[ERROR] Failures:
[ERROR]   AppTest.testOne:10 first failure
[INFO] Results:
[INFO]
[ERROR] Tests run: 5, Failures: 1, Errors: 0, Skipped: 0`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	if len(result.TestResult.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(result.TestResult.Failures))
	}

	if result.TestResult.Failures[0].TestName != "AppTest.testOne:10" {
		t.Errorf("unexpected test name: %s", result.TestResult.Failures[0].TestName)
	}
}

func TestMavenParser_FailureMessageContainsResults(t *testing.T) {
	// Failure message containing "Results:" should NOT terminate section early
	output := `[ERROR] Failures:
[ERROR]   AppTest.testOne:10 Results: expected but got none
[ERROR]   AppTest.testTwo:20 Tests run: check failed

[ERROR] Tests run: 5, Failures: 2, Errors: 0, Skipped: 0`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	// Both failures should be captured - message text shouldn't trigger early termination
	if len(result.TestResult.Failures) != 2 {
		t.Fatalf("expected 2 failures, got %d", len(result.TestResult.Failures))
	}

	if result.TestResult.Failures[0].Message != "Results: expected but got none" {
		t.Errorf("unexpected first message: %s", result.TestResult.Failures[0].Message)
	}
	if result.TestResult.Failures[1].Message != "Tests run: check failed" {
		t.Errorf("unexpected second message: %s", result.TestResult.Failures[1].Message)
	}
}

func TestMavenParser_PerClassSummarySkipped(t *testing.T) {
	// Per-class summaries (with "-- in ClassName" suffix) should be skipped
	// Only the final summary line should be counted
	output := `[INFO] Running com.example.AppTest
[ERROR] Tests run: 6, Failures: 1, Errors: 0, Skipped: 1, Time elapsed: 0.024 s <<< FAILURE! -- in com.example.AppTest
[INFO] Running com.example.HelperTest
[INFO] Tests run: 2, Failures: 0, Errors: 0, Skipped: 0, Time elapsed: 0.002 s -- in com.example.HelperTest
[INFO] Results:
[ERROR] Tests run: 8, Failures: 1, Errors: 0, Skipped: 1`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Test)

	if result.TestResult == nil {
		t.Fatal("expected TestResult, got nil")
	}

	// Should use only final summary: 8 run, 1 fail, 0 error, 1 skip
	// Passed = 8 - 1 - 0 - 1 = 6
	if result.TestResult.Passed != 6 {
		t.Errorf("expected 6 passed (from final summary only), got %d", result.TestResult.Passed)
	}
	if result.TestResult.Failed != 1 {
		t.Errorf("expected 1 failed, got %d", result.TestResult.Failed)
	}
	if result.TestResult.Skipped != 1 {
		t.Errorf("expected 1 skipped, got %d", result.TestResult.Skipped)
	}
}

func TestMavenParser_ErrorDeduplication(t *testing.T) {
	// Maven outputs errors twice (compiler output + summary)
	// Parser should deduplicate by file:line:message
	output := `[INFO] --- maven-compiler-plugin:3.8.1:compile (default-compile) @ myapp ---
[ERROR] /path/to/File.java:[10,5] cannot find symbol
[ERROR] /path/to/File.java:[20,3] incompatible types
[ERROR] /path/to/File.java:[10,5] cannot find symbol
[ERROR]   symbol: variable foo
[ERROR] /path/to/File.java:[20,3] incompatible types
[INFO] BUILD FAILURE`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	// Should have only 2 unique errors (deduplicated)
	if len(result.Issues) != 2 {
		t.Fatalf("expected 2 deduplicated issues, got %d", len(result.Issues))
	}

	// First error
	if result.Issues[0].Line != 10 {
		t.Errorf("expected first error on line 10, got %d", result.Issues[0].Line)
	}
	if result.Issues[0].Message != "cannot find symbol" {
		t.Errorf("unexpected first message: %s", result.Issues[0].Message)
	}

	// Second error
	if result.Issues[1].Line != 20 {
		t.Errorf("expected second error on line 20, got %d", result.Issues[1].Line)
	}
	if result.Issues[1].Message != "incompatible types" {
		t.Errorf("unexpected second message: %s", result.Issues[1].Message)
	}
}

func TestMavenParser_WarningDeduplication(t *testing.T) {
	// Warnings should also be deduplicated
	output := `[WARNING] /path/to/File.java:[10,1] deprecated API usage
[WARNING] /path/to/File.java:[10,1] deprecated API usage
[INFO] BUILD SUCCESS`

	p := NewMavenParser()
	result := p.Parse([]byte(output), runner.Compile)

	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 deduplicated warning, got %d", len(result.Issues))
	}

	if result.Issues[0].Severity != Warning {
		t.Errorf("expected Warning severity, got %s", result.Issues[0].Severity)
	}
}
