# The image of the Rust kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, with the toolchain of the subject — Rust with cargo, clippy and
# rustfmt, the source of its standard library, the rust-analyzer extension with its own server,
# CodeLLDB, and gcc with libc6-dev, the linker rustc calls —, built by gradus on the learner's
# machine, for the learner's uid, from this folder of the kit in the binary. Everything is pinned:
# the base by tag and digest, each download by its version and a sha256, Debian's packages by exact
# versions from a snapshot of the archive, checked by apt's signatures; `just ci-lint` checks the
# pins. A version is raised by hand, with its sums, and with the description of the environment,
# README.html and README.ru.html, which names it. docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to gcc are those of the Go kit's image, word for word, so
# that BuildKit's cache and Docker's layers serve both images. No `# syntax=` line: no frontend of
# BuildKit is pulled.
# step: code-server 4.149.1
FROM codercom/code-server:4.149.1@sha256:1f1b0f56afa94fff5296af7e691b8590be72642c0723f9a9c4315c2906628baa

USER root

# The base's built-in Copilot, the extension Copilot Chat and the native runtime of its SDK, goes;
# the SDK's JavaScript, @microsoft/copilot-sdk, stays, since code-server does not start without it.
# So do the base's ways to root: the file of sudo without a password for coder and fixuid, which is
# set-uid root; the set-uid bits of the rest go in the last step. The base's entrypoint.sh, which runs
# both, is not used.
# step: Без Copilot, sudo и fixuid
RUN set -eu; \
    rm -rf /usr/lib/code-server/lib/vscode/extensions/copilot \
        /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk-linux-*; \
    test -d /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk; \
    rm -f /etc/sudoers.d/nopasswd /usr/local/bin/fixuid; \
    rm -rf /etc/fixuid

# gcc and libc6-dev, the linker rustc calls and the C library it links against, by exact versions from
# Debian's archive and its security updates as they stood at DEBIAN_SNAPSHOT, snapshot.debian.org,
# over HTTPS by the base's ca-certificates and checked by apt against Debian's keyring of the
# base. The snapshot is the first that holds the base's libc6, and libc6-dev must be of the same
# version: the step fails, saying so, where the base's libc6 is another, and where the install
# would change it. The step's name gives both versions as Debian's, without their epoch and revision.
ARG DEBIAN_SNAPSHOT=20261209T000000Z
ARG GCC_VERSION=4:14.2.0-1
ARG LIBC6_DEV_VERSION=2.41-12+deb13u6
# step: gcc 14.2.0 и libc6-dev 2.41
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

# Rust, the subject's toolchain, from static.rust-lang.org by version and sha256 for each
# architecture, as the archive's .sha256 files give them: the standalone installer, of which the
# step installs rustc, the standard library, cargo, clippy and rustfmt into /usr/local; and the
# source of the standard library, one archive for every architecture, which rust-analyzer reads for
# std. Not the toolchain's rust-analyzer: the extension below brings its own, of its version. The
# .tar.gz archives, since the base has no xz. Neither rustup nor its proxies: the Rust above runs
# every cargo command, and none downloads another toolchain. What the step writes stays in one
# folder, removed in the same step.
ARG TARGETARCH
ARG RUST_VERSION=1.100.1
ARG RUST_SHA256_AMD64=0b9af2dbe8d25733adcaac2da452fbe3e43cf4300255102d20d4d1c2e386935d
ARG RUST_SHA256_ARM64=f86f656ac30e656a306e3af48b8333fe9e9616454301714358c05a91dfd2754e
ARG RUST_SRC_SHA256=6371047fbdd595fa0df700f45b829d2c26e69b35e8556f8fe43b0c5ac6656e92
# step: Rust 1.100.1
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) target=x86_64-unknown-linux-gnu; sum="$RUST_SHA256_AMD64" ;; \
        arm64) target=aarch64-unknown-linux-gnu; sum="$RUST_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rust.tar.gz" "https://static.rust-lang.org/dist/rust-${RUST_VERSION}-${target}.tar.gz"; \
    echo "${sum}  ${work}/rust.tar.gz" | sha256sum --check --strict -; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rust-src.tar.gz" "https://static.rust-lang.org/dist/rust-src-${RUST_VERSION}.tar.gz"; \
    echo "${RUST_SRC_SHA256}  ${work}/rust-src.tar.gz" | sha256sum --check --strict -; \
    tar -C "$work" -xzf "$work/rust.tar.gz"; \
    tar -C "$work" -xzf "$work/rust-src.tar.gz"; \
    "$work/rust-${RUST_VERSION}-${target}/install.sh" --prefix=/usr/local --disable-ldconfig \
        --components="rustc,rust-std-${target},cargo,clippy-preview,rustfmt-preview"; \
    "$work/rust-src-${RUST_VERSION}/install.sh" --prefix=/usr/local --disable-ldconfig; \
    rm -rf "$work" /usr/local/lib/rustlib/uninstall.sh /usr/local/share/doc/rust; \
    rustc --version | grep -q "^rustc ${RUST_VERSION} "; \
    cargo --version | grep -q "^cargo ${RUST_VERSION} "; \
    cargo clippy --version; \
    cargo fmt --version; \
    test -f "$(rustc --print sysroot)/lib/rustlib/src/rust/library/std/src/lib.rs"

# rust-lang.rust-analyzer, the rust-analyzer extension, as Open VSX's .vsix of its platform by
# version and sha256 for each architecture, which holds the language server of the same version: the
# extension and its server read the same settings, which a server of another version may not
# (the toolchain's of Rust 1.100.1 refuses some of the extension's of 0.3.3154). Installed from
# the file into a folder of the image that is root's, read-only to the learner and, with the root
# read-only, to everyone at run time.
ARG RUST_ANALYZER_VERSION=0.3.3154
ARG RUST_ANALYZER_SHA256_AMD64=0b6ca0ce91383b2443d740f96555789defc4a2337c55ad79eb0b626cffa1e839
ARG RUST_ANALYZER_SHA256_ARM64=ddd7fd10c1b2e2cabb4142f8644553b076c89959d91ad3eed5f73230477bdc40
# step: Расширение rust-analyzer 0.3.3154
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$RUST_ANALYZER_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$RUST_ANALYZER_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rust-analyzer.vsix" \
        "https://open-vsx.org/api/rust-lang/rust-analyzer/${platform}/${RUST_ANALYZER_VERSION}/file/rust-lang.rust-analyzer-${RUST_ANALYZER_VERSION}@${platform}.vsix"; \
    echo "${sum}  ${work}/rust-analyzer.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/rust-analyzer.vsix"; \
    rm -rf "$work"; \
    test -x "/usr/lib/gradus-ide/extensions/rust-lang.rust-analyzer-${RUST_ANALYZER_VERSION}/server/rust-analyzer"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# vadimcn.vscode-lldb, CodeLLDB, the debugger the rust-analyzer extension starts from a lens of a
# test or a profile of `launch` in code-server's settings: the .vsix of its platform from its
# releases on GitHub, by version and sha256 for each architecture, which holds its own LLDB and
# Python and so downloads nothing at its first start, as Open VSX's .vsix of no platform would.
# LLDB traces only the program it starts, a child of the learner's uid, which needs no capability
# (DECISIONS.md, entry 35).
ARG CODELLDB_VERSION=1.12.3
ARG CODELLDB_SHA256_AMD64=1cd7f386598022b51a5b93b9ffa23e812b23f519cfe1833384ec4bef4bfd1be1
ARG CODELLDB_SHA256_ARM64=0887f67d440554617894266f80706b700907c36b95e6e49d23b95a0e05318101
# step: CodeLLDB 1.12.3
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$CODELLDB_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$CODELLDB_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/codelldb.vsix" \
        "https://github.com/vadimcn/codelldb/releases/download/v${CODELLDB_VERSION}/codelldb-${platform}.vsix"; \
    echo "${sum}  ${work}/codelldb.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/codelldb.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/vadimcn.vscode-lldb-${CODELLDB_VERSION}/platform.ok"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script it starts by. COPY --chmod gives its mode
# to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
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

# Cargo's home under /cache, the volume; its builds under /tmp, the container's own tmpfs, out of
# the lesson's folder, which keeps its sources and Cargo.lock alone. A folder of builds is the
# course's alone, as its container is, and goes with it: cargo knows a crate by its name and
# version, not by its folder, so that two crates of one name in a folder shared by every course
# would take each other's builds, wait on each other's locks and never be cleared. A crate of the
# standard library alone builds again in about a second. No index of crates is fetched, as the
# container has no network; no gallery of extensions.
ENV CARGO_HOME=/cache/cargo \
    CARGO_TARGET_DIR=/tmp/cargo-target \
    CARGO_NET_OFFLINE=true \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
