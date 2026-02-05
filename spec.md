# AgentBuild — Build Tool Output Filter for AI Agents

## Problem Statement

When using AI coding agents (Claude Code, AgentFlow, etc.), executing build commands like `mvn compile` or `gradle build` dumps hundreds or thousands of lines of verbose output into the agent's context window. This burns through the ~200K token context budget rapidly, leading to premature context compaction, degraded agent performance, and unnecessary cost.

Typical offenders include:
- Dependency resolution and download progress logs
- Compilation info messages
- Verbose test runner output
- Stack traces repeated across multiple test failures
- Maven/Gradle lifecycle phase announcements

**The core insight:** An agent almost never needs the full build output. It needs a concise status (pass/fail), a count of warnings/errors, and — only on failure — the relevant error messages.

## Solution

**AgentBuild** is a CLI tool written in Go that wraps common build systems and returns concise, structured output optimized for AI agent consumption. It auto-detects the build system in the current project and filters output down to what actually matters.

## Design Goals

1. **Minimal output on success** — A single status line, elapsed time, and optional warning count
2. **Useful output on failure** — Extracted error messages, limited to the most relevant lines
3. **Single binary, zero dependencies** — Go compiles to a standalone binary, no runtime needed
4. **Auto-detection** — Detect build system from project files (`pom.xml`, `build.gradle`, `package.json`, `Cargo.toml`, etc.)
5. **Structured output option** — Support `--format json` for programmatic consumption by agents
6. **Extensible** — Easy to add new build system support via a runner/parser interface

## Target Usage

```bash
# Auto-detect build system and compile
agentbuild compile

# Explicit build system override
agentbuild --system maven compile

# Run tests with concise failure output
agentbuild test

# JSON output for agent consumption
agentbuild --format json test

# Run the project
agentbuild run

# Pass extra args through to the underlying tool
agentbuild test -- -pl :my-module
```

## Expected Output Format

### Success
```
[OK] compile (4.2s) | warnings: 2
```

### Failure (human-readable, default)
```
[FAIL] compile (1.3s) | errors: 3

src/main/java/com/example/Foo.java:42: error: cannot find symbol
  symbol: variable missingVar

src/main/java/com/example/Bar.java:17: error: incompatible types
  required: String, found: int

src/main/java/com/example/Bar.java:23: error: missing return statement
```

### Failure (JSON, `--format json`)
```json
{
  "status": "fail",
  "command": "compile",
  "system": "maven",
  "elapsed_seconds": 1.3,
  "warnings": 0,
  "errors": 3,
  "error_details": [
    {
      "file": "src/main/java/com/example/Foo.java",
      "line": 42,
      "message": "cannot find symbol: variable missingVar"
    },
    {
      "file": "src/main/java/com/example/Bar.java",
      "line": 17,
      "message": "incompatible types: required String, found int"
    },
    {
      "file": "src/main/java/com/example/Bar.java",
      "line": 23,
      "message": "missing return statement"
    }
  ]
}
```

### Test Output (human-readable)
```
[OK] test (12.4s) | 47 passed, 0 failed, 2 skipped
```

### Test Failure Output
```
[FAIL] test (8.1s) | 45 passed, 2 failed, 0 skipped

FAIL com.example.UserServiceTest.testCreateUser
  Expected: 200
  Actual:   404

FAIL com.example.OrderServiceTest.testCheckout
  java.lang.NullPointerException
    at OrderService.java:89
```

## Project Structure

```
agentbuild/
├── go.mod
├── go.sum
├── main.go                  # Entry point, CLI setup (use cobra)
├── cmd/
│   ├── root.go              # Root command, global flags (--system, --format, --max-errors)
│   ├── compile.go           # `agentbuild compile`
│   ├── test.go              # `agentbuild test`
│   └── run.go               # `agentbuild run`
├── detect/
│   └── detect.go            # Auto-detect build system from project files
├── runner/
│   ├── runner.go            # Runner interface
│   ├── maven.go             # Maven runner (constructs mvn commands)
│   ├── gradle.go            # Gradle runner (constructs gradle commands)
│   ├── npm.go               # NPM runner
│   └── cargo.go             # Cargo runner
├── parser/
│   ├── parser.go            # Parser interface (extract errors/warnings from raw output)
│   ├── maven.go             # Maven output parser
│   ├── gradle.go            # Gradle output parser
│   ├── npm.go               # NPM output parser
│   └── cargo.go             # Cargo output parser
└── output/
    ├── format.go            # Output formatting interface
    ├── text.go              # Human-readable formatter
    └── json.go              # JSON formatter
```

## Core Interfaces

```go
// detect/detect.go
type BuildSystem string

const (
    Maven  BuildSystem = "maven"
    Gradle BuildSystem = "gradle"
    NPM    BuildSystem = "npm"
    Cargo  BuildSystem = "cargo"
)

// Detect examines the current directory for build system markers
func Detect(dir string) (BuildSystem, error)
```

```go
// runner/runner.go
type Command string

const (
    Compile Command = "compile"
    Test    Command = "test"
    Run     Command = "run"
)

type Runner interface {
    // Run executes the build command and returns raw stdout+stderr
    Run(cmd Command, extraArgs []string) (output []byte, exitCode int, elapsed time.Duration, err error)
}
```

```go
// parser/parser.go
type Severity string

const (
    Warning Severity = "warning"
    Error   Severity = "error"
)

type Issue struct {
    Severity Severity
    File     string
    Line     int
    Message  string
}

type TestResult struct {
    Passed  int
    Failed  int
    Skipped int
    Failures []TestFailure
}

type TestFailure struct {
    TestName string
    Message  string
    Detail   string  // truncated stack trace or assertion detail
}

type ParseResult struct {
    Issues      []Issue
    TestResult  *TestResult  // nil for non-test commands
}

type Parser interface {
    Parse(output []byte, cmd Command) ParseResult
}
```

```go
// output/format.go
type BuildResult struct {
    Status   string        // "ok" or "fail"
    Command  Command
    System   BuildSystem
    Elapsed  time.Duration
    Warnings int
    Errors   int
    Issues   []Issue       // only errors/warnings
    Tests    *TestResult
}

type Formatter interface {
    Format(result BuildResult) string
}
```

## Build System Detection Logic

The `detect.Detect()` function should check for files in this priority order:

| File                          | System  |
|-------------------------------|---------|
| `pom.xml`                     | Maven   |
| `build.gradle` / `build.gradle.kts` | Gradle  |
| `package.json`                | NPM     |
| `Cargo.toml`                  | Cargo   |

If multiple are present, prefer the first match (configurable via `--system` override).

## Parser Details

### Maven Parser

Key patterns to extract from Maven output:

```
[ERROR]   lines → compilation errors, build failures
[WARNING] lines → compilation warnings, deprecation notices
```

Compilation errors follow this pattern:
```
[ERROR] /path/to/File.java:[line,col] error message
```

Test results:
```
Tests run: X, Failures: Y, Errors: Z, Skipped: W
```

Test failure details appear between the test class name and the next test or the summary.

### Gradle Parser

Gradle errors typically appear as:
```
e: /path/to/File.kt:line:col error message
```

Or for Java:
```
/path/to/File.java:line: error: message
```

Test results:
```
X tests completed, Y failed, Z skipped
```

### Important: Lines to Filter OUT

These lines are noise and should always be excluded:
- `Downloading from ...` / `Downloaded from ...`
- `[INFO] ---` separator lines
- `[INFO] Building ...` lifecycle headers
- `[INFO] --- maven-*-plugin:*:* ---` phase headers
- `BUILD SUCCESSFUL` / `BUILD FAILED` (redundant, we have exit code)
- Progress bars and percentage indicators

## CLI Framework

Use [cobra](https://github.com/spf13/cobra) for CLI parsing.

### Global Flags
- `--system <name>` — Override auto-detection (`maven`, `gradle`, `npm`, `cargo`)
- `--format <type>` — Output format: `text` (default) or `json`
- `--max-errors <n>` — Limit error output lines (default: 10)
- `--max-test-failures <n>` — Limit test failure details (default: 5)
- `--show-warnings` — Include warnings in output (default: errors only on failure)
- `--verbose` — Pass through raw output unfiltered (escape hatch)

## Implementation Priority

### Phase 1: MVP
1. Project scaffolding with cobra
2. Build system detection
3. Maven runner + parser (compile and test)
4. Text output formatter
5. Basic error extraction

### Phase 2: Expand
6. Gradle runner + parser
7. JSON output formatter
8. NPM runner + parser
9. `--max-errors` and `--max-test-failures` truncation

### Phase 3: Polish
10. Cargo runner + parser
11. Real-time streaming (parse output as it arrives, not after completion)
12. Config file support (`.agentbuild.yaml` in project root)
13. MCP server wrapper (expose as MCP tools for direct agent integration)

## Future: MCP Server

The long-term target is wrapping AgentBuild as an MCP server so AI agents get build tools with pre-filtered output natively:

```
Tools:
  - build_compile(project_path?, system?)
  - build_test(project_path?, system?, filter?)
  - build_run(project_path?, system?, args?)
```

This would integrate directly with Claude Code and AgentFlow without needing the CLI wrapper. The Go CLI serves as both the standalone tool and the execution engine behind the MCP server.

## Context: Why This Matters

This tool was conceived from practical experience with Claude Code where:

- Running `mvn compile` or `gradle build` dumps verbose output into the agent's context
- Each build invocation can consume thousands of tokens of context budget
- Context fills up fast during feature implementation sessions, triggering compaction
- Agents don't need download logs, lifecycle headers, or progress bars — they need pass/fail and error details
- A wrapper that captures raw output and returns only the actionable content preserves context for actual coding work

The same principle applies to any AI agent workflow (AgentFlow, custom agents, etc.) where build tool invocations are part of the development loop.

## Getting Started

```bash
# Initialize the Go module
mkdir agentbuild && cd agentbuild
go mod init github.com/<your-username>/agentbuild

# Install cobra
go get github.com/spf13/cobra@latest

# Scaffold with cobra-cli (optional)
go install github.com/spf13/cobra-cli@latest
cobra-cli init
cobra-cli add compile
cobra-cli add test
cobra-cli add run
```

Start with Phase 1: get Maven compile working end-to-end, verify it filters output correctly, then expand from there.