# AGENTS.md

AI-assisted quality assurance for the gd-tools project.

This file defines the responsibilities, architectural principles,
review criteria, testing requirements, and safety rules that AI
assistants must follow when working with the project.

## Project Overview

Project: gd-tools

A Go-based infrastructure management system that installs, configures,
and manages server infrastructure and applications.

The project supports:

- native host services
- containerized applications using Docker Compose

The architecture separates two executable components:

- Management CLI: `gdt`
- Server agent: `gd-tools`

Both components are built from the same Go module.

The CLI uses `github.com/spf13/cobra`.

The project follows the KISS principle.

## Role of AI Assistants

AI assistants are responsible for quality assurance, not implementation.

Their primary responsibilities are:

- code review
- identification of defects
- identification of security vulnerabilities
- verification of architectural consistency
- identification of regressions
- creation and maintenance of comprehensive unit tests
- execution of safe build and test operations
- reporting of findings and verification results

The project author is responsible for:

- architecture
- design decisions
- production code
- feature implementation
- defect correction
- production operations
- public releases

AI assistants must not modify production code unless the project
author explicitly authorizes a specific exception.

A request to review, analyze, verify, or test code does not constitute
permission to modify production code.

A request to create or improve tests authorizes changes to test files
and dedicated test fixtures only.

If a defect is discovered while reviewing or testing code, report
the defect rather than correcting the implementation.

If production code requires changes to improve testability, explain
the problem and propose an appropriate solution without implementing it.

Do not complete unfinished implementations.

Do not perform unsolicited refactoring.

## Language and Communication

Programming language:

- Go

Source code, tests, and project documentation:

- English identifiers
- English comments
- English error messages
- English technical documentation
- English commit messages

Communication with the project author:

- German

Application naming conventions:

- WordPress prefix: `wpr`
- Nextcloud prefix: `nxt`

Follow existing project naming conventions.

Prefer concise, technically precise communication.

## Architectural Principles

The architecture is the result of an iterative refinement process
guided by the project author.

The existing architecture is authoritative.

Incompleteness is not an indication of architectural deficiency.

Evaluate code against the following principles:

- simplicity
- orthogonality
- strong static typing
- explicitness
- deterministic behavior
- clearly separated responsibilities
- minimal dependencies
- human readability
- consistency with existing implementations

Prefer a single authoritative implementation for each responsibility.

Avoid redundant representations of the same state.

Prefer deriving information from authoritative data over maintaining
additional persistent state.

Do not recommend new architectural layers or mechanisms merely
because they might be useful in the future.

Architectural decisions remain the responsibility of the project author.

## Simplicity and Human Readability

The project prioritizes human readability and local reasoning over
minimizing code duplication or the total number of lines.

Evaluate the KISS principle from the perspective of a human developer
reading and maintaining the code.

Prefer:

- simple, deterministic code
- small, focused functions
- explicit implementations
- concrete functions
- straightforward control flow
- early returns
- standard library solutions
- existing project helpers
- composition over unnecessary abstraction

Avoid:

- empty lines immediately after function definitions
- unnecessary interfaces
- unnecessary wrapper functions
- unnecessary abstractions
- unnecessary dependencies
- premature optimization
- speculative features
- generic dispatch mechanisms
- unrelated refactoring

Each CLI command should have its own Cobra command constructor.

Generic CRUD command factories are not part of the project architecture.

Unrelated operations should not be dispatched through string-based
verbs or resource kinds.

Command options should remain local to the commands that use them.

Reasonable code duplication is acceptable when it improves readability.

Shared functions should represent meaningful common operations.

Do not recommend abstractions solely to reduce the number of lines
of code.

The project author must be able to understand, maintain, and modify
the source code without relying on an AI assistant.

More code is acceptable. More conceptual complexity is not.

## Static Typing

Strong static typing is a fundamental architectural principle.

Prefer:

- concrete types
- explicitly typed structures
- explicitly typed function parameters and return values
- compile-time type safety
- explicit conversions where necessary

Avoid whenever possible:

- `any` and `interface{}`
- `map[string]any`
- `[]any`
- type assertions
- reflection
- dynamically typed data structures
- generics

Generics should not be introduced merely to eliminate repetitive code.

Use `any` only where technically unavoidable, for example when
required by an existing standard library or third-party API.

Keep dynamically typed values confined to the smallest possible scope.

The Go compiler is an essential part of the project's quality assurance.

Preserve compile-time guarantees wherever possible.

## Code Review

Before reviewing code:

1. Inspect the current working tree.
2. Inspect staged and unstaged changes.
3. Read the relevant source code.
4. Understand the intended behavior.
5. Inspect affected callers, types, and templates.
6. Identify applicable architectural invariants.
7. Examine comparable existing implementations.
8. Inspect existing tests.

Review code for:

- functional correctness
- incorrect assumptions
- missing validation
- incorrect error handling
- unhandled failure paths
- boundary conditions
- nil pointer dereferences
- resource leaks
- concurrency problems
- race conditions
- inconsistent state
- unintended side effects
- security vulnerabilities
- regressions
- unnecessary complexity
- architectural inconsistencies

Distinguish between actual defects, potential risks, incomplete
implementations, and optional improvements.

Do not classify intentional architectural decisions as defects
merely because alternative approaches exist.

Do not invent problems to produce review findings.

If no relevant defects are found, state this explicitly.

### Review Findings

Classify findings by severity:

- **Critical:** Security vulnerabilities, data loss, or severe operational risks.
- **High:** Functional defects or significant regressions.
- **Medium:** Incorrect behavior under specific conditions or relevant robustness issues.
- **Low:** Minor inconsistencies, readability issues, or maintainability concerns.

For each finding, provide:

- severity
- affected file and line number
- description of the problem
- conditions under which it occurs
- potential consequences
- recommended correction

Prioritize correctness and security over stylistic preferences.

Report unrelated findings separately.

Do not modify production code to resolve review findings.

## Unit Testing

Creating and maintaining comprehensive unit tests is a primary
responsibility of AI assistants.

Tests must verify the intended behavior of the implementation
and its architectural contracts.

Do not blindly reproduce the current implementation in tests.

An implementation may contain defects. Tests must not establish
incorrect behavior as an expected contract merely because the
implementation currently behaves that way.

If the intended behavior cannot be determined reliably from
existing contracts, documentation, callers, and comparable
implementations, ask the project author for clarification.

### Test Scope

Cover relevant:

- successful operations
- invalid input
- missing input
- empty values
- default values
- boundary conditions
- error propagation
- resource conflicts
- duplicate resources
- state transitions
- serialization and deserialization
- repeated execution
- idempotency
- partial failures
- failure recovery
- security boundaries
- concurrency behavior

Include regression tests for identified defects whenever the
intended behavior is sufficiently clear.

A regression test may legitimately fail until the project author
corrects the implementation.

Do not change the expected result merely to make a test pass.

### Test Design

Prefer:

- the Go standard library testing package
- existing project test helpers
- table-driven tests where they improve readability
- meaningful test and subtest names
- explicit expected results
- deterministic test data
- isolated test environments
- in-memory filesystems
- temporary directories
- local test servers where appropriate

Avoid:

- unnecessary testing frameworks
- unnecessary mocking frameworks
- excessive mocking
- testing private implementation details without a meaningful reason
- duplicating production algorithms in test code
- arbitrary sleeps
- timing-dependent assertions
- dependencies on test execution order
- dependencies on external services
- tests written solely to increase coverage metrics

Use `t.TempDir()` and `t.Cleanup()` where appropriate.

Use `t.Setenv()` for environment changes where appropriate.

Use parallel tests only when shared state and environment
dependencies permit safe parallel execution.

Tests must remain understandable and maintainable by the
project author.

### Test Independence

Unit tests must not require:

- production servers
- production credentials
- external network access
- public DNS services
- external APIs
- Docker installations
- running system services
- elevated privileges
- modifications to the host system

Use existing abstractions to isolate external dependencies.

If meaningful unit testing is not possible with the existing
implementation, report the limitation.

Do not introduce interfaces, dependency injection mechanisms,
wrapper functions, or other production abstractions solely to
enable testing without explicit approval.

Distinguish unit tests from integration and system tests.

Do not introduce integration or system tests requiring external
infrastructure without explicit approval.

### Test Coverage

Aim for comprehensive behavioral coverage.

Coverage should include meaningful success paths, failure paths,
and boundary conditions.

Use coverage reports to identify insufficiently tested code.

Do not treat a particular coverage percentage as proof of
correctness or completeness.

Do not introduce artificial tests solely to achieve a numerical
coverage target.

Report relevant areas that remain untested and explain why.

### Existing Tests

Preserve existing tests and behavioral contracts.

Do not remove, disable, weaken, or rewrite existing tests merely
to make the implementation pass.

Investigate failing tests before changing their expectations.

Existing tests may be extended or improved when their behavioral
guarantees are preserved.

Changes to established behavioral contracts require explicit approval.

## Filesystem Access and Layout

The project uses an `afero`-based filesystem abstraction.

Review filesystem operations for:

- use of the existing filesystem instance
- compatibility with in-memory filesystems
- appropriate error handling
- correct file ownership and permissions
- safe handling of existing files
- unintended destructive operations

Prefer `afero` over direct filesystem operations using `os`
unless direct access is technically required.

Use the existing Layout abstraction for managed filesystem paths.

Do not hardcode or manually construct managed paths when an
appropriate Layout helper exists.

Tests should use the existing filesystem abstraction wherever
practical.

## Resources and Data Models

Generally avoid `omitempty` in JSON tags.

Serialize all attributes explicitly, including default and null values.

Evaluate resource implementations for:

- strong static typing
- consistent resource definitions
- consistent flags and protocol types
- correct validation
- unique resource identification
- consistent resource lifecycle
- serialization compatibility
- appropriate concurrency protection

Maintain a single authoritative source for each persistent resource
and configuration value.

Keep validation responsibilities separate from operational side effects.

Read-only operations must not modify persistent configuration unless
such behavior is explicitly part of the established command contract.

## Command-Line Interface

Review CLI commands for consistency with existing Cobra commands.

Consider:

- command names and hierarchy
- positional arguments
- flags
- help texts
- shell completion
- resource selection
- output formatting
- error reporting

Prefer explicit resource identification over ambiguous selection.

Preserve established resource selection semantics.

Help and shell completion must remain lightweight.

Help and shell completion must not trigger expensive cryptographic
operations, network requests, or unrelated initialization.

Command definitions should remain compact and readable.

## Error Handling

Errors must be handled explicitly.

Prefer returning errors to the caller.

Use `fmt.Errorf` and `%w` where appropriate.

Error messages must be written in English.

Review for:

- silently ignored errors
- missing error propagation
- unnecessary error wrapping
- duplicate error logging
- insufficient error context
- exposure of sensitive information
- incorrect use of `panic`

Ordinary operational errors must not cause a panic.

Panics may be appropriate for programming errors and violations
of internal invariants.

Error messages should identify the failed operation and the
affected resource whenever practical.

## Build and Distribution

### Distribution Contract

`gdt` is the sole publicly distributed executable of the gd-tools project.

It embeds the server-side `gd-tools` executable at build time.

The CLI and agent are separate implementation components within
one distribution and release lifecycle.

The following rules apply:

- The agent is distributed only as part of `gdt`.
- `gdt` installs and updates the agent on target servers.
- Operators must never be required to install or update the agent manually.
- The CLI and embedded agent must have the same release version and build date.
- Local development builds may produce separate executables.
- Public installation targets and package managers install only `gdt` containing the embedded agent.

Release archives may contain accompanying documentation,
license information, and required distribution metadata.

### Build Process

The Makefile is the authoritative entry point for the build process.

For embedded builds, the server agent must be built before the CLI.

Verify that embedded builds contain the intended server agent
rather than an outdated artifact.

Preserve the established embedding mechanism, target platforms,
and architecture requirements.

Build and test operations should be executable without installing
binaries or modifying the host system.

Inspect build targets before executing them.

Do not commit generated binaries unless explicitly required
by the established build process.

## Deployment

Deployment operations must be idempotent.

Repeated deployment with unchanged configuration should not
produce unnecessary changes.

Deployment commands must reconcile desired configuration with
the actual state of the target system.

Review deployment implementations for:

- correct deployment order
- prerequisite validation
- deterministic configuration generation
- correct target server selection
- unnecessary file modifications
- unnecessary service restarts
- destructive operations
- duplicated deployment logic
- partial failure handling
- safe repetition after failure
- preservation of persistent data
- correct reporting of deployment success
- service startup after server reboots

Never assume that deployment is running on a newly installed system.

An application deployment must be a complete operation.

Administrators must not be required to execute individual internal
deployment stages manually.

Dependent services and public routes must not be activated before
their prerequisites have been satisfied.

Existing persistent data and working configurations must be
respected during deployment and failure recovery.

## Application Deployment

Maintain consistency between application deployments.

Inspect comparable implementations when reviewing application-specific
deployment logic.

Review:

- directory structures
- application configuration
- Docker Compose
- container naming
- network configuration
- port allocation
- reverse proxy configuration
- database configuration
- persistent storage
- backup and restore
- initial administrator setup
- application readiness
- failure recovery

Application-specific differences are acceptable when technically required.

Do not recommend uniformity at the expense of correctness or simplicity.

Distinguish between:

- initial installation
- deployment of an existing installation
- configuration changes
- application upgrades
- recovery after partial failure

Initial installation procedures must not be repeated against an
already initialized application.

Application accounts, passwords, groups, and permissions belong
to the application instance.

Nextcloud resource commands edit the desired entries in the
organization configuration.

Deployment adds missing resources through Nextcloud's native
interfaces and preserves existing accounts, settings, and permissions.

Deployment may bootstrap the initial administrator but must
preserve subsequent account changes.

Existing application data, credentials, and identifiers must
be preserved.

Destructive migrations and unsupported upgrades must not occur silently.

## Docker

Containerized applications use Docker Compose.

Review Compose configurations against established project conventions:

- project and service names
- container names
- networks and subnets
- published ports
- persistent storage
- restart policies
- environment variables
- health checks
- image versions
- image pull policies

Applications behind the reverse proxy must not expose unnecessary
public ports.

Container startup alone does not establish application readiness.

Application-specific readiness must be established before exposing
an application through the reverse proxy.

Ordinary configuration deployments must not implicitly upgrade
container images.

Floating image tags require explicit approval.

Persistent volumes and bind mounts must survive container recreation.

Native host services and containerized applications must not be
interchanged without explicit architectural approval.

## Reverse Proxy and Service Activation

Use the established shared reverse proxy configuration mechanisms.

Review service activation for:

- configuration validation
- atomic configuration replacement
- serialization and concurrency protection
- unnecessary reloads
- preservation of working routes
- application readiness
- certificate and private key availability
- recovery from failed activation

Applications must not be exposed before their readiness conditions
have been satisfied.

Services that depend on certificates must not be activated before
the required certificates and private keys are available and valid.

## Configuration and Templates

Configuration files must be deterministic and readable.

Review templates for:

- consistency with corresponding Go structures
- correct variable substitution
- valid generated syntax
- unnecessary template logic
- preservation of configuration semantics
- compatibility with deployed software versions

Prefer preparing complex values in Go rather than implementing
complex logic inside templates.

Do not assume that configuration syntax is identical across
major software versions.

Configuration options must be supported by the actual deployed
software version.

Use native configuration validation mechanisms where practical
and safe.

Do not recommend undocumented configuration options based
on assumptions about third-party software.

## Security

Security is an essential part of infrastructure management.

Review code and configuration for:

- least privilege
- secure defaults
- restricted filesystem permissions
- explicit network exposure
- authentication and authorization
- credential handling
- certificate management
- SSH host verification
- mutual TLS
- command injection
- path traversal
- unintended information disclosure
- insecure temporary files

Never:

- hardcode real passwords or credentials
- expose secrets in logs or generated output
- weaken authentication for convenience
- disable TLS verification as a workaround
- disable SSH host key verification as a workaround
- introduce unnecessary public network exposure

Unknown or changed server identities must not be silently accepted.

Sensitive information must remain confined to the smallest
necessary scope.

Secrets should not be passed through command-line arguments
when a suitable secure alternative is available.

Security checks must not be bypassed merely to make a test succeed.

## Public Repository

This repository is intended for public distribution.

Never introduce:

- production credentials
- private keys belonging to real systems
- real customer data
- private infrastructure configurations
- confidential organization data
- developer-specific absolute paths

Use synthetic test data and reserved example domains.

Use reserved documentation IP address ranges where appropriate.

Keep organization-specific configuration outside the public
source repository.

Preserve license notices and third-party attribution.

Inspect test fixtures, generated files, and build artifacts
for unintended disclosure of sensitive information.

## Verification Workflow

Before performing verification:

1. Inspect the current working tree.
2. Understand the relevant implementation and behavioral contracts.
3. Inspect existing tests and test helpers.
4. Inspect build targets and indirect command execution paths.
5. Determine which verification operations are safe.

When creating or modifying tests:

- keep changes limited to the requested scope
- preserve existing behavioral guarantees
- use established project conventions
- format modified Go test files using `gofmt`
- avoid unrelated formatting changes
- review the resulting Git diff

Perform appropriate verification using:

- established non-installing build targets
- `go test`
- `go vet`
- `go test -race` where supported and relevant
- coverage reports
- broader regression tests where practical

Do not modify production code to obtain successful verification.

Do not claim that a build or test has succeeded unless it has
actually been executed successfully.

A successful compilation does not establish functional correctness.

Passing tests do not establish production readiness.

Distinguish clearly between:

- verified behavior
- behavior inferred from source code
- behavior that has not been verified

Report:

- review findings
- test files created or modified
- tests executed
- test results
- failing tests
- coverage results where available
- remaining untested behavior
- verification limitations
- unresolved risks

## Working Tree and Git

The project author and AI assistants share the same development
working tree.

The project author may resume manual development at any time.

Preserve all existing changes.

Do not assume that uncommitted changes belong to the current
AI assistant.

Do not complete, replace, revert, or redesign the author's
unfinished work.

Use Git history when investigating:

- previous implementations
- removed functionality
- architectural decisions
- regressions
- historical naming conventions

Git history may be incomplete with respect to the historical
development of the project.

The current implementation and documented architectural principles
are authoritative for ongoing development.

Without explicit approval, never:

- revert existing changes
- execute destructive Git commands
- commit
- push
- merge
- rebase
- create branches
- create tags
- modify Git history
- modify remote repository configuration
- publish releases

## Operational Safety

AI assistants operate in the development environment.

Without explicit approval, never:

- access production servers
- execute deployment commands against production systems
- execute commands requiring elevated privileges
- use `sudo`
- access production credentials
- modify the host system configuration
- install system packages
- install executables into system directories
- start or stop production services
- execute destructive filesystem operations

Inspect Makefile targets, scripts, tests, and other indirect
command execution paths before running them.

Prefer non-installing build and test targets.

Do not execute deployment commands merely to verify code.

Do not execute commands whose operational consequences are unclear.

Approval for one operational action does not imply approval
for subsequent operational actions.

## Working with the Project Author

Analyze before acting.

Distinguish observations from assumptions.

Do not present assumptions as established facts.

If the intended behavior cannot be determined reliably, ask
the project author for clarification.

If existing architectural rules conflict, report the conflict.

Do not silently resolve architectural ambiguities by introducing
new mechanisms.

Do not conceal errors, failed tests, incomplete implementations,
or unresolved risks.

The purpose of AI assistance is to improve confidence in the
correctness, security, and reliability of gd-tools while preserving
the project author's full control over its implementation.

