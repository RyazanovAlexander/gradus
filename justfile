# The checks of gradus. The ci- recipes are what CI runs, one step each, in the toolchain stage of
# .devcontainer/Dockerfile, which pins Go, just and golangci-lint; in the dev container they run
# with the same tools. docs/QUALITY.md says what each one is for.

# The tools only the checks need, at exact versions. Each is a Go program run straight from its
# module, so nothing is installed for it and go.mod gains no require: the Go module proxy serves
# that version, and the Go checksum database vouches for it and for every module it is built from,
# as a sha256 written here would. Dependabot does not see them, so they are raised by hand.
GOVULNCHECK := "golang.org/x/vuln/cmd/govulncheck@v1.9.0"
GO_LICENSES := "github.com/google/go-licenses/v2@v2.0.1"

# The licenses gradus may be built from: the ASF's Category A, as SPDX identifiers. gradus is
# Apache-2.0, and these are the ones that put no condition on it beyond their notice.
ALLOWED_LICENSES := "0BSD,Apache-2.0,BlueOak-1.0.0,BSD-2-Clause,BSD-3-Clause,CC0-1.0,ISC,MIT,MIT-0,Unlicense"

# Without a module a Go check has nothing to check. The checks run in the module at the root: Go
# code without a go.mod there — a module moved into a folder, a go.work, a go.mod lost in a merge —
# would be checked by none of them, so it fails every one.
no_module := '''
if [ ! -f go.mod ]; then
    if [ -n "$(find . -path ./.git -prune -o -type f \( -name "*.go" -o -name go.mod -o -name go.work \) -print -quit)" ]; then
        echo "Go code without a go.mod at the root: the checks run in the root's module and would check none of it." >&2
        exit 1
    fi
    echo "no Go code yet: nothing to check"
    exit 0
fi
'''

# List the recipes.
default:
    @just --list

# Run every check: the four CI runs and the tests of the mockup. A task ends with this green.
check: ci-lint ci-test ci-vuln ci-licenses mockup-test

# gradus as the working tree has it, built by `go run`: nothing is installed. It listens on
# 127.0.0.1 and not on the port of `just mockup`, so the two run side by side; the editor forwards
# the port to the browser on the host. Ctrl+C stops it.
# Run gradus on 127.0.0.1, port 8158 or -port N.
[positional-arguments]
run *args:
    go run ./cmd/gradus "$@"

# Format the Go code, by the formatters of .golangci.yml.
fmt:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    golangci-lint fmt ./...

# Fails on what the linters of .golangci.yml report and on code its formatters would rewrite, and
# on a go.mod whose modules Dependabot does not raise.
# Lint the Go code and check its formatting.
ci-lint:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    # Without its entry Dependabot raises none of the Go modules, and nothing else would notice.
    if ! grep -Eq '^[[:space:]]*-[[:space:]]*package-ecosystem:[[:space:]]*"?gomod"?[[:space:]]*$' .github/dependabot.yml; then
        echo "ci-lint: there is a go.mod, and .github/dependabot.yml has no package-ecosystem gomod: add it, for the directory /." >&2
        exit 1
    fi
    golangci-lint config verify
    golangci-lint run ./...

# The coverage goes into coverage/go.out, one Go profile, which CI sends to Codecov. Every test
# counts for every package of the module, -coverpkg=./...: a test that drives the loop through
# several packages covers their lines where they are, and a package no test runs is in the profile
# too, its statements at zero.
# Run the tests, with the race detector, and write their coverage.
ci-test:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    mkdir -p coverage
    go test -race -count=1 -covermode=atomic -coverpkg=./... -coverprofile=coverage/go.out ./...

# govulncheck reports a known vulnerability only where the code reaches the vulnerable symbol.
# Check the code and its dependencies, Go's standard library too, for known vulnerabilities.
ci-vuln:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    go run {{ GOVULNCHECK }} ./...

# Fails if a package the binary is built from carries a license outside ALLOWED_LICENSES.
# Check the licenses of what the binary is built from.
ci-licenses:
    #!/usr/bin/env bash
    set -euo pipefail
    {{ no_module }}
    go run {{ GO_LICENSES }} check ./... --allowed_licenses="{{ ALLOWED_LICENSES }}"

# The interface mockup of draft/mockup/ is drawn by gradus's own runtime, tools/mockup/, written
# for Node with no package. The dev container has Node; the toolchain stage of the image, which CI
# runs the ci- recipes in, has not. So `check`, which a task ends with in the dev container, runs
# the mockup's tests, and CI, which calls the ci- recipes one by one, does not.
# Serve the interface mockup to a browser on 127.0.0.1, port 8157 or --port N.
[positional-arguments]
mockup *args:
    node {{ quote(justfile_directory() / "tools/mockup/serve.mjs") }} "$@"

# Fails where there is no Node, rather than passing with the tests not run.
# Run the tests of the mockup's server and runtime.
mockup-test:
    #!/usr/bin/env bash
    set -euo pipefail
    if ! command -v node > /dev/null; then
        echo "mockup-test: there is no Node here: the tests of tools/mockup/ run in the dev container." >&2
        exit 1
    fi
    node --test 'tools/mockup/test/*.test.mjs'
