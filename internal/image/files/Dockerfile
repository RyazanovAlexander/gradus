# The image of a course's container (DECISIONS.md, entry 35): code-server, the IDE of a lesson, with
# the toolchain of the subject — Go, gopls, Delve, the Go extension, and gcc with libc6-dev for
# `go test -race` —, built by gradus on the learner's machine, for the learner's uid, from this file
# in the binary. Everything is pinned: the base by tag and digest, each download by its version and a
# sha256, Debian's packages by exact versions from a snapshot of the archive, checked by apt's
# signatures. A version is raised by hand, with its sums; Go and gopls are those of
# .devcontainer/Dockerfile, and `just ci-lint` fails where they differ; Delve is this file's alone.
# docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; package image reads them, and its test with Docker checks that they are BuildKit's steps.
# Right under each name, `# layer: <id>` — system, toolchain, tools or ide — puts the step on its
# layer of the diagram of the kit's page (DECISIONS.md, entry 36).
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the rest
# from BuildKit's cache. No `# syntax=` line: no frontend of BuildKit is pulled.

# step: code-server 4.149.1
# layer: ide
FROM codercom/code-server:4.149.1@sha256:1f1b0f56afa94fff5296af7e691b8590be72642c0723f9a9c4315c2906628baa

USER root

# The base's built-in Copilot, the extension Copilot Chat and the native runtime of its SDK, goes;
# the SDK's JavaScript, @microsoft/copilot-sdk, stays, since code-server does not start without it.
# So do the base's ways to root: the file of sudo without a password for coder and fixuid, which is
# set-uid root; the set-uid bits of the rest go in the last step. The base's entrypoint.sh, which runs
# both, is not used.
# step: Без Copilot, sudo и fixuid
# layer: system
RUN set -eu; \
    rm -rf /usr/lib/code-server/lib/vscode/extensions/copilot \
        /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk-linux-*; \
    test -d /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk; \
    rm -f /etc/sudoers.d/nopasswd /usr/local/bin/fixuid; \
    rm -rf /etc/fixuid

# gcc and libc6-dev, which `go test -race` needs — cgo and a C compiler —, by exact versions from
# Debian's archive and its security updates as they stood at DEBIAN_SNAPSHOT, snapshot.debian.org,
# over HTTPS by the base's ca-certificates and checked by apt against Debian's keyring of the
# base. The snapshot is the first that holds the base's libc6, and libc6-dev must be of the same
# version: the step fails, saying so, where the base's libc6 is another, and where the install
# would change it. The step's name gives both versions as Debian's, without their epoch and revision.
ARG DEBIAN_SNAPSHOT=20261209T000000Z
ARG GCC_VERSION=4:14.2.0-1
ARG LIBC6_DEV_VERSION=2.41-12+deb13u6
# step: gcc 14.2.0 и libc6-dev 2.41
# layer: toolchain
RUN set -eu; \
    libc6="$(dpkg-query -W -f '${Version}' libc6)"; \
    if [ "$libc6" != "$LIBC6_DEV_VERSION" ]; then \
        echo "libc6-dev ${LIBC6_DEV_VERSION} is not the version of the base's libc6, ${libc6}: raise LIBC6_DEV_VERSION to it, and DEBIAN_SNAPSHOT to the first snapshot that holds it." >&2; \
        exit 1; \
    fi; \
    rm -f /etc/apt/sources.list /etc/apt/sources.list.d/*; \
    printf '%s\n' \
        'Types: deb' \
        "URIs: https://snapshot.debian.org/archive/debian/${DEBIAN_SNAPSHOT}" \
        'Suites: trixie trixie-updates' \
        'Components: main' \
        'Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp' \
        'Check-Valid-Until: no' \
        '' \
        'Types: deb' \
        "URIs: https://snapshot.debian.org/archive/debian-security/${DEBIAN_SNAPSHOT}" \
        'Suites: trixie-security' \
        'Components: main' \
        'Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp' \
        'Check-Valid-Until: no' \
        > /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "gcc=${GCC_VERSION}" "libc6-dev=${LIBC6_DEV_VERSION}"; \
    if [ "$(dpkg-query -W -f '${Version}' libc6)" != "$libc6" ]; then \
        echo "the install changed the base's libc6 ${libc6}: libc6-dev must be of its version." >&2; \
        exit 1; \
    fi; \
    rm -rf /var/lib/apt/lists/*; \
    gcc --version

# Go, the subject's toolchain, from go.dev's archive by version and sha256 for each architecture, as
# go.dev/dl lists them: GO_VERSION and its sums are those of .devcontainer/Dockerfile.
ARG TARGETARCH
ARG GO_VERSION=1.27.5
ARG GO_SHA256_AMD64=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
ARG GO_SHA256_ARM64=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
# step: Go 1.27.5
# layer: toolchain
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) sum="$GO_SHA256_AMD64" ;; \
        arm64) sum="$GO_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/go.tar.gz" "https://go.dev/dl/go${GO_VERSION}.linux-${TARGETARCH}.tar.gz"; \
    echo "${sum}  ${work}/go.tar.gz" | sha256sum --check --strict -; \
    tar -C /usr/local -xzf "$work/go.tar.gz"; \
    rm -rf "$work"; \
    /usr/local/go/bin/go version

# GOTOOLCHAIN=local: the Go above runs every go command, and none downloads another.
ENV PATH="/usr/local/go/bin:${PATH}" \
    GOTOOLCHAIN=local

# gopls, the language server of the Go extension, by `go install` at an exact version, which the Go
# checksum database vouches for, with the Go above: GOPLS_VERSION is that of
# .devcontainer/Dockerfile. What the step writes stays in one folder, removed in the same step.
ARG GOPLS_VERSION=0.24.0
# step: gopls 0.24.0
# layer: tools
RUN set -eu; \
    build="$(mktemp -d)"; \
    export GOPATH="$build" GOCACHE="$build/cache" XDG_CONFIG_HOME="$build/config"; \
    GOBIN=/usr/local/bin go install "golang.org/x/tools/gopls@v${GOPLS_VERSION}"; \
    gopls version | grep -xF "golang.org/x/tools/gopls v${GOPLS_VERSION}"; \
    go clean -cache -modcache; \
    rm -rf "$build"

# Delve, the debugger the Go extension runs as `dlv dap` for a profile of `launch` in code-server's
# settings or a lens of a test, by `go install` at an exact version, which the Go checksum database
# vouches for, with the Go above, as gopls is. It traces only the program it starts, a child of the
# learner's uid, which needs no capability (DECISIONS.md, entry 35).
ARG DELVE_VERSION=1.27.2
# step: Delve 1.27.2
# layer: tools
RUN set -eu; \
    build="$(mktemp -d)"; \
    export GOPATH="$build" GOCACHE="$build/cache" XDG_CONFIG_HOME="$build/config"; \
    GOBIN=/usr/local/bin go install "github.com/go-delve/delve/cmd/dlv@v${DELVE_VERSION}"; \
    dlv version | grep -xF "Version: ${DELVE_VERSION}"; \
    go clean -cache -modcache; \
    rm -rf "$build"

# golang.Go, the Go extension, as Open VSX's .vsix by version and sha256 — one file for every
# architecture —, installed from the file into a folder of the image that is root's, read-only to
# the learner and, with the root read-only, to everyone at run time.
ARG GOLANG_GO_VERSION=0.58.0
ARG GOLANG_GO_SHA256=bc638d118041fe91c2b437c7bc478adac9e1b9525490ab39770f4bf10f58a78d
# step: Расширение Go 0.58.0
# layer: tools
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/golang.Go.vsix" \
        "https://open-vsx.org/api/golang/Go/${GOLANG_GO_VERSION}/file/golang.Go-${GOLANG_GO_VERSION}.vsix"; \
    echo "${GOLANG_GO_SHA256}  ${work}/golang.Go.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/golang.Go.vsix"; \
    rm -rf "$work"; \
    test -d "/usr/lib/gradus-ide/extensions/golang.go-${GOLANG_GO_VERSION}"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script it starts by. COPY --chmod gives its mode
# to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
# layer: ide
COPY --chmod=0644 settings.json config.yaml start.sh /etc/gradus-ide/

# The learner: the base's user coder, and its group, take the learner's uid and gid, so that the
# files of the course's workspace/ stay theirs and the uid has a name in the container. -o: a gid
# such as macOS's 20 is taken in Debian already. /cache is the folder the volume of gradus's cache of
# the toolchain is mounted on, the uid's, since a new volume takes the owner of that folder; /run/ide
# the folder of code-server's socket, which code-server, as the learner, makes there, the uid's too
# — the container mounts a tmpfs of the uid on it, which takes nothing of the folder below. Last, no
# program of the image keeps a set-uid or set-gid bit.
ARG LEARNER_UID
ARG LEARNER_GID
# step: Пользователь ученика
# layer: system
RUN set -eu; \
    : "${LEARNER_UID:?the image is built with --build-arg LEARNER_UID}"; \
    : "${LEARNER_GID:?the image is built with --build-arg LEARNER_GID}"; \
    groupmod -o -g "$LEARNER_GID" coder; \
    usermod -o -u "$LEARNER_UID" -g "$LEARNER_GID" coder; \
    chown -R "$LEARNER_UID:$LEARNER_GID" /home/coder; \
    mkdir -p /cache /run/ide /workspace; \
    chown "$LEARNER_UID:$LEARNER_GID" /cache /run/ide; \
    chmod 0755 /cache /etc/gradus-ide /etc/gradus-ide/start.sh; \
    chmod 0700 /run/ide; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# Go's caches, its modules, its GOPATH and gopls's cache, under /cache, the volume; no proxy of
# modules and no other toolchain, as the container has no network; no gallery of extensions.
ENV GOCACHE=/cache/go-build \
    GOMODCACHE=/cache/mod \
    GOPATH=/cache/gopath \
    XDG_CACHE_HOME=/cache/xdg \
    GOPROXY=off \
    GOTOOLCHAIN=local \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
