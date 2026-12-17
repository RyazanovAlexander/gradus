# The image of the TypeScript kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, whose own TypeScript is the language service of the IDE and
# whose js-debug is its debugger, with the toolchain of the subject — Node, which runs TypeScript by
# stripping its types, and tsc, the native compiler of TypeScript, which checks them, with the types
# of Node's API —, built by gradus on the learner's machine, for the learner's uid, from this folder
# of the kit in the binary. Everything is pinned: the base by tag and digest, each download by its
# version and a sha256; `just ci-lint` checks the pins. A version is raised by hand, with its sums,
# and with the description of the environment, README.html and README.ru.html, which names it.
# docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to the toolchain are those of the Go kit's image, word for
# word, so that BuildKit's cache and Docker's layers serve both images. No `# syntax=` line: no
# frontend of BuildKit is pulled.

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

# libatomic1, which nodejs.org's build of Node links and the base lacks, by its exact version from
# Debian's archive as it stood at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS by the base's
# ca-certificates and checked by apt against Debian's keyring of the base, as the Go kit's image
# takes gcc, whose dependency it is there. The step's name gives its version as Debian's, without
# its revision.
ARG DEBIAN_SNAPSHOT=20261209T000000Z
ARG LIBATOMIC1_VERSION=14.2.0-19
# step: libatomic1 14.2.0
RUN set -eu; \
    rm -f /etc/apt/sources.list /etc/apt/sources.list.d/*; \
    printf '%s\n' \
        'Types: deb' \
        "URIs: https://snapshot.debian.org/archive/debian/${DEBIAN_SNAPSHOT}" \
        'Suites: trixie trixie-updates' \
        'Components: main' \
        'Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp' \
        'Check-Valid-Until: no' \
        > /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "libatomic1=${LIBATOMIC1_VERSION}"; \
    rm -rf /var/lib/apt/lists/*; \
    test "$(dpkg-query -W -f '${Version}' libatomic1)" = "$LIBATOMIC1_VERSION"

# Node, the subject's runtime: nodejs.org's build for Linux by version and sha256 for each
# architecture, as the release's SHASUMS256.txt gives them; the .tar.gz, since the base has no xz.
# Its bin, lib, include and share unpacked into /usr/local, so that node, npm and npx are on the
# PATH of every user; the README, the changelog and the license of the archive stay out of it. Node
# runs a .ts file by stripping its types, with no flag and no build. code-server's own Node, which
# runs the IDE, is another and stays off the PATH.
ARG TARGETARCH
ARG NODE_VERSION=26.15.0
ARG NODE_SHA256_AMD64=a531f5c08156828506cb0db029ef0ed4c4411482a2961763bcb1408ff2dbc0c0
ARG NODE_SHA256_ARM64=7fee839b2ac4e5f1ed4cf56c2e484b317e9ca8e06b7829fa10ba465a98251e67
# step: Node 26.15.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$NODE_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$NODE_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/node.tar.gz" \
        "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-${platform}.tar.gz"; \
    echo "${sum}  ${work}/node.tar.gz" | sha256sum --check --strict -; \
    tar -C /usr/local --strip-components=1 --no-same-owner -xzf "$work/node.tar.gz" \
        "node-v${NODE_VERSION}-${platform}/bin" "node-v${NODE_VERSION}-${platform}/lib" \
        "node-v${NODE_VERSION}-${platform}/include" "node-v${NODE_VERSION}-${platform}/share"; \
    rm -rf "$work"; \
    node --version | grep -qxF "v${NODE_VERSION}"; \
    npm --version

# tsc, the checker of types the tutor runs: TypeScript's native compiler, the package of npm of its
# platform, by version and sha256 for each architecture, whose lib/ holds the program and the
# declarations of the standard library beside it; the package `typescript` itself only finds that
# program by Node, and is not taken. The types of Node's API, @types/node of Node's major version,
# and undici-types, which it imports, by version and sha256, are packages of a folder node_modules
# at the root of the image, which tsc and the IDE both find going up from any lesson's folder of
# /workspace. Each archive is unpacked, not installed by npm: nothing is resolved over the network.
# The step ends by checking a small project of the types of Node with tsc, as a lesson is checked,
# from a folder of /tmp, which finds /node_modules going up as a lesson's folder does.
# The IDE's language service is code-server's own TypeScript, another version.
ARG TYPESCRIPT_VERSION=7.0.2
ARG TYPESCRIPT_SHA256_AMD64=7ecad6f67377e831856367ab062ef394f21506a611405bf8ac0ff039348637d3
ARG TYPESCRIPT_SHA256_ARM64=c83d931ac9dd7549cde6e71246aa9d6a9812843023df3e277fe3b5dcf41dd0ea
ARG NODE_TYPES_VERSION=26.6.12
ARG NODE_TYPES_SHA256=6f95258fb2191ed1bd8b5c4e5408e90493e21d33458e14223328612bb2dd7cc2
ARG UNDICI_TYPES_VERSION=8.9.0
ARG UNDICI_TYPES_SHA256=3a587851ccbf1021b20eac8a38eb819d7e2a1ab77aa477cb24cae5473a3e78c6
# step: TypeScript 7.0.2 и типы Node 26.6.12
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$TYPESCRIPT_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$TYPESCRIPT_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    for package in \
        "/usr/local/lib/typescript @typescript/typescript-${platform}/-/typescript-${platform}-${TYPESCRIPT_VERSION}.tgz ${sum}" \
        "/node_modules/@types/node @types/node/-/node-${NODE_TYPES_VERSION}.tgz ${NODE_TYPES_SHA256}" \
        "/node_modules/undici-types undici-types/-/undici-types-${UNDICI_TYPES_VERSION}.tgz ${UNDICI_TYPES_SHA256}"; \
    do \
        set -- $package; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
            -o "$work/package.tgz" "https://registry.npmjs.org/$2"; \
        echo "$3  ${work}/package.tgz" | sha256sum --check --strict -; \
        mkdir -p "$1"; \
        tar -C "$1" --strip-components=1 --no-same-owner -xzf "$work/package.tgz"; \
        rm "$work/package.tgz"; \
    done; \
    rm -rf "$work"; \
    chmod -R a+rX,go-w /usr/local/lib/typescript /node_modules; \
    ln -s /usr/local/lib/typescript/lib/tsc /usr/local/bin/tsc; \
    tsc --version | grep -qxF "Version ${TYPESCRIPT_VERSION}"; \
    grep -qF "\"version\": \"${NODE_TYPES_VERSION}\"" /node_modules/@types/node/package.json; \
    grep -qF "\"version\": \"${UNDICI_TYPES_VERSION}\"" /node_modules/undici-types/package.json; \
    check="$(mktemp -d)"; \
    printf '%s\n' '{"type": "module"}' > "$check/package.json"; \
    printf '%s\n' '{"compilerOptions": {"module": "nodenext", "strict": true, "noEmit": true, "types": ["node"]}}' \
        > "$check/tsconfig.json"; \
    printf '%s\n' 'import { test } from "node:test";' 'import { Agent } from "undici-types";' \
        'export const checked: [typeof test, typeof Agent] = [test, Agent];' > "$check/check.ts"; \
    (cd "$check" && tsc --noEmit); \
    rm -rf "$check"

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
# — the container mounts a tmpfs of the uid on it, which takes nothing of the folder below; the
# folder of extensions code-server is started with, root's, with an empty manifest of them: the kit
# adds none to those code-server has built in, and code-server, which cannot write the manifest on
# the read-only root, would otherwise run no extension on the container's side and leave its
# TypeScript to the browser. Last, no program of the image keeps a set-uid or set-gid bit.
ARG LEARNER_UID
ARG LEARNER_GID
# step: Пользователь ученика
RUN set -eu; \
    : "${LEARNER_UID:?the image is built with --build-arg LEARNER_UID}"; \
    : "${LEARNER_GID:?the image is built with --build-arg LEARNER_GID}"; \
    groupmod -o -g "$LEARNER_GID" coder; \
    usermod -o -u "$LEARNER_UID" -g "$LEARNER_GID" coder; \
    chown -R "$LEARNER_UID:$LEARNER_GID" /home/coder; \
    mkdir -p /cache /run/ide /workspace /usr/lib/gradus-ide/extensions; \
    printf '[]\n' > /usr/lib/gradus-ide/extensions/extensions.json; \
    chmod 0644 /usr/lib/gradus-ide/extensions/extensions.json; \
    chown "$LEARNER_UID:$LEARNER_GID" /cache /run/ide; \
    chmod 0755 /cache /etc/gradus-ide /etc/gradus-ide/start.sh; \
    chmod 0700 /run/ide; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# npm takes no registry, as the container has no network, and checks for no update of itself; the
# volume of /cache holds what a tool keeps by XDG; no gallery of extensions.
ENV NPM_CONFIG_OFFLINE=true \
    NPM_CONFIG_UPDATE_NOTIFIER=false \
    NPM_CONFIG_FUND=false \
    NPM_CONFIG_AUDIT=false \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
