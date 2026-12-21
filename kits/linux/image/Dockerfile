# The image of the Linux kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, whose terminal runs bash, over the system of its base, Debian 13,
# with the utilities a course of the command line reads, runs and checks — Debian's own, from a
# snapshot of its archive —, ShellCheck, which lints a script, shfmt, which formats one, bats, which
# tests one, with its helper libraries, and the extension Bash IDE, built by gradus on the learner's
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
# rest from BuildKit's cache. The steps up to Debian's packages are those of the Go kit's image,
# word for word, so that BuildKit's cache and Docker's layers serve both images. No `# syntax=`
# line: no frontend of BuildKit is pulled.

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

# The utilities a course of the command line works with, beyond those of the base — bash 5.2,
# coreutils, findutils, grep, sed, mawk, procps, psmisc, htop, less, nano, man-db and its pages of
# section 1 —: the pages of the system calls, the C library and the concepts, sections 2, 3, 5 and
# 7, which `man 7 signal` and `man 2 fork` read; file, strace, lsof, jq, tree, bc, gawk, tmux, vim,
# rsync, the archivers, inotify-tools and acl. Debian's packages by exact versions from Debian's
# archive and its security updates as they stood at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS
# by the base's ca-certificates and checked by apt against Debian's keyring of the base; what they
# depend on comes from the same snapshot, so the step installs the same files at every build. The
# index of the manual pages is built here, for `man -k` and `apropos`, on a root that is read-only
# at run time.
ARG DEBIAN_SNAPSHOT=20261220T000000Z
# step: Утилиты Debian 13
RUN set -eu; \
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
        "manpages=6.9.1-1" \
        "manpages-dev=6.9.1-1" \
        "file=1:5.46-5" \
        "strace=6.13+ds-1" \
        "lsof=4.99.4+dfsg-2" \
        "jq=1.7.1-6+deb13u4" \
        "tree=2.2.1-1" \
        "bc=1.07.1-4" \
        "gawk=1:5.2.1-2+b1" \
        "tmux=3.5a-3" \
        "vim=2:9.1.1230-2+deb13u2" \
        "rsync=3.5.0+ds1-0+deb13u2" \
        "xz-utils=5.8.1-1+deb13u2" \
        "zstd=1.5.7+dfsg-1+deb13u1" \
        "bzip2=1.0.8-6" \
        "zip=3.0-15+deb13u1" \
        "unzip=6.0-29+deb13u1" \
        "inotify-tools=4.23.9.0-2+b1" \
        "acl=2.3.2-2+b1"; \
    rm -rf /var/lib/apt/lists/*; \
    mandb --quiet; \
    man -w 7 signal; \
    man -w 2 fork; \
    for program in file strace lsof jq tree bc gawk tmux vim rsync xz zstd bzip2 zip unzip inotifywait setfacl; do \
        command -v "$program" > /dev/null; \
    done

# The tools of a script, each from its author's releases on GitHub by version and sha256 for each
# architecture: ShellCheck, a static program, which lints a script; shfmt, a static program, which
# formats one; bats-core, a program in bash, which tests one, with its libraries bats-support,
# bats-assert and bats-file in BATS_LIB_PATH, which a test loads by `bats_load_library`, and its
# pages of the manual, which the index of the manual takes in again. The
# extension Bash IDE runs the same ShellCheck and shfmt, so that the tutor and the IDE judge alike.
ARG TARGETARCH
ARG SHELLCHECK_VERSION=0.12.0
ARG SHELLCHECK_SHA256_AMD64=11b3672390576d2dc9d7172d52d51a90f917100b07e0f840a1a96bcc6bc9294e
ARG SHELLCHECK_SHA256_ARM64=67c620344c90f87fe229844d537bc45499c9e6bb93efeb136d0ccf05b6f51aed
ARG SHFMT_VERSION=3.15.0
ARG SHFMT_SHA256_AMD64=f2492d84c0608cccadabf7b1f94f0b669352f17c5d19ecac5f1418b6835f5e41
ARG SHFMT_SHA256_ARM64=80d76b688845a088c186a33842ab92678de473535e8c4a52a8777d0c69bd435a
ARG BATS_VERSION=1.14.0
ARG BATS_SUPPORT_VERSION=0.3.0
ARG BATS_ASSERT_VERSION=2.2.4
ARG BATS_FILE_VERSION=0.4.0
# step: ShellCheck 0.12.0, shfmt 3.15.0 и bats 1.14.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) shellcheck_arch=x86_64; shellcheck_sum="$SHELLCHECK_SHA256_AMD64"; shfmt_sum="$SHFMT_SHA256_AMD64" ;; \
        arm64) shellcheck_arch=aarch64; shellcheck_sum="$SHELLCHECK_SHA256_ARM64"; shfmt_sum="$SHFMT_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    for download in \
        "shellcheck.tar.gz https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}/shellcheck-v${SHELLCHECK_VERSION}.linux.${shellcheck_arch}.tar.gz ${shellcheck_sum}" \
        "shfmt https://github.com/mvdan/sh/releases/download/v${SHFMT_VERSION}/shfmt_v${SHFMT_VERSION}_linux_${TARGETARCH} ${shfmt_sum}" \
        "bats-core.tar.gz https://github.com/bats-core/bats-core/archive/refs/tags/v${BATS_VERSION}.tar.gz bb537b70b15b732f6d8827dd6578e3d8ce166636ce1f18ea9a074184fcce9177" \
        "bats-support.tar.gz https://github.com/bats-core/bats-support/archive/refs/tags/v${BATS_SUPPORT_VERSION}.tar.gz 7815237aafeb42ddcc1b8c698fc5808026d33317d8701d5ec2396e9634e2918f" \
        "bats-assert.tar.gz https://github.com/bats-core/bats-assert/archive/refs/tags/v${BATS_ASSERT_VERSION}.tar.gz e305df20c4c36cba4570e10f1cd824efb1ae71d88b5ef474550781ebee04192f" \
        "bats-file.tar.gz https://github.com/bats-core/bats-file/archive/refs/tags/v${BATS_FILE_VERSION}.tar.gz 9b69043241f3af1c2d251f89b4fcafa5df3f05e97b89db18d7c9bdf5731bb27a"; \
    do \
        set -- $download; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors -o "$work/$1" "$2"; \
        echo "$3  ${work}/$1" | sha256sum --check --strict -; \
    done; \
    tar -C "$work" --no-same-owner -xzf "$work/shellcheck.tar.gz"; \
    install -m 0755 "$work/shellcheck-v${SHELLCHECK_VERSION}/shellcheck" /usr/local/bin/shellcheck; \
    install -m 0755 "$work/shfmt" /usr/local/bin/shfmt; \
    tar -C "$work" --no-same-owner -xzf "$work/bats-core.tar.gz"; \
    "$work/bats-core-${BATS_VERSION}/install.sh" /usr/local; \
    for library in "bats-support ${BATS_SUPPORT_VERSION}" "bats-assert ${BATS_ASSERT_VERSION}" "bats-file ${BATS_FILE_VERSION}"; do \
        set -- $library; \
        tar -C "$work" --no-same-owner -xzf "$work/$1.tar.gz"; \
        mkdir -p "/usr/lib/bats/$1"; \
        cp "$work/$1-$2/load.bash" "/usr/lib/bats/$1/"; \
        cp -R "$work/$1-$2/src" "/usr/lib/bats/$1/"; \
    done; \
    rm -rf "$work"; \
    chmod -R a+rX,go-w /usr/lib/bats /usr/local/lib/bats-core /usr/local/libexec/bats-core; \
    mandb --quiet; \
    shellcheck --version | grep -qxF "version: ${SHELLCHECK_VERSION}"; \
    shfmt --version | grep -qxF "v${SHFMT_VERSION}"; \
    bats --version | grep -qxF "Bats ${BATS_VERSION}"

# mads-hartmann.bash-ide-vscode, Bash IDE, the language server of bash in the IDE — completion, the
# documentation of a command, the symbols of a script, ShellCheck's findings and shfmt's formatting
# —, as Open VSX's .vsix by version and sha256, one file for every architecture, its server in
# JavaScript, installed from the file into a folder of the image that is root's, read-only to the
# learner and, with the root read-only, to everyone at run time.
ARG BASH_IDE_VERSION=1.43.2
ARG BASH_IDE_SHA256=2eb16563ed946b801a45d3d298f0ca35a268d39656ea18f33062ff9d65fc04c2
# step: Расширение Bash IDE 1.43.2
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/bash-ide.vsix" \
        "https://open-vsx.org/api/mads-hartmann/bash-ide-vscode/${BASH_IDE_VERSION}/file/mads-hartmann.bash-ide-vscode-${BASH_IDE_VERSION}.vsix"; \
    echo "${BASH_IDE_SHA256}  ${work}/bash-ide.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/bash-ide.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/mads-hartmann.bash-ide-vscode-${BASH_IDE_VERSION}/out/server.js"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# code-server's settings and keys, copied into its user's data at each start; its configuration
# file, which it reads and, read-only, does not write; and the script it starts by. COPY --chmod
# gives its mode to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
COPY --chmod=0644 settings.json keybindings.json config.yaml start.sh /etc/gradus-ide/

# The learner: the base's user coder, and its group, take the learner's uid and gid, so that the
# files of the course's workspace/ stay theirs and the uid has a name in the container. -o: a gid
# such as macOS's 20 is taken in Debian already. /run/ide is the folder of code-server's socket,
# which code-server, as the learner, makes there, the uid's — the container mounts a tmpfs of the
# uid on it, which takes nothing of the folder below. Last, no program of the image keeps a set-uid
# or set-gid bit.
ARG LEARNER_UID
ARG LEARNER_GID
# step: Пользователь ученика
RUN set -eu; \
    : "${LEARNER_UID:?the image is built with --build-arg LEARNER_UID}"; \
    : "${LEARNER_GID:?the image is built with --build-arg LEARNER_GID}"; \
    groupmod -o -g "$LEARNER_GID" coder; \
    usermod -o -u "$LEARNER_UID" -g "$LEARNER_GID" coder; \
    chown -R "$LEARNER_UID:$LEARNER_GID" /home/coder; \
    mkdir -p /run/ide /workspace; \
    chown "$LEARNER_UID:$LEARNER_GID" /run/ide; \
    chmod 0755 /etc/gradus-ide /etc/gradus-ide/start.sh; \
    chmod 0700 /run/ide; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# bats loads its libraries from BATS_LIB_PATH; less pages the manual and long output; no gallery of
# extensions.
ENV BATS_LIB_PATH=/usr/lib/bats \
    PAGER=less \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
