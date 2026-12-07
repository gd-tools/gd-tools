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

## Automated release

Push the release commit to `main`, then create and push a new stable
`vMAJOR.MINOR.PATCH` tag explicitly. Use an unused version. For example:

```sh
git tag -a vX.Y.Z -m "Release vX.Y.Z"
git push origin vX.Y.Z
```

The **Release** workflow validates the tag and checks that its commit is in
`origin/main`. Its **Publish** job runs formatting, vet, tests, the race
detector, and a verified GoReleaser snapshot before publishing. These checks
run independently of CI. A newer run does not cancel an active publication.
The workflow uses the tag as the release version.

### GitHub configuration and permissions

- Set the repository's default Actions permissions to read-only and
  require full commit SHAs for actions. Protect release tags from updates
  and deletion. Limit tag creation to maintainers authorized to release.
- The **Publish** job uses the run's short-lived `GITHUB_TOKEN` with
  `contents: write` on `gd-tools/gd-tools`. Its checkout does not persist
  Git credentials. Both jobs use GitHub-hosted runners and pinned actions.
- The **Homebrew** job has `contents: read` on `gd-tools/gd-tools`.
  Configure the `release` environment to allow only tags matching `v*`.
  Set the environment variable `HOMEBREW_APP_CLIENT_ID` and environment
  secret `HOMEBREW_APP_PRIVATE_KEY`.
- Install the private `gd-tools-homebrew-release` app only on
  `gd-tools/homebrew-gdt` with Contents read/write and Metadata read.
  The tap's branch rules must permit the App to update the default branch.
  The job creates a short-lived installation token scoped to that repository
  and passes it only to the generator as `HOMEBREW_TAP_TOKEN`. Rotate the
  stored App private key as part of normal credential maintenance.

### Homebrew update and retry

After publication the generator downloads the public release manifest and
all five archives. It checks their SHA-256 digests against the manifest and
GitHub metadata before updating `Formula/gdt.rb`. The formula installs
`gdt` and generates Bash, Zsh, and Fish completions.

If **Publish** succeeded and **Homebrew** failed, use **Re-run failed jobs**
in that workflow run. The Homebrew job creates a fresh token. An identical
formula is left in place, and the generator rejects replacing a newer
formula with an older one. If publication itself failed, check the GitHub
release and its assets before retrying Publish. A partially published
release may require operator intervention.

## Local release fallback

Choose one publisher for each tag. Pushing a new tag with the Release
workflow present starts Actions automatically. For an intentionally local
release, disable the automated Release workflow before pushing the tag.
If a run already started, let it finish and inspect the release before
deciding whether a local fallback is needed.

After pushing the release commit and its tag, set both local tokens and
run `make release VERSION=vX.Y.Z`. Use a `GITHUB_TOKEN` with Contents
read/write on `gd-tools/gd-tools` and a `HOMEBREW_TAP_TOKEN` with Contents
read/write on `gd-tools/homebrew-gdt`. Run the quality checks listed above
before using this fallback. The target checks both tokens before calling
`publish-release` and then updates the tap.

To retry only the tap locally, run `make homebrew-tap VERSION=vX.Y.Z`
with `HOMEBREW_TAP_TOKEN`. To inspect the generated formula without
writing to the tap, run `go run ./scripts/homebrew vX.Y.Z`.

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
