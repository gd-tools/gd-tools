#!/usr/bin/env bash
# Collect notices for the release builds and package their corresponding source.
set -euo pipefail

output=$1
version=$2
date=$3
go_command=${GO:-go}
go_licenses=${GO_LICENSES:-go-licenses}
go_licenses_version=$4

fail() {
    printf 'Release materials: %s\n' "$*" >&2
    exit 1
}

command -v "$go_licenses" >/dev/null ||
    fail "go-licenses $go_licenses_version is required (see README.md)"
tool_info=$("$go_command" version -m "$(command -v "$go_licenses")")
if ! awk -v version="$go_licenses_version" '
    $1 == "mod" && $2 == "github.com/google/go-licenses/v2" && $3 == version { found = 1 }
    END { exit !found }
' <<< "$tool_info"; then
    fail "expected google/go-licenses $go_licenses_version (see README.md)"
fi

mkdir -p "$output"
output=$(cd "$output" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
licenses="$work/licenses"
mkdir -p "$licenses/dependencies" "$licenses/go"

project=$("$go_command" list -m -f '{{.Path}}')
goroot=$("$go_command" env GOROOT)
"$go_command" mod verify || fail "Go module sources and notices failed checksum verification"
original_goflags=${GOFLAGS:-}
export CGO_ENABLED=0 GOAMD64=v1 GOARM64=v8.0
allowed=MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0

copy_notice() {
    local source=$1 destination=$2
    [[ -s "$source" ]] || fail "missing or empty license material: $source"
    if [[ -e "$destination" ]]; then
        cmp -s "$source" "$destination" || fail "conflicting notices for ${destination#"$licenses/"}"
    else
        mkdir -p "$(dirname "$destination")"
        cp "$source" "$destination"
    fi
}

collect() {
    local target=$1 platform=$2 tags=$3 package=$4
    local name="$target-${platform/\//-}"
    local saved="$work/$name"
    local package_format
    package_format='{{if .Standard}}std|{{.Dir}}{{else}}{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}|{{end}}{{end}}{{if .Module}}{{if not .Module.Main}}{{.Dir}}{{end}}{{end}}{{end}}'
    export GOOS=${platform%/*} GOARCH=${platform#*/}
    export GOFLAGS="$original_goflags -mod=readonly -tags=$tags"

    printf 'Checking release licenses for %s (%s)\n' "$target" "$platform"
    "$go_licenses" check --ignore="$project" --allowed_licenses="$allowed" "$package" ||
        fail "missing or unapproved dependency license for $target ($platform)"
    "$go_licenses" save --ignore="$project" --save_path="$saved" "$package" ||
        fail "could not collect dependency notices for $target ($platform)"
    find "$saved" -type f -print > "$work/saved-files"
    while IFS= read -r notice; do
        copy_notice "$notice" "$licenses/dependencies/${notice#"$saved/"}"
    done < "$work/saved-files"
    "$go_command" list -deps -f "$package_format" "$package" > "$work/$name.packages"
}

# Match the gdt matrix in .goreleaser.yaml and the agent target in Makefile.
for platform in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
    collect gdt "$platform" embedagent ./gdt
done
collect gd-tools linux/amd64 '' ./gd-tools
unset GOOS GOARCH
export GOFLAGS="$original_goflags"

# go-licenses omits the standard library and only saves its chosen license and
# matching notices. Look for supplementary notices in the selected packages
# and their ancestors up to the module root, including Go's vendored packages.
sort -u "$work/"*.packages | sed '/^$/d' > "$work/packages"
while IFS='|' read -r module version_or_dir module_dir package_dir; do
    if [[ "$module" == std ]]; then
        package_dir=$version_or_dir
        [[ "$package_dir" == "$goroot/src/vendor/"* ]] || continue
        base="$goroot/src/vendor"
        destination="$licenses/go/vendor"
    else
        base=$module_dir
        destination="$licenses/dependencies/$module"
        [[ -d "$destination" ]] || fail "go-licenses did not save material for $module"
    fi
    [[ "$package_dir/" == "$base/"* ]] || fail "package directory is outside $base: $package_dir"
    while [[ "$package_dir" != "$base" || "$module" != std ]]; do
        for notice in "$package_dir"/*; do
            [[ -f "$notice" ]] || continue
            case ${notice##*/} in
                LICENSE*|LICENCE*|COPYING*|NOTICE*|COPYRIGHT*|PATENTS*|AUTHORS*|CONTRIBUTORS*|*-LICENSE)
                    relative=${notice#"$base/"}
                    # The collector can name a module-root license after its
                    # first imported package. Keep only one identical copy.
                    duplicate=false
                    if [[ "$module" != std ]]; then
                        while IFS= read -r existing; do
                            if cmp -s "$notice" "$existing"; then
                                duplicate=true
                                break
                            fi
                        done < <(find "$destination" -type f -name "${notice##*/}")
                    fi
                    if [[ "$duplicate" == false ]]; then
                        copy_notice "$notice" "$destination/$relative"
                    fi
                    ;;
            esac
        done
        [[ "$package_dir" != "$base" ]] || break
        package_dir=$(dirname "$package_dir")
    done
done < "$work/packages"

copy_notice "$goroot/LICENSE" "$licenses/go/LICENSE"
copy_notice "$goroot/PATENTS" "$licenses/go/PATENTS"

# Preserve separately licensed code notices that live in source headers.
append_notice() {
    local source=$1 start=$2 end=$3 destination=$4
    {
        printf '\nSource: %s\n\n' "${source##*/}"
        awk -v start="$start" -v end="$end" '
            $0 ~ start { copying = 1 }
            copying { print }
            copying && $0 ~ end { complete = 1; exit }
            END { exit !complete }
        ' "$source"
    } >> "$destination" || fail "could not extract required notice from $source"
}

go_notice="$licenses/go/NOTICE"
append_notice "$goroot/src/runtime/memmove_amd64.s" 'Derived from Inferno' 'THE SOFTWARE\.$' "$go_notice"
append_notice "$goroot/src/math/acosh.go" 'Copyright .*1993 by Sun' 'is preserved\.' "$go_notice"
append_notice "$goroot/src/math/exp.go" 'Copyright .*2004 by Sun' 'is preserved\.' "$go_notice"
append_notice "$goroot/src/math/atan.go" 'Cephes Math Library Release' 'guarantee\.$' "$go_notice"
append_notice "$goroot/src/math/exp_amd64.s" 'The original code and the constants' 'without any obligation\.' "$go_notice"
append_notice "$goroot/src/crypto/internal/fips140/edwards25519/scalar.go" 'Copyright .*fiat-crypto Authors' 'SOFTWARE, EVEN IF ADVISED' "$go_notice"
append_notice "$goroot/src/crypto/internal/fips140/nistec/p256_ordinv.go" 'Copyright .*fiat-crypto authors' 'SOFTWARE, EVEN IF ADVISED' "$go_notice"

# These notices cover separately sourced code in the current modernc modules.
# Check them explicitly because the primary module license does not cover it all.
for required in modernc.org/libc/LICENSE-3RD-PARTY.md \
    modernc.org/sqlite/SQLITE-LICENSE modernc.org/memory/LICENSE-GO \
    modernc.org/memory/LICENSE-MMAP-GO go.yaml.in/yaml/v2/LICENSE.libyaml; do
    [[ -s "$licenses/dependencies/$required" ]] || fail "missing required notice: $required"
done

libc=$(awk -F '|' '$1 == "modernc.org/libc" { print $3; exit }' "$work/packages")
libc_notice="$licenses/dependencies/modernc.org/libc/NOTICE-translated-code"
append_notice "$libc/ccgo_linux_amd64.go" 'Copyright .*2003 Poul-Henning Kamp' 'SUCH DAMAGE\.$' "$libc_notice"
append_notice "$libc/int128.go" 'The MIT License' 'THE SOFTWARE\.$' "$libc_notice"
append_notice "$libc/uuid/uuid/uuid_linux_amd64.go" 'Copyright .*Theodore Ts.o' '%End-Header%' "$libc_notice"
# modernc also ships declarations translated from glibc and GCC headers.
copy_notice scripts/licenses/LGPL-2.1.txt "$licenses/dependencies/modernc.org/libc/LGPL-2.1.txt"
copy_notice scripts/licenses/GCC-Runtime-Library-Exception-3.1.txt \
    "$licenses/dependencies/modernc.org/libc/GCC-Runtime-Library-Exception-3.1.txt"

prometheus=$(awk -F '|' '$1 == "github.com/prometheus/client_golang" { print $3; exit }' "$work/packages")
append_notice "$prometheus/prometheus/internal/almost_equal.go" 'Copyright .*Björn Rabenstein' 'SOFTWARE\.$' \
    "$licenses/dependencies/github.com/prometheus/client_golang/NOTICE-floats"

{
    printf 'Build	Module	Version\n'
    for list in "$work/"*.packages; do
        name=${list##*/}
        awk -F '|' -v target="${name%.packages}" 'NF == 4 { print target "\t" $1 "\t" $2 }' "$list"
    done | LC_ALL=C sort -u
} > "$licenses/modules.tsv"

printf 'Version: %s\nBuild date: %s\nGo toolchain: %s\ngo-licenses: %s\n' \
    "$version" "$date" "$("$go_command" env GOVERSION)" "$go_licenses_version" > "$licenses/BUILD-INFO"

# Package the project sources and the vendored Go sources together. Use the
# Git file list to exclude workspace data and generated executables.
"$go_command" mod vendor -o "$work/vendor" ||
    fail "could not vendor the corresponding Go source"
git ls-files -z > "$work/source-files"
# Include the release script and its license inputs in a pre-commit snapshot.
for input in scripts/release-materials.sh scripts/licenses/{LGPL-2.1,GCC-Runtime-Library-Exception-3.1}.txt; do
    if ! git ls-files --error-unmatch "$input" >/dev/null 2>&1; then
        printf '%s\0' "$input" >> "$work/source-files"
    fi
done

source_archive="$work/gd-tools_${version}_source.tar.gz"
tar -czf "$source_archive" --null -T "$work/source-files" -C "$work" vendor licenses ||
    fail "could not package the corresponding source"
# Replace only the generated collection, after all checks have passed.
rm -rf -- "$output/licenses"
mv "$licenses" "$output/licenses"
mv "$source_archive" "$output/"
