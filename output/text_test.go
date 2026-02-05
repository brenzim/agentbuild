package output

import (
	"strings"
	"testing"
	"time"

	"github.com/brenzim/agentbuild/parser"
	"github.com/brenzim/agentbuild/runner"
)

func TestTextFormatter_SuccessWithWarnings(t *testing.T) {
	f := NewTextFormatter(10, 5, false)
	result := BuildResult{
		Status:   StatusOK,
		Command:  runner.Compile,
		Elapsed:  4200 * time.Millisecond,
		Warnings: 2,
		Errors:   0,
	}

	got := f.Format(result)

	// Spec: [OK] compile (4.2s) | warnings: 2
	if !strings.Contains(got, "[OK]") {
		t.Error("expected [OK] in output")
	}
	if !strings.Contains(got, "warnings: 2") {
		t.Error("expected 'warnings: 2' in output")
	}
	if strings.Contains(got, "errors:") {
		t.Error("success output should not contain 'errors:'")
	}
}

func TestTextFormatter_SuccessNoWarnings(t *testing.T) {
	f := NewTextFormatter(10, 5, false)
	result := BuildResult{
		Status:   StatusOK,
		Command:  runner.Compile,
		Elapsed:  1500 * time.Millisecond,
		Warnings: 0,
		Errors:   0,
	}

	got := f.Format(result)

	// Should just be: [OK] compile (1.5s)
	if !strings.Contains(got, "[OK]") {
		t.Error("expected [OK] in output")
	}
	if strings.Contains(got, "warnings:") {
		t.Error("output should not contain 'warnings:' when there are none")
	}
	if strings.Contains(got, "errors:") {
		t.Error("output should not contain 'errors:' when there are none")
	}
}

func TestTextFormatter_FailureWithErrors(t *testing.T) {
	f := NewTextFormatter(10, 5, false)
	result := BuildResult{
		Status:  StatusFail,
		Command: runner.Compile,
		Elapsed: 1300 * time.Millisecond,
		Errors:  3,
		Issues: []parser.Issue{
			{Severity: parser.Error, File: "Foo.java", Line: 42, Message: "cannot find symbol"},
			{Severity: parser.Error, File: "Bar.java", Line: 17, Message: "incompatible types"},
			{Severity: parser.Error, File: "Bar.java", Line: 23, Message: "missing return statement"},
		},
	}

	got := f.Format(result)

	// Spec: [FAIL] compile (1.3s) | errors: 3
	if !strings.Contains(got, "[FAIL]") {
		t.Error("expected [FAIL] in output")
	}
	if !strings.Contains(got, "errors: 3") {
		t.Error("expected 'errors: 3' in output")
	}
	if !strings.Contains(got, "Foo.java:42") {
		t.Error("expected error location in output")
	}
}

func TestTextFormatter_ErrorTruncation(t *testing.T) {
	f := NewTextFormatter(2, 5, false) // Max 2 errors
	result := BuildResult{
		Status:  StatusFail,
		Command: runner.Compile,
		Elapsed: 1 * time.Second,
		Errors:  5,
		Issues: []parser.Issue{
			{Severity: parser.Error, File: "A.java", Line: 1, Message: "error 1"},
			{Severity: parser.Error, File: "B.java", Line: 2, Message: "error 2"},
			{Severity: parser.Error, File: "C.java", Line: 3, Message: "error 3"},
			{Severity: parser.Error, File: "D.java", Line: 4, Message: "error 4"},
			{Severity: parser.Error, File: "E.java", Line: 5, Message: "error 5"},
		},
	}

	got := f.Format(result)

	// Should show first 2 errors and truncation message
	if !strings.Contains(got, "A.java:1") {
		t.Error("expected first error in output")
	}
	if !strings.Contains(got, "B.java:2") {
		t.Error("expected second error in output")
	}
	if strings.Contains(got, "C.java:3") {
		t.Error("third error should be truncated")
	}
	if !strings.Contains(got, "... and 3 more errors") {
		t.Error("expected truncation message")
	}
}

func TestTextFormatter_TestFailures(t *testing.T) {
	f := NewTextFormatter(10, 5, false)
	result := BuildResult{
		Status:  StatusFail,
		Command: runner.Test,
		Elapsed: 8100 * time.Millisecond,
		Tests: &parser.TestResult{
			Passed:      45,
			Failed:      2,
			Skipped:     0,
			KnownCounts: true,
			Failures: []parser.TestFailure{
				{TestName: "com.example.UserServiceTest.testCreateUser", Message: "Expected: 200\nActual:   404"},
				{TestName: "com.example.OrderServiceTest.testCheckout", Message: "java.lang.NullPointerException"},
			},
		},
	}

	got := f.Format(result)

	// Spec: [FAIL] test (8.1s) | 45 passed, 2 failed, 0 skipped
	if !strings.Contains(got, "[FAIL]") {
		t.Error("expected [FAIL] in output")
	}
	if !strings.Contains(got, "45 passed, 2 failed, 0 skipped") {
		t.Error("expected test summary in output")
	}
	// Spec: FAIL com.example.UserServiceTest.testCreateUser
	if !strings.Contains(got, "FAIL com.example.UserServiceTest.testCreateUser") {
		t.Error("expected test failure name with FAIL prefix")
	}
	if !strings.Contains(got, "Expected: 200") {
		t.Error("expected failure message in output")
	}
}

func TestTextFormatter_TestFailureTruncation(t *testing.T) {
	f := NewTextFormatter(10, 2, false) // Max 2 test failures
	result := BuildResult{
		Status:  StatusFail,
		Command: runner.Test,
		Elapsed: 5 * time.Second,
		Tests: &parser.TestResult{
			Passed:      10,
			Failed:      5,
			Skipped:     0,
			KnownCounts: true,
			Failures: []parser.TestFailure{
				{TestName: "Test1", Message: "failed 1"},
				{TestName: "Test2", Message: "failed 2"},
				{TestName: "Test3", Message: "failed 3"},
				{TestName: "Test4", Message: "failed 4"},
				{TestName: "Test5", Message: "failed 5"},
			},
		},
	}

	got := f.Format(result)

	if !strings.Contains(got, "FAIL Test1") {
		t.Error("expected first test failure")
	}
	if !strings.Contains(got, "FAIL Test2") {
		t.Error("expected second test failure")
	}
	if strings.Contains(got, "FAIL Test3") {
		t.Error("third test failure should be truncated")
	}
	if !strings.Contains(got, "... and 3 more test failures") {
		t.Error("expected truncation message")
	}
}

func TestTextFormatter_SuccessShowWarningsDetails(t *testing.T) {
	// When ShowWarnings is true and build succeeds, warning details should be shown
	f := NewTextFormatter(10, 5, true) // ShowWarnings = true
	result := BuildResult{
		Status:   StatusOK,
		Command:  runner.Compile,
		Elapsed:  2 * time.Second,
		Warnings: 2,
		Errors:   0,
		Issues: []parser.Issue{
			{Severity: parser.Warning, File: "Foo.java", Line: 10, Message: "deprecated API"},
			{Severity: parser.Warning, File: "Bar.java", Line: 20, Message: "unchecked cast"},
		},
	}

	got := f.Format(result)

	// Should show [OK] status
	if !strings.Contains(got, "[OK]") {
		t.Error("expected [OK] in output")
	}
	if !strings.Contains(got, "warnings: 2") {
		t.Error("expected 'warnings: 2' in status line")
	}
	// Should show warning details even on success
	if !strings.Contains(got, "Foo.java:10") {
		t.Error("expected first warning location in output")
	}
	if !strings.Contains(got, "deprecated API") {
		t.Error("expected first warning message in output")
	}
	if !strings.Contains(got, "Bar.java:20") {
		t.Error("expected second warning location in output")
	}
}

func TestTextFormatter_SuccessNoWarningsDetails(t *testing.T) {
	// When ShowWarnings is false, warning details should NOT be shown even if warnings exist
	f := NewTextFormatter(10, 5, false) // ShowWarnings = false
	result := BuildResult{
		Status:   StatusOK,
		Command:  runner.Compile,
		Elapsed:  2 * time.Second,
		Warnings: 1,
		Errors:   0,
		Issues: []parser.Issue{
			{Severity: parser.Warning, File: "Foo.java", Line: 10, Message: "deprecated API"},
		},
	}

	got := f.Format(result)

	// Should show warning count in status
	if !strings.Contains(got, "warnings: 1") {
		t.Error("expected 'warnings: 1' in status line")
	}
	// Should NOT show warning details
	if strings.Contains(got, "Foo.java:10") {
		t.Error("warning details should not be shown when ShowWarnings is false")
	}
}
