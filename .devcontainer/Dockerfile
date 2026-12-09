# Development container for gradus.
# Exact versions only: the base image is pinned by digest, every tool below by an ARG default.
# Anything a builder understands: no heredocs, no RUN --mount, no TARGETARCH — architecture is
# detected at RUN time via dpkg instead, so any host that has Docker can build this.
#
# `toolchain` holds Go, just, golangci-lint, Node and the browser the screens are tested in: what
# the checks of the justfile run with. CI builds this stage alone and runs the checks inside it, so
# they run with the same tools there and here.
# `devcontainer` adds what a person works with, and devcontainer.json names it as its target.
# `playwright` is only where the browser is taken from.

# -- playwright: where the browser comes from ---------------------------------

# Microsoft's Playwright image, by tag and digest, for Chrome Headless Shell, the browser Vitest
# tests the screens in (DECISIONS.md, entry 24): the browser is copied from it, not downloaded by a
# package. The tag is the version of the npm package playwright in package-lock.json, which
# ci-web-lint holds, and the two are raised by hand together: Dependabot ignores both. The browser's
# folder is named by its revision, HEADLESS_SHELL_REVISION, the one playwright-core's browsers.json
# gives for chromium-headless-shell at that version, which ci-web-lint holds too.
ARG HEADLESS_SHELL_REVISION=1255

FROM mcr.microsoft.com/playwright:v1.65.2-noble@sha256:d25b33f3d4d72b7cdc149823ebe8ced8df5d9cd2ceb543cfc92e1bfac071d2e5 AS playwright

ARG HEADLESS_SHELL_REVISION

# The image leaves the folder writable by anyone: here it is made the owner's alone, in this stage,
# so that the toolchain copies it once, as it is to stay.
RUN chmod -R go-w "/ms-playwright/chromium_headless_shell-${HEADLESS_SHELL_REVISION}"

# -- toolchain: what the checks run with --------------------------------------

FROM mcr.microsoft.com/devcontainers/base:3.0.14-noble@sha256:88171bb581e19bbb45db77a16a3a5475e2f9ddce025b044c2e5a69a6a1e24fa1 AS toolchain

SHELL ["/bin/bash", "-euo", "pipefail", "-c"]

# Go builds the core, and is the toolchain of the first subject too: the teacher runs
# `go test -race` and `go vet` on the learner's solutions. The race detector needs cgo, and the
# base image already has gcc. The job "Sandbox on macOS" of ci.yml installs the same version: raised
# there with its sum too.
ARG GO_VERSION=1.27.4
# just runs the checks: the recipes of the justfile are what CI calls.
ARG JUST_VERSION=1.58.0
# golangci-lint runs the linters and formatters of .golangci.yml. It is under GPL-3.0, which is
# fine for a tool that never ships.
ARG GOLANGCI_LINT_VERSION=2.15.0
# Node.js LTS builds the interface and runs its checks (DECISIONS.md, entry 24), the tests of the
# mockup's runtime, and Claude Code, which the devcontainer stage installs from the npm registry.
# Node is needed to build and check gradus, not to run it.
ARG NODE_VERSION=24.21.0
# Each archive's sha256 per architecture, as its publisher lists it: go.dev/dl for Go, SHA256SUMS
# of just's release, the checksums.txt of golangci-lint's, SHASUMS256.txt of the Node release. A
# sum written here keeps a download from being swapped, and is raised with its version.
ARG GO_SHA256_AMD64=7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840
ARG GO_SHA256_ARM64=3392582988a273a87ab5043ee1b2c9c17a2c3c00580bf9326c47a2e0aaaeac92
ARG JUST_SHA256_AMD64=4a5cc2f53e6f0f8c59092a6cc38291eb729d46a7dd95d3ae582008881b84931d
ARG JUST_SHA256_ARM64=748237128c4c40cbdabc65e841d05ceba13cc23a91eaba395495894c1d9764df
ARG GOLANGCI_LINT_SHA256_AMD64=9b7fe6a6bf6334b98decf8d86b11415ea7889afdabdd1959fdce23af2a9ebcea
ARG GOLANGCI_LINT_SHA256_ARM64=b4d8f17068b35ee6060cc2f69a16fb48740d706fbba81661c318649c114a6998
ARG NODE_SHA256_AMD64=6e1db87ef58b8819e5d5402eff1536491b18edd8eb7bee5ef7897876e88dc5ff
ARG NODE_SHA256_ARM64=724282c3b43aec998aa9527380465b45d229e021b58035f5f4f63095eabfe5d5

# One helper fetches every archive, so each is retried the same way and checked against its sum
# before anything unpacks it. --retry-all-errors is the point: a plain --retry does not repeat a
# transfer that dies partway, the failure a small tunnel MTU produces. An archive still short fails
# its sum.
RUN arch="$(dpkg --print-architecture)"; \
    case "$arch" in \
        amd64) gnu_arch=x86_64; node_arch=x64; \
            go_sha256="$GO_SHA256_AMD64"; just_sha256="$JUST_SHA256_AMD64"; \
            golangci_lint_sha256="$GOLANGCI_LINT_SHA256_AMD64"; node_sha256="$NODE_SHA256_AMD64" ;; \
        arm64) gnu_arch=aarch64; node_arch=arm64; \
            go_sha256="$GO_SHA256_ARM64"; just_sha256="$JUST_SHA256_ARM64"; \
            golangci_lint_sha256="$GOLANGCI_LINT_SHA256_ARM64"; node_sha256="$NODE_SHA256_ARM64" ;; \
        *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac; \
    workdir="$(mktemp -d)"; \
    fetch() { \
        local url="$1" out="$2" sha256="$3"; \
        curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 --retry-all-errors \
            -o "$out" "$url"; \
        echo "${sha256}  ${out}" | sha256sum --check --strict -; \
    }; \
    \
    echo "go ${GO_VERSION}"; \
    fetch "https://go.dev/dl/go${GO_VERSION}.linux-${arch}.tar.gz" \
        "$workdir/go-${GO_VERSION}-${arch}.tar.gz" "$go_sha256"; \
    tar -C /usr/local -xzf "$workdir/go-${GO_VERSION}-${arch}.tar.gz"; \
    /usr/local/go/bin/go version; \
    \
    echo "just ${JUST_VERSION}"; \
    fetch "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-${gnu_arch}-unknown-linux-musl.tar.gz" \
        "$workdir/just-${JUST_VERSION}-${gnu_arch}.tar.gz" "$just_sha256"; \
    tar -C "$workdir" -xzf "$workdir/just-${JUST_VERSION}-${gnu_arch}.tar.gz" just; \
    install -m 0755 "$workdir/just" /usr/local/bin/just; \
    \
    echo "golangci-lint ${GOLANGCI_LINT_VERSION}"; \
    fetch "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_LINT_VERSION}/golangci-lint-${GOLANGCI_LINT_VERSION}-linux-${arch}.tar.gz" \
        "$workdir/golangci-lint-${GOLANGCI_LINT_VERSION}-${arch}.tar.gz" "$golangci_lint_sha256"; \
    tar -C "$workdir" --strip-components=1 \
        -xzf "$workdir/golangci-lint-${GOLANGCI_LINT_VERSION}-${arch}.tar.gz" \
        "golangci-lint-${GOLANGCI_LINT_VERSION}-linux-${arch}/golangci-lint"; \
    install -m 0755 "$workdir/golangci-lint" /usr/local/bin/golangci-lint; \
    \
    echo "node ${NODE_VERSION}"; \
    mkdir -p /usr/local/node; \
    fetch "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-${node_arch}.tar.gz" \
        "$workdir/node-${NODE_VERSION}-${node_arch}.tar.gz" "$node_sha256"; \
    tar -C /usr/local/node --strip-components=1 -xzf "$workdir/node-${NODE_VERSION}-${node_arch}.tar.gz"; \
    \
    rm -rf "$workdir"

# GOTOOLCHAIN=local: the Go above runs every go command, and none downloads another Go because a
# go.mod asks for a newer one: a go.mod that does fails, which is the signal to raise GO_VERSION.
ENV PATH="/usr/local/go/bin:/usr/local/node/bin:${PATH}" \
    GOTOOLCHAIN=local

RUN golangci-lint version && node --version | grep -xF "v${NODE_VERSION}"

# The libraries Chrome Headless Shell links against, which the base image lacks: the list
# playwright-core 1.65.2 gives for chromium on ubuntu24.04, its nativeDeps, with libwayland-client0,
# which its list for arm64 adds and which costs amd64 one small package. They come from the
# Ubuntu archive as it stood at UBUNTU_SNAPSHOT, snapshot.ubuntu.com, for amd64 and arm64 alike, so
# the same Dockerfile installs the same versions until the date is raised by hand; apt checks the
# archive's indexes against Ubuntu's key, as it does without a snapshot. The date is after the base
# image was built, so that no package of it is taken back: apt does not take one back, and a library
# whose sibling the base image holds at a newer version fails the install. A raised base image may
# so need a later date, and its build says so. fonts-dejavu-core is the font the browser has, Latin
# and Cyrillic; the libraries would bring it anyway, through fontconfig, which names it first.
ARG UBUNTU_SNAPSHOT=20261201T000000Z

RUN apt-get update --snapshot "$UBUNTU_SNAPSHOT"; \
    DEBIAN_FRONTEND=noninteractive apt-get install --snapshot "$UBUNTU_SNAPSHOT" -y \
        --no-install-recommends \
        libasound2t64 libatk-bridge2.0-0t64 libatk1.0-0t64 libatspi2.0-0t64 libcairo2 \
        libcups2t64 libdbus-1-3 libdrm2 libgbm1 libglib2.0-0t64 libnspr4 libnss3 \
        libpango-1.0-0 libwayland-client0 libx11-6 libxcb1 libxcomposite1 libxdamage1 \
        libxext6 libxfixes3 libxkbcommon0 libxrandr2 \
        fonts-dejavu-core; \
    rm -rf /var/lib/apt/lists/*

# The browser, from the stage above, where playwright looks for it. The checks launch it headless,
# and no package downloads one: .npmrc lets none run a script while it is installed.
ARG HEADLESS_SHELL_REVISION

COPY --from=playwright /ms-playwright/chromium_headless_shell-${HEADLESS_SHELL_REVISION} /ms-playwright/chromium_headless_shell-${HEADLESS_SHELL_REVISION}

ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright

# The browser starts: every library it needs is there.
RUN "$PLAYWRIGHT_BROWSERS_PATH/chromium_headless_shell-${HEADLESS_SHELL_REVISION}/"chrome-*/chrome-headless-shell --version

# -- devcontainer: the toolchain, plus what a person works with ---------------

FROM toolchain AS devcontainer

SHELL ["/bin/bash", "-euo", "pipefail", "-c"]

# The GitHub CLI: pull requests, the runs of the checks and their alerts live only on github.com
# and are invisible from inside a container otherwise.
ARG GH_VERSION=2.101.0
# The sum, as above: gh_<version>_checksums.txt of the gh release. The download below is the
# toolchain's fetch written out, rather than left in that image as a script: the checks run there,
# and nothing in them needs it.
ARG GH_SHA256_AMD64=9bca2d1c16825f109907a23307628a2f0698fbf99662b73a5cf0b020293072b8
ARG GH_SHA256_ARM64=b57e8063f18862647c9d22727c32e9da1b963f8bf9db648fe123a6975695640f

RUN arch="$(dpkg --print-architecture)"; \
    case "$arch" in \
        amd64) gh_sha256="$GH_SHA256_AMD64" ;; \
        arm64) gh_sha256="$GH_SHA256_ARM64" ;; \
        *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac; \
    workdir="$(mktemp -d)"; \
    echo "gh ${GH_VERSION}"; \
    curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 --retry-all-errors \
        -o "$workdir/gh-${GH_VERSION}-${arch}.tar.gz" \
        "https://github.com/cli/cli/releases/download/v${GH_VERSION}/gh_${GH_VERSION}_linux_${arch}.tar.gz"; \
    echo "${gh_sha256}  $workdir/gh-${GH_VERSION}-${arch}.tar.gz" | sha256sum --check --strict -; \
    tar -C "$workdir" --strip-components=2 \
        -xzf "$workdir/gh-${GH_VERSION}-${arch}.tar.gz" \
        "gh_${GH_VERSION}_linux_${arch}/bin/gh"; \
    install -m 0755 "$workdir/gh" /usr/local/bin/gh; \
    \
    rm -rf "$workdir"

ENV PATH="/home/vscode/.local/bin:${PATH}"

# gopls is the language server that the Go extension in devcontainer.json starts. It is built
# with the Go of the toolchain, and only here: the checks do not need it. `go install` at
# an exact version takes the dependencies that version's own go.mod names and checks every module
# against the Go checksum database. The built gopls must name GOPLS_VERSION exactly. Everything
# the step writes stays in one folder the same layer removes: go clean takes the module cache,
# whose files the go command makes read-only, and the build cache, and XDG_CONFIG_HOME keeps the
# telemetry counters of go and gopls there too.
ARG GOPLS_VERSION=0.24.0

RUN echo "gopls ${GOPLS_VERSION}"; \
    build="$(mktemp -d)"; \
    export GOPATH="$build" GOCACHE="$build/cache" XDG_CONFIG_HOME="$build/config"; \
    GOBIN=/usr/local/bin go install "golang.org/x/tools/gopls@v${GOPLS_VERSION}"; \
    gopls version | grep -xF "golang.org/x/tools/gopls v${GOPLS_VERSION}"; \
    go clean -cache -modcache; \
    rm -rf "$build"

# Claude Code CLI. The VS Code extension in devcontainer.json must have the same version.
ARG CLAUDE_CODE_VERSION=2.1.331

# Claude Code comes from the registry at an exact version, not from an installer script off the
# network: npm checks the archive against the hash the registry publishes, and no install script
# runs. The one step the package needs, install.cjs, which puts the native binary of its platform
# package in place of the stub it ships, runs by name afterwards; without it `claude` is a stub
# that says the binary is not installed and exits 1. install.cjs exits 0 even when the binary is
# missing, so claude --version stops the build on the stub. npm's cache under root's home goes in
# the same layer: the container runs as vscode.
RUN echo "claude code ${CLAUDE_CODE_VERSION}" \
    && npm install -g --ignore-scripts "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
    && node "$(npm root -g)/@anthropic-ai/claude-code/install.cjs" \
    && claude --version \
    && npm cache clean --force

# Docker in Docker (DECISIONS.md, entry 35): the IDE of a lesson and the model's
# commands are to run in a container of the course, built and started through the learner's
# Docker, and that container is the product's boundary, so it is tested where it is developed. The
# container runs a daemon of its own, which .devcontainer/dockerd.sh starts each time the container
# starts, privileged by devcontainer.json; not the host's socket, so that its images, containers and
# paths stay its own. Privileged, it is root on the host all the same (entry 35).
# Only here: nothing the toolchain stage runs needs Docker. Docker's static release,
# docker-<version>.tgz — dockerd, containerd, runc and the CLI —, and the buildx plugin, which
# `docker build` builds with. The sums are the .sha256 Docker publishes beside each archive and the
# checksums.txt of buildx's release. iptables, which dockerd needs, is in the base image already.
# The group docker owns the daemon's socket, and vscode is in it.
ARG DOCKER_VERSION=29.10.1
ARG BUILDX_VERSION=0.39.1
ARG DOCKER_SHA256_AMD64=061642059fa7f2ed9b2f04a327a951cff4249585cf04b2661c2a6539197c9962
ARG DOCKER_SHA256_ARM64=a38c8a9ef6d17bce07499bfd3a3688542274769dc3b4f75c06ea2705fe65053e
ARG BUILDX_SHA256_AMD64=903090816da68f8bc1a2ff5346dd163a5adacfce4548d003c75df42cd47a9bf4
ARG BUILDX_SHA256_ARM64=05c88e0f9152825e609a1cdb391faf14d5f94d23d071eaecb87bae69d98da8b8

RUN arch="$(dpkg --print-architecture)"; \
    case "$arch" in \
        amd64) docker_arch=x86_64; \
            docker_sha256="$DOCKER_SHA256_AMD64"; buildx_sha256="$BUILDX_SHA256_AMD64" ;; \
        arm64) docker_arch=aarch64; \
            docker_sha256="$DOCKER_SHA256_ARM64"; buildx_sha256="$BUILDX_SHA256_ARM64" ;; \
        *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac; \
    workdir="$(mktemp -d)"; \
    fetch() { \
        local url="$1" out="$2" sha256="$3"; \
        curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 --retry-all-errors \
            -o "$out" "$url"; \
        echo "${sha256}  ${out}" | sha256sum --check --strict -; \
    }; \
    \
    echo "docker ${DOCKER_VERSION}"; \
    fetch "https://download.docker.com/linux/static/stable/${docker_arch}/docker-${DOCKER_VERSION}.tgz" \
        "$workdir/docker-${DOCKER_VERSION}-${arch}.tgz" "$docker_sha256"; \
    tar -C "$workdir" -xzf "$workdir/docker-${DOCKER_VERSION}-${arch}.tgz"; \
    install -m 0755 "$workdir"/docker/* /usr/local/bin/; \
    \
    echo "buildx ${BUILDX_VERSION}"; \
    fetch "https://github.com/docker/buildx/releases/download/v${BUILDX_VERSION}/buildx-v${BUILDX_VERSION}.linux-${arch}" \
        "$workdir/docker-buildx" "$buildx_sha256"; \
    install -D -m 0755 "$workdir/docker-buildx" /usr/local/lib/docker/cli-plugins/docker-buildx; \
    \
    rm -rf "$workdir"; \
    groupadd --system docker; \
    usermod -aG docker vscode; \
    docker --version | grep -F "Docker version ${DOCKER_VERSION},"; \
    dockerd --version | grep -F "Docker version ${DOCKER_VERSION},"; \
    docker buildx version | grep -F "v${BUILDX_VERSION} "

# The dirs the named volumes are mounted over are created here so the volumes inherit vscode
# ownership — a dir Docker makes for a mount belongs to root, and VS Code Server could not write
# to its own home — and the image is left as that user: nothing in it needs root once it is built.
USER vscode
RUN mkdir -p /home/vscode/.claude /home/vscode/.config/gh /home/vscode/.vscode-server/extensions
