# AgentBuild Handoff

## Current State
- **Phase**: 1 (MVP)
- **Status**: T1.1 complete, ready for Gradle implementation
- **Build systems**: Maven (done), Gradle (next)

## Completed
- [x] Go module initialized (`github.com/brenzim/agentbuild`)
- [x] Directory structure created
- [x] Planning docs structure established
- [x] T1.0: MVP scaffold + CLI setup
  - Cobra CLI with root, compile, test, run commands
  - All global flags implemented
  - Build system auto-detection (Maven, Gradle, NPM, Cargo)
  - Core interfaces defined (Runner, Parser, Formatter)
  - Text formatter implemented

## In Progress
- [ ] T1.2: Gradle runner + parser

## Recently Completed
- [x] T1.1: Maven runner + parser → [Planning Doc](docs/planning/T1.1-maven-runner-parser.md)
  - MavenRunner with wrapper detection (./mvnw, Windows .cmd/.bat)
  - MavenParser with compilation error/warning extraction
  - Test result parsing with pass/fail/skip counts
  - Test failure extraction (JUnit 4 & 5, parameterized tests)
  - KnownCounts field for unknown test totals
  - CLI commands wired to runner/parser pipeline
  - Code review fixes: Windows fallback, regex anchoring, spacer filtering

## Key Decisions
- Use `./gradlew` and `./mvnw` wrappers when present
- Support `--dir` flag (default: cwd)
- Target JUnit 4 & 5 for test parsing
- Buffered output parsing for MVP (streaming later)

## Original Spec

All features have been created based on the initial spec found at [docs/spec.md](docs/spec.md). 

## Directory Structure
```
cmd/           # Cobra commands (root, compile, test, run)
detect/        # Build system auto-detection
runner/        # Build command execution
parser/        # Output parsing (error/warning extraction)
output/        # Formatters (text, json)
docs/planning/ # Feature planning docs
```

## Next Steps
1. T1.2: Implement Gradle runner + parser
2. T1.3: JSON formatter

## Testing
- Unit tests: `go test ./...`
- Integration tests (Maven required): `go test -tags=integration ./integration`
  - Integration tests are build-tagged and excluded from default `go test ./...`
