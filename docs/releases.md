# Build and release

## Release client and embedded agent

Each release client contains the same statically linked Linux/amd64
`gd-tools` agent for Ubuntu servers. Only the native `gdt` binary is
needed on the administrator's workstation. The existing SSH bootstrap
uploads the embedded agent when the server needs that release.

Run `make embedded-gdt` for a local deployable client at
`dist/local/gdt`. This builds the agent first and gives both binaries
the same version and build date. GoReleaser uses the Git release tag
or its snapshot version for both builds. To check the release configuration
without publishing, run `goreleaser check` and `goreleaser release --snapshot`
in a checkout with an empty release output directory.

Regular Go builds and tests require no generated agent. A `gdt` built
without the `embedagent` build tag uses the `gd-tools` file next to it.

## Continuous integration

CI runs on branch pushes and pull requests on a GitHub-hosted Ubuntu runner.
New runs cancel older runs for the same branch or pull request. CI uses
read-only repository permissions and runs the snapshot without publishing.

The workflow pins Go 1.27.4, goimports v0.53.0, go-licenses v2.0.1 and
GoReleaser v2.20.4. To reproduce the checks locally on Linux/amd64, install
the same tool versions and use a checkout with the full Git history, tags,
and an empty `dist/` directory. Put the installed tools on your `PATH`.
The race detector also needs a C compiler.

```sh
go install golang.org/x/tools/cmd/goimports@v0.53.0
go install github.com/google/go-licenses/v2@v2.0.1
make format-check
make check
make test-race
goreleaser check
goreleaser release --snapshot
make check-snapshot
```

`make format-check` reports files that need goimports formatting. Use
`make format` to apply formatting and update module metadata.
`make check-snapshot` verifies the checksums of the four client archives
and the source archive. It also checks the static Linux/amd64 agent
using the existing embedding test and the snapshot's build metadata.

A future release workflow must run its own quality checks before publishing.
Once publication starts, it must be allowed to finish when newer work arrives.

## Publish the Homebrew formula

After pushing the release commit and its stable tag, run
`make release VERSION=vX.Y.Z`. This runs GoReleaser and, after it succeeds,
invokes `make homebrew-tap VERSION=vX.Y.Z`. The tap target
reads the public GitHub release, downloads `checksums.txt` and all five
archives, and checks their SHA-256 digests against the manifest and GitHub
metadata before updating `Formula/gdt.rb` in the tap's default branch.
The formula installs the archive's `gdt` and generates Bash, Zsh, and Fish
completions at install time.

Set `GITHUB_TOKEN` with repository **Contents: Read and write** on
`gd-tools/gd-tools` for GoReleaser. For the tap step, set
`HOMEBREW_TAP_TOKEN` with **Contents: Read and write** on
`gd-tools/homebrew-gdt`. A fine-grained PAT or a GitHub App installation
token can be used for the tap. The token must be allowed to write to the
tap's default branch under its repository rules.

Retry a failed tap update with the same Make target and version. If the
formula already matches, the target leaves it in place. An older release
cannot replace a newer generated formula. To generate or
review the formula locally, run `go run ./scripts/homebrew vX.Y.Z`.
This prints the formula to standard output and requires no token. The
initial tap formula uses the published v1.0.2 archives.

## Release licenses and corresponding source

gd-tools is distributed under GPL-3.0. The release hook uses
`go-licenses` v2.0.1. Install that build tool with
`go install github.com/google/go-licenses/v2@v2.0.1` if needed.
The release configuration is verified with GoReleaser v2.20.4.

Each binary archive contains the same `licenses/` directory, with Go
toolchain notices, dependency notices and the module versions for each
target. The build rejects missing or unapproved dependency licenses.
The root `LICENSE*` files cover gd-tools and the bundled Diceware and
Pico CSS assets.

The additional notices cover independently licensed code carried by the
Go toolchain and by dependencies, including the musl and SQLite sources
and the glibc and GCC header translations carried by modernc. See
`licenses/go/NOTICE` and `licenses/dependencies/` in the archive.

Download `gd-tools_<version>_source.tar.gz` from the same
[GitHub release](https://github.com/gd-tools/gd-tools/releases) as
the binaries at no additional charge. Keep this archive available
alongside the binaries. It contains the project source, embedded
templates, build scripts and vendored Go dependencies. Its checksum
is included in `checksums.txt`. A local snapshot places the companion
archive alongside the binary archives in `dist/`. Verify all five archives
with `(cd dist && sha256sum -c checksums.txt)`.

To rebuild locally from the unpacked source, use the Go version, release
version and build date recorded in `licenses/BUILD-INFO`. Run
`make embedded-gdt GOFLAGS=-mod=vendor VERSION=<version> DATE=<date>`
with the recorded values to build the workstation's `gdt` and its embedded
Linux/amd64 agent. The Go toolchain is available from
[go.dev/dl](https://go.dev/dl/), and its source is published at
[go.googlesource.com/go](https://go.googlesource.com/go/).
