# GitHub Issues to Create

Create these issues in `brenzim/agentbuild` when ready.

---

## Issue #1: T1.0: MVP scaffold + CLI setup

**Labels**: `phase-1`

### Goal
Set up foundational project structure with cobra CLI, global flags, and subcommands.

### Scope
- Cobra CLI with root command
- Subcommands: `compile`, `test`, `run`
- Global flags: `--system`, `--format`, `--dir`, `--max-errors`, `--max-test-failures`, `--show-warnings`, `--verbose`
- Core interfaces (Runner, Parser, Formatter)
- Build system detection

### Planning Doc
See `docs/planning/T1.0-mvp-scaffold.md`

### Acceptance Criteria
- [ ] `go build` succeeds
- [ ] `agentbuild --help` shows all commands and flags
- [ ] `agentbuild compile` detects build system from project files
- [ ] `--dir` flag changes working directory

---

## Issue #2: T1.1: Maven runner + parser

**Labels**: `phase-1`
**Depends On**: #1

### Goal
Implement Maven build execution and output parsing.

### Scope
- Maven runner (execute `mvn` or `./mvnw`)
- Command mapping: compile → `compile`, test → `test`, run → `exec:java`
- Parser for Maven output:
  - `[ERROR]` extraction with file/line info
  - `[WARNING]` extraction
  - Test result summary parsing
  - JUnit 4/5 failure extraction

### Acceptance Criteria
- [ ] `agentbuild compile` runs `mvn compile` and returns filtered output
- [ ] Compilation errors extracted with file:line info
- [ ] `agentbuild test` parses test results (passed/failed/skipped)
- [ ] Test failures include assertion details
- [ ] Prefers `./mvnw` when present

---

## Issue #3: T1.2: Gradle runner + parser

**Labels**: `phase-1`
**Depends On**: #1

### Goal
Implement Gradle build execution and output parsing.

### Scope
- Gradle runner (execute `gradle` or `./gradlew`)
- Command mapping: compile → `compileJava`, test → `test`, run → `run`
- Parser for Gradle output:
  - Kotlin errors (`e: /path:line:col message`)
  - Java errors (`/path:line: error: message`)
  - Test result summary
  - JUnit 4/5 failure extraction

### Acceptance Criteria
- [ ] `agentbuild compile` runs gradle and returns filtered output
- [ ] Compilation errors extracted with file:line info
- [ ] `agentbuild test` parses test results
- [ ] Test failures include assertion details
- [ ] Prefers `./gradlew` when present

---

## Issue #4: T1.3: JSON output formatter

**Labels**: `phase-1`
**Depends On**: #1, #2 or #3

### Goal
Add JSON output format for programmatic agent consumption.

### Scope
- JSON formatter implementing Formatter interface
- `--format json` flag support
- Structured output with status, errors, test results

### Output Format
```json
{
  "status": "fail",
  "command": "compile",
  "system": "maven",
  "elapsed_seconds": 1.3,
  "warnings": 0,
  "errors": 3,
  "error_details": [...]
}
```

### Acceptance Criteria
- [ ] `agentbuild --format json compile` returns valid JSON
- [ ] All fields populated correctly
- [ ] Test results included when running test command
