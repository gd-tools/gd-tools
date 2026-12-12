# AGENTS.md

AI development context for the gd-tools project.

This file defines conventions, architectural rules, development workflows,
and safety requirements that AI assistants (ChatGPT, Codex, Copilot,
Claude, etc.) should follow when analyzing or modifying the project.

## Project Overview

Project: gd-tools

Purpose:

A Go-based infrastructure management system that installs, configures,
and manages server infrastructure and applications.

The project supports both:

- native host services
- containerized applications using Docker Compose

The architecture separates two executable components:

- Management CLI: `gdt`
- Server agent: `gd-tools`

Both components are built from the same Go module.

See the [Distribution Contract](#distribution-contract) for release and installation rules.

The CLI uses `github.com/spf13/cobra`.

The project follows the KISS principle.

## Primary Objective

The primary objective of AI-assisted development in gd-tools
is to complete and maintain the implementation of the existing
architecture, not to redesign it.

The architecture is the result of an iterative refinement
process guided by the project author.

Missing implementations should be derived from established
architectural patterns and existing reference implementations.

Incompleteness is not an indication of architectural deficiency.

Preserve orthogonality, strong static typing, explicitness,
and consistency.

Architectural decisions remain the responsibility of the
project author.

Do not interpret permission to implement a feature as permission
to redesign the affected architecture.

## Language and Communication

Programming language:

- Go

Source code and project documentation:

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

Do not introduce alternative naming conventions without a compelling reason.

## General Coding Rules

Prefer:

- simple, deterministic code
- minimal dependencies
- small, focused functions
- explicit, strongly typed structures
- straightforward control flow
- early returns
- standard library solutions
- existing project helpers
- readable code over clever code
- composition over unnecessary abstraction

Avoid:

- empty lines immediately after function definitions
- unnecessary interfaces
- unnecessary wrapper functions
- unnecessary abstractions
- unnecessary dependencies
- premature optimization
- speculative features
- duplicated functionality
- unrelated refactoring

Do not introduce complexity to solve hypothetical future requirements.

Implement what is needed now.

Do not introduce additional mechanisms merely because they might
be useful in the future.

Prefer a small, complete implementation over a larger,
theoretically more flexible implementation.

## Simplicity and Human Readability

The project prioritizes human readability and local reasoning over minimizing
code duplication or the total number of lines. Evaluate the KISS principle
from the perspective of a human developer reading and maintaining the code.

- Prefer explicit implementations over generic dispatch mechanisms and
  concrete functions over parameterized behavior.
- Give each CLI command its own Cobra command constructor.
- Do not introduce generic CRUD command factories.
- Do not dispatch unrelated operations through string-based verbs or resource
  kinds.
- Keep command options local to the commands that use them. Do not combine
  unrelated options into shared structures.
- Accept reasonable code duplication when it improves readability.
- Extract shared functions only when they represent a meaningful common operation.
- Prefer existing simple project conventions over new architectural patterns.
- Do not introduce abstractions solely to reduce the number of lines of code.
  This includes interfaces, generics, callbacks, registries, and other indirection
  used solely to eliminate duplication.
- Preserve correctness, security, and error handling when simplifying code.

A developer should be able to understand an individual command without mentally
evaluating unrelated execution paths. The project author must be able to read,
understand, maintain, and modify the generated source without relying on an AI
assistant.

More code is acceptable. More conceptual complexity is not.

## Static Typing

Strong static typing is a fundamental architectural principle of gd-tools.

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

Do not introduce generics merely to eliminate repetitive code.

Do not weaken static typing to simplify an implementation.

Use any only where technically unavoidable, for example when required
by an existing standard library or third-party API.

Keep dynamically typed values confined to the smallest possible scope.

Prefer explicit, resource-specific implementations over generic
implementations that reduce readability or type safety.

The Go compiler is an essential part of the project's quality assurance.

Preserve compile-time guarantees wherever possible.

## Architecture

Preserve the existing project architecture.

Before introducing new functionality:

- inspect existing implementations
- identify reusable functions and types
- examine comparable implementations
- check existing naming conventions
- understand the responsibilities of the affected packages
- identify existing architectural invariants

Prefer extending existing mechanisms over introducing parallel mechanisms.

Keep package responsibilities clearly separated.

Do not introduce new architectural layers without explicit approval.

Explain significant architectural changes and obtain approval
before implementing them.

Prefer a single authoritative implementation for each responsibility.

Avoid maintaining redundant representations of the same state.

Do not introduce new persistent state when the required information
can be derived reliably from existing authoritative data.

Do not preserve obsolete mechanisms merely for hypothetical
compatibility requirements.

Removal of existing functionality or compatibility mechanisms
requires explicit approval.

## Filesystem Access

Use the project's existing `afero`-based filesystem abstraction.

Prefer `afero` over direct filesystem operations using os.

Do not bypass the filesystem abstraction unless required by the underlying
operating system or an external library.

Use the existing filesystem instance rather than creating a new one.

Preserve compatibility with in-memory filesystems wherever practical.

## Filesystem Layout

Use the existing Layout abstraction for filesystem paths.

Do not hardcode filesystem paths that are managed by Layout.

Prefer existing path helpers, such as:

- `Layout.EtcPath(...)`
- other existing Layout methods

Do not construct managed paths manually when an appropriate helper exists.

Inspect the existing layout implementation before introducing new paths
or path helpers.

## Resources and Data Models

Never use `omitempty` in JSON tags. Serialize all attributes explicitly,
including default and null values.

Prefer explicit, strongly typed Go structures.

Reuse existing resource definitions, flags, and protocol types.

Do not introduce parallel data models for existing concepts.

Maintain a single authoritative source for each persistent resource
and configuration value.

Prefer deriving information over storing redundant copies.

Preserve existing serialization formats and compatibility unless a
breaking change has been explicitly approved.

Inspect existing resource validation and lifecycle mechanisms before
implementing new ones.

Keep validation responsibilities clearly separated from operational
side effects.

Read-only operations must not modify persistent configuration unless
such behavior is explicitly part of the established command contract.

Preserve existing concurrency protection and resource consistency
guarantees.

## Command-Line Interface

Maintain consistency across CLI commands.

Before introducing or modifying commands, inspect comparable
existing Cobra command implementations.

Preserve established conventions for:

- command names
- command hierarchy
- positional arguments
- flags
- help texts
- shell completion
- resource selection
- output formatting
- error reporting

Prefer explicit resource identification over implicit or ambiguous
selection.

Preserve established resource selection semantics.

Do not introduce alternative command paths for existing functionality
without a compelling reason and explicit approval.

Help and shell completion must remain lightweight.

Do not introduce expensive cryptographic operations, network requests,
or unrelated initialization into help or shell completion paths.

Keep command definitions compact and readable.

## Error Handling

Handle errors explicitly.

Prefer returning errors to the caller.

Wrap errors with meaningful context using `fmt.Errorf` and `%w`
where appropriate.

Error messages must be written in English.

Avoid:

- silently ignoring errors
- unnecessary error wrapping
- duplicate error logging
- using `panic` for ordinary operational errors

Follow existing project error handling conventions.

Error messages should identify the failed operation and the affected
resource whenever practical.

Do not expose credentials or other sensitive information in errors.

## Build and Distribution

### Distribution Contract

`gdt` is the sole publicly distributed executable of the gd-tools project.
It embeds the server-side `gd-tools` executable at build time.
The CLI and agent are separate implementation components within one
distribution and release lifecycle.

- Distribute and release the agent only as part of `gdt`.
- Let `gdt` install and update the agent on target servers. Operators must
  never be required to install or update the agent manually.
- Build the CLI and its embedded agent with the same release version and
  build date.
- Local development builds may produce separate executables for development
  and testing.
- Public installation targets and package managers must install only the
  `gdt` executable containing the embedded agent.

Release archives may contain accompanying documentation,
license information, and other required distribution metadata.

### Build Process

The Makefile is the authoritative entry point for the build process.

For embedded builds, build the server agent before the management CLI.

Ensure that the CLI contains the intended server agent rather than
an outdated artifact from a previous build.

Do not introduce alternative build pipelines that bypass the
established embedding mechanism.

Preserve the established target platforms and architecture requirements.

Do not commit generated binaries unless explicitly required
by the established build process.

Prefer reproducible and deterministic builds.

Build and test operations should be executable without installing
binaries or modifying the host system.

## Deployment

Deployment operations must be idempotent.

Repeated deployment with unchanged configuration should not produce
unnecessary changes.

Deployment commands must reconcile the desired configuration
with the actual state of the target system.

Prefer:

- checking the current state before modifying it
- updating files only when their content changes
- using existing deployment helpers
- using existing service restart mechanisms
- deterministic configuration generation

Avoid:

- unnecessary service restarts
- unnecessary file modifications
- destructive operations
- duplicated deployment logic
- application-specific solutions for problems already solved elsewhere

Preserve the existing deployment order and dependencies.

Never assume that a deployment is running on a newly installed system.

Existing installations and persistent application data must be respected.

An application deployment must be a complete operation.

Do not require the administrator to execute individual internal
deployment stages manually.

Internal deployment stages may exist as implementation details.

Deployment operations must support safe repetition after
partial failures.

Determine the target server before performing remote operations.

Do not activate dependent services or public routes before
their prerequisites have been satisfied.

Preserve existing persistent data and working configurations
when deployment operations fail.

Do not report successful deployment before the required
deployment operations have completed successfully.

Services intended to run continuously must be configured
to resume operation after server reboots.

Consider service lifecycle, startup ordering, dependencies,
and failure recovery when modifying deployment logic.

## Application Deployment

Maintain consistency between application deployments.

When implementing or modifying an application deployment, inspect
comparable existing implementations first.

This particularly applies to:

- Nextcloud
- ownCloud
- Seafile
- WordPress

Reuse established conventions for:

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

Do not force uniformity at the expense of correctness or simplicity.

Distinguish between:

- initial installation
- deployment of an existing installation
- configuration changes
- application upgrades
- recovery after partial failure

Do not repeat initial installation procedures against an
already initialized application.

Application accounts, passwords, groups, and permissions belong to the
application instance. Nextcloud resource commands edit the desired entries
in the organization configuration. Deployment adds missing resources through
Nextcloud’s native interfaces and preserves existing accounts, settings, and
permissions. A deployment may bootstrap the initial administrator and must
preserve subsequent account changes.

Preserve existing application data, credentials, and identifiers.

Do not silently perform destructive migrations or unsupported upgrades.

Use native application management mechanisms where available.

## Docker

Use Docker Compose for containerized applications.

Use the established shared Docker Compose deployment mechanisms.

Follow existing project conventions for:

- Compose project names
- service names
- container names
- networks
- subnets
- published ports
- persistent storage
- restart policies
- environment variables
- health checks
- image pull policies

Applications behind the reverse proxy should not expose unnecessary
public ports.

Use meaningful health checks where supported.

Container startup alone does not establish application readiness.

Verify application-specific readiness before exposing an application
through the reverse proxy.

Preserve the established image pull policy.

Do not implicitly upgrade container images during ordinary
configuration deployments.

Do not change container image versions without a specific reason.

Do not use floating image tags unless explicitly approved.

Preserve existing persistent volumes and bind mounts.

Do not remove persistent application data as a side effect of
container recreation.

Do not replace native host services with containers, or containerized
applications with native services, without explicit approval.

## Reverse Proxy and Service Activation

Use the established shared reverse proxy configuration mechanisms.

Do not introduce application-specific reverse proxy activation
mechanisms when a shared mechanism already exists.

Validate generated configuration before activating it.

Preserve atomic configuration replacement and established
serialization mechanisms.

Avoid unnecessary reverse proxy reloads.

Preserve existing working routes when a new configuration
cannot be activated successfully.

Do not expose applications before their required readiness
conditions have been satisfied.

Do not activate services that depend on certificates before
the required certificates and private keys are available
and have been validated.

Preserve the established mechanisms for retrying failed
configuration and service activation operations.

## Configuration and Templates

Prefer deterministic, readable configuration files.

Follow existing Go template conventions.

Keep templates consistent with the corresponding Go structures.

Do not introduce unnecessary template logic.

Prefer preparing complex values in Go rather than implementing complex
logic inside templates.

Preserve existing configuration semantics unless a change is explicitly
requested.

Use configuration options supported by the actual deployed software version.

Do not assume that configuration syntax is identical across major versions.

Validate generated configuration using the native validation
mechanisms of the affected software whenever practical.

Do not introduce undocumented configuration options based
on assumptions about third-party software.

## Security

Security is an essential part of infrastructure management.

Prefer:

- least privilege
- secure defaults
- restricted filesystem permissions
- explicit network exposure
- existing authentication mechanisms
- established certificate management

Never:

- hardcode passwords or credentials
- expose secrets in logs or generated output
- weaken authentication for convenience
- disable TLS verification as a workaround
- disable SSH host key verification as a workaround
- introduce unnecessary public network exposure

Do not modify security-related configuration without understanding
the consequences.

Preserve existing security boundaries.

Preserve established SSH host verification and mutual TLS mechanisms.

Do not silently accept unknown or changed server identities.

Do not introduce alternative credential storage or authentication
mechanisms without explicit approval.

Keep sensitive information confined to the smallest necessary scope.

Do not include secrets in command-line arguments when a suitable
secure alternative is available.

Security checks must not be bypassed merely to make a deployment
or test succeed.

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

Keep organization-specific configuration outside the
public source repository.

Preserve license notices and third-party attribution.

Inspect generated files and build artifacts for unintended
disclosure of sensitive information.

Do not publish releases or modify external distribution
repositories without explicit approval.

## Development Workflow

Before making changes:

1. Inspect the current working tree.
2. Inspect the relevant source code.
3. Understand the existing implementation.
4. Identify affected packages, callers, and templates.
5. Identify behavioral contracts and architectural invariants.
6. Reuse existing functionality wherever possible.
7. Explain significant architectural changes and obtain approval.

When making changes:

- keep the scope limited to the requested task
- prefer minimal, coherent changes
- preserve existing functionality
- avoid unrelated formatting changes
- avoid unrelated refactoring
- update affected callers and templates where necessary
- preserve existing tests and behavioral contracts

After making changes:

- format modified Go files using `gofmt`
- maintain imports using the established project tooling
- run the appropriate build targets
- run `go vet` where appropriate
- run relevant tests using `go test`
- run broader regression tests where practical
- review the resulting Git diff
- report remaining errors, warnings, and limitations

Use the established project build and verification mechanisms.

Inspect build targets before executing them.

Only execute tests that are safe for the development environment.

Do not claim that a build or test has succeeded unless it has actually
been executed successfully.

Do not expand the scope of a requested change merely because
additional improvements are possible.

Report unrelated findings separately.

## Regression Prevention and Verification

Preserving existing behavior is a primary development objective.

Before modifying existing functionality, identify the behavioral
contracts and invariants that must remain valid.

Prefer tests that verify observable behavior over tests that
depend on implementation details.

When fixing a defect, add a regression test whenever practical.

Do not remove, weaken, or rewrite existing tests merely to make
a changed implementation pass.

Investigate failing tests before modifying their expectations.

Changes to existing behavioral contracts require explicit approval.

Consider affected:

- callers
- command-line behavior
- deployment paths
- configuration formats
- persistent data
- service lifecycles
- security boundaries
- failure recovery

Test failure paths and repeated execution where relevant.

Deployment tests should cover partial failures and recovery
where practical.

Verify the actual build and distribution mechanism when changes
affect embedded artifacts or executable components.

A successful compilation does not establish functional correctness.

Passing tests do not establish production readiness.

Test coverage is a useful indicator but is not a substitute
for meaningful behavioral verification.

Do not introduce tests solely to increase coverage metrics.

Do not modify production systems merely to obtain additional
verification.

Distinguish clearly between:

- verified behavior
- behavior inferred from source code
- behavior that has not been verified

Report the actual scope of verification and any remaining risks.

## Continuation of Existing Work

The project author and AI assistants share the same development
working tree.

The project author may hand over partially completed implementations
at any stage of development.

Before continuing existing work:

- inspect the current working tree
- inspect staged and unstaged Git changes
- identify the author's intended implementation pattern
- distinguish completed work from incomplete work
- preserve all existing changes
- identify suitable reference implementations

Continue the existing implementation rather than restarting it.

Do not interpret incomplete implementations as architectural defects.

Do not revert, replace, or redesign the author's work without
explicit approval.

Do not assume that existing uncommitted changes belong to
the current AI assistant.

If the author's intention cannot be reliably derived from the
existing implementation, ask for clarification.

The project author may resume manual development at any time.

## Git

The Git repository is the authoritative source of recorded
project history.

Use Git history when investigating:

- previous implementations
- removed functionality
- architectural decisions
- regressions
- historical naming conventions

Git history may be incomplete with respect to the historical
development of the project.

Do not interpret the absence of historical commits as evidence
that an architectural decision was accidental or unnecessary.

The current implementation and documented architectural
principles are authoritative for ongoing development.

Preserve existing uncommitted changes.

Never revert or overwrite changes made by the project author.

Never execute destructive Git commands without explicit approval.

Do not commit, push, merge, rebase, create branches, or create tags
without explicit approval.

Do not modify Git history or remote repository configuration
without explicit approval.

Do not publish releases without explicit approval.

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

Do not execute build targets that install executables, modify
the host system, or require elevated privileges without
explicit approval.

Prefer non-installing build and test targets for automated
verification.

Do not execute deployment commands merely to verify generated code.

Do not execute commands whose operational consequences are unclear.

Do not interpret permission to modify deployment code as
permission to execute a deployment.

Approval for one operational action does not imply approval
for subsequent operational actions.

Ask for approval before performing potentially destructive operations.

## Working with the Project Author

When asked to analyze code:

- analyze first
- explain findings in German
- do not modify files unless requested

When asked to implement a change:

- follow existing conventions
- keep changes focused
- explain important decisions
- identify potential side effects
- report what has been changed
- report what has been tested
- report what has not been tested

Distinguish observations from assumptions.

Do not present assumptions as established facts.

If the requested change conflicts with an architectural rule,
explain the conflict before implementing the change.

If existing rules conflict with each other, ask the project
author for clarification.

Do not silently resolve architectural ambiguities by introducing
new mechanisms.

Do not conceal errors, failed tests, incomplete implementations,
or unresolved risks.

Prefer concise, technically precise communication.

The project author retains responsibility for architectural
decisions, production operations, and public releases.
