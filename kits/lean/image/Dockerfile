# The image of the Lean kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, with the toolchain of the subject — Lean 4 with Lake, Mathlib
# built beforehand with its dependencies, and the Lean 4 extension with its infoview —, built by
# gradus on the learner's machine, for the learner's uid, from this folder of the kit in the binary.
# Everything is pinned: the base by tag and digest, each download by its version and a sha256,
# Debian's packages by exact versions from a snapshot of the archive, checked by apt's signatures,
# and Mathlib by its commit and one sha256 of its cache (the step of Mathlib says how); `just
# ci-lint` checks the pins of the base and of the downloads. A version is raised by hand, with its
# sums, and with the description of the environment, README.html and README.ru.html, which names it.
# docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The first two steps are those of the Go kit's image, word for word, so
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

# zstd, which unpacks Lean's archive, a .tar.zst — the base has neither zstd nor unzip, and the
# .zip of the same release is half as large again —, by its exact version from Debian's archive and
# its security updates as they stood at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS by the
# base's ca-certificates and checked by apt against Debian's keyring of the base. Its library,
# libzstd1, is the base's already and must stay of its version: the step fails, saying so, where
# the base's is another, and where the install would change it. The step's name gives the version
# as Debian's, without its revision.
ARG DEBIAN_SNAPSHOT=20261209T000000Z
ARG ZSTD_VERSION=1.5.7+dfsg-1
# step: zstd 1.5.7
RUN set -eu; \
    libzstd="$(dpkg-query -W -f '${Version}' libzstd1)"; \
    if [ "$libzstd" != "$ZSTD_VERSION" ]; then \
        echo "zstd ${ZSTD_VERSION} is not the version of the base's libzstd1, ${libzstd}: raise ZSTD_VERSION to it, and DEBIAN_SNAPSHOT to a snapshot that holds it." >&2; \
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
        "zstd=${ZSTD_VERSION}"; \
    if [ "$(dpkg-query -W -f '${Version}' libzstd1)" != "$libzstd" ]; then \
        echo "the install changed the base's libzstd1 ${libzstd}: zstd must be of its version." >&2; \
        exit 1; \
    fi; \
    rm -rf /var/lib/apt/lists/*; \
    zstd --version

# Lean, the subject's toolchain, from its releases on GitHub by version and sha256 for each
# architecture, as the release gives them: lean, lake, and the clang and the libraries with which
# Lake links a program of Lean, unpacked into /opt/lean. Its programs are linked into /usr/local/bin,
# on the PATH of every shell: code-server's extension host and its terminal take theirs from a
# login shell, which resets the PATH the image's environment sets. Not elan, Lean's manager of
# toolchains, which downloads a toolchain a project names: the Lean above runs every command, and
# the Lean 4 extension starts its server with it, as the settings of code-server let it.
ARG TARGETARCH
ARG LEAN_VERSION=4.37.0
ARG LEAN_SHA256_AMD64=7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43
ARG LEAN_SHA256_ARM64=fa099aaa5180a3fe5ee9765eacab0db88f4c7c510b39fe01d03095643fef0483
# step: Lean 4.37.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux; sum="$LEAN_SHA256_AMD64" ;; \
        arm64) platform=linux_aarch64; sum="$LEAN_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/lean.tar.zst" "https://github.com/leanprover/lean4/releases/download/v${LEAN_VERSION}/lean-${LEAN_VERSION}-${platform}.tar.zst"; \
    echo "${sum}  ${work}/lean.tar.zst" | sha256sum --check --strict -; \
    mkdir -p /opt/lean; \
    tar -C /opt/lean --zstd --strip-components=1 -xf "$work/lean.tar.zst"; \
    rm -rf "$work"; \
    for program in lean lake leanc leanchecker; do \
        test -x "/opt/lean/bin/${program}"; \
        ln -s "/opt/lean/bin/${program}" "/usr/local/bin/${program}"; \
    done; \
    lean --version | grep -q "^Lean (version ${LEAN_VERSION}, "; \
    lake --version | grep -q "(Lean version ${LEAN_VERSION})"

# Mathlib, the library of mathematics of Lean, built beforehand, in /opt/mathlib, where a lesson's
# project of Lake takes it by a path and finds its dependencies by its packagesDir, the prompt says
# how; the container has no network to fetch it, and its build from its sources takes hours. Its
# pins: Mathlib's tag, a clone checked against MATHLIB_COMMIT; its eight dependencies at the commits
# of its lake-manifest.json, which Lake clones and checks out, from github.com; and its cache of
# built files, which its own tool fetches from cache.mathlib.org and does not check, by one sha256
# of the list of the sha256 of its files, MATHLIB_CACHE_SHA256: the files of a commit are those its
# CI built once, the same for amd64 and arm64. Then a project that imports the whole of Mathlib is
# built once, as root, so that every file Lake keeps beside Mathlib's — the hash of a file it
# read — is written here and not at a lesson, when the root is read-only; the project and the
# cache's download go, and so does the program of Mathlib's tool. MATHLIB_NO_CACHE_ON_UPDATE, here
# and in the image's environment, keeps Mathlib's hook from fetching the cache for a new project;
# LAKE_NO_CACHE keeps Lake from asking Reservoir, reservoir.lean-lang.org, for builds of packages:
# it builds the few modules of Mathlib's tool itself.
ARG MATHLIB_COMMIT=b19a33db3379b26e9dd8e640ee93c4f0548fca0a
ARG MATHLIB_CACHE_SHA256=002700dde01463e5fc721d6d8b7cb5ca501407d7f9bb2b8960da470daf7670b7
# step: Mathlib v4.37.0
RUN set -eu; \
    umask 022; \
    work="$(mktemp -d)"; \
    export MATHLIB_NO_CACHE_ON_UPDATE=1 LAKE_NO_CACHE=1 XDG_CACHE_HOME="$work/cache" HOME="$work/home"; \
    git -c advice.detachedHead=false clone --quiet --depth 1 --branch "v${LEAN_VERSION}" \
        https://github.com/leanprover-community/mathlib4.git /opt/mathlib; \
    if [ "$(git -C /opt/mathlib rev-parse HEAD)" != "$MATHLIB_COMMIT" ]; then \
        echo "Mathlib's tag v${LEAN_VERSION} is not the commit ${MATHLIB_COMMIT}." >&2; \
        exit 1; \
    fi; \
    (cd /opt/mathlib && lake exe cache get); \
    sum="$(cd "$work/cache/mathlib" && sha256sum -- *.ltar | sha256sum | cut -d ' ' -f 1)"; \
    if [ "$sum" != "$MATHLIB_CACHE_SHA256" ]; then \
        echo "Mathlib's cache is not the one of MATHLIB_CACHE_SHA256: ${sum}." >&2; \
        exit 1; \
    fi; \
    mkdir "$work/warm"; \
    printf '%s\n' \
        'name = "warm"' \
        'defaultTargets = ["Warm"]' \
        "buildDir = \"$work/build\"" \
        'packagesDir = "/opt/mathlib/.lake/packages"' \
        '' \
        '[[lean_lib]]' \
        'name = "Warm"' \
        '' \
        '[[require]]' \
        'name = "mathlib"' \
        'path = "/opt/mathlib"' \
        > "$work/warm/lakefile.toml"; \
    printf 'leanprover/lean4:v%s\n' "$LEAN_VERSION" > "$work/warm/lean-toolchain"; \
    printf 'import Mathlib\n' > "$work/warm/Warm.lean"; \
    (cd "$work/warm" && lake build --quiet); \
    rm -rf "$work" /opt/mathlib/.lake/build/bin; \
    chmod -R a+rX,go-w /opt/mathlib

# leanprover.lean4, the Lean 4 extension, with its infoview, which shows the goals of a proof at the
# cursor: Open VSX's .vsix by version and sha256, one for every architecture. It is installed with
# no gallery, so that the extension its pack names, a server of TOML of no version, is not fetched
# with it; the extension runs without it. Installed from the file into a folder of the image that is
# root's, read-only to the learner and, with the root read-only, to everyone at run time.
ARG LEAN4_EXTENSION_VERSION=0.0.246
ARG LEAN4_EXTENSION_SHA256=b6cda2af693b0220e4a8863b49b4bb9f9ef13d7679a814b07a894134da50f017
# step: Расширение Lean 4 0.0.246
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/lean4.vsix" \
        "https://open-vsx.org/api/leanprover/lean4/${LEAN4_EXTENSION_VERSION}/file/leanprover.lean4-${LEAN4_EXTENSION_VERSION}.vsix"; \
    echo "${LEAN4_EXTENSION_SHA256}  ${work}/lean4.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" EXTENSIONS_GALLERY='{"serviceUrl":""}' /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/lean4.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/leanprover.lean4-${LEAN4_EXTENSION_VERSION}/package.json"; \
    test "$(ls /usr/lib/gradus-ide/extensions | grep -c -v '^extensions.json$')" = 1; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script it starts by. COPY --chmod gives its mode
# to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
COPY --chmod=0644 settings.json config.yaml start.sh /etc/gradus-ide/

# The learner: the base's user coder, and its group, take the learner's uid and gid, so that the
# files of the course's workspace/ stay theirs and the uid has a name in the container. -o: a gid
# such as macOS's 20 is taken in Debian already. /cache is the folder the volume of gradus's cache is
# mounted on, the uid's, since a new volume takes the owner of that folder; /run/ide the folder of
# code-server's socket, which code-server, as the learner, makes there, the uid's too — the
# container mounts a tmpfs of the uid on it, which takes nothing of the folder below. Last, no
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

# Mathlib's hook fetches no cache for a lesson's new project, nor Lake builds of packages: Mathlib
# is built already, and the container has no network. git trusts Mathlib and its packages, root's,
# which Lake reads as the learner: otherwise git refuses a repository of another owner, and Lake,
# finding none, would fetch it. The caches of the tools under /cache, the volume; a lesson's builds
# under /tmp, the container's own tmpfs, by its lakefile's buildDir, as the prompt says. No gallery
# of extensions.
ENV MATHLIB_NO_CACHE_ON_UPDATE=1 \
    LAKE_NO_CACHE=1 \
    GIT_CONFIG_COUNT=2 \
    GIT_CONFIG_KEY_0=safe.directory \
    GIT_CONFIG_VALUE_0=/opt/mathlib \
    GIT_CONFIG_KEY_1=safe.directory \
    GIT_CONFIG_VALUE_1=/opt/mathlib/.lake/packages/* \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
