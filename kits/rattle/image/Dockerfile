# The image of the Rattle kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, with the toolchain of the subject — Rattle's compiler and AnTT,
# built here from their sources by Rattle's own bootstrap, for hours; Bazel, which builds and proves
# a lesson's crate; Rattle's library proved beforehand, in Bazel's caches, which start.sh copies
# into the volume of the caches; rattle-doc, which prints Rattle's and AnTT's documents; and AnTT's
# grammar for the IDE —, built by gradus on the learner's machine, for the learner's uid, from this
# folder of the kit in the binary, and only on x86-64 with AVX2, where Rattle runs. Everything is
# pinned: the base by tag and digest; each download by its version, or Rattle by its commit, and a
# sha256; Debian's packages by exact versions from a snapshot of the archive, checked by apt's
# signatures; AnTT's crates by its Cargo.lock; Bazel's modules by the lock file of warm/, and their
# archives by the sums of their registry. `just ci-lint` checks the pins of the base and of the
# downloads. A version is raised by hand, with its sums, the lock file, and the description of the
# environment, README.html and README.ru.html, which names it. docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache: the hours of Rattle's bootstrap are built once. The steps up to gcc
# are those of the Go kit's image, word for word, so that BuildKit's cache and Docker's layers serve
# both images. No `# syntax=` line: no frontend of BuildKit is pulled.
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

# Rattle runs only on x86-64 Linux with AVX2: its compiler emits x86-64 alone, and AnTT, which
# checks its proofs, uses AVX2. The step stops the build at once, saying so, on another
# architecture — an arm64 Mac among them — or on a processor without AVX2, before the hours of
# the toolchain's build.
ARG TARGETARCH
# step: Процессор x86-64 с AVX2
RUN set -eu; \
    if [ "$TARGETARCH" != amd64 ]; then \
        echo "Rattle runs only on x86-64 Linux, and Docker builds for ${TARGETARCH}: the kit's environment cannot be built on this machine." >&2; \
        exit 1; \
    fi; \
    if ! grep -qw avx2 /proc/cpuinfo; then \
        echo "Rattle needs a processor with AVX2, and this one has none: the kit's environment cannot be built on this machine." >&2; \
        exit 1; \
    fi

# Rattle and AnTT, the subject's toolchain, from the sources alone: Rattle has no release, and its
# repository is one commit, so its archive is taken from GitHub by that commit and a sha256, into
# /opt/rattle, the repository's folders rattle/, antt/ and x86-model/ beside each other. Its
# bootstrap.sh builds the compiler there as rattle/build/rattle: Cargo builds AnTT, AnTT builds a
# first compiler, and the compiler builds itself four times, the last two equal byte for byte —
# hours, rattle/README.md says how many and with how much memory. Cargo builds AnTT with the Rust
# nightly its rust-toolchain.toml names, from static.rust-lang.org by its date and a sha256, the
# toolchain of the host and the standard library of musl, which AnTT and the compiler link; Cargo
# fetches AnTT's crates from crates.io, checked by the sums of its Cargo.lock. Rust, the crates and
# the stages of the bootstrap stay in one folder of the step, or under rattle/build, and go with
# the step; the compiler stays, and the sources it reads.
ARG RATTLE_COMMIT=3237c1496bb7566637d2bacf51c67d8c984d4e56
ARG RATTLE_SHA256=4e5d430bc3da0ac290af65d97899923e08cb2941e95258d198666c8b752446f0
ARG RUST_NIGHTLY=2026-08-15
ARG RUST_NIGHTLY_SHA256=610be08dc530b33433e94e6639eaf73f4a5ea87f57901b607e22556b515cb365
ARG RUST_NIGHTLY_MUSL_SHA256=db871c34163ee342e34bafc725cd19fe8a081d7a6cc553dd1e3a1ada5e9d83a5
# step: Rattle 3237c14
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rattle.tar.gz" "https://codeload.github.com/anthropics/rattle/tar.gz/${RATTLE_COMMIT}"; \
    echo "${RATTLE_SHA256}  ${work}/rattle.tar.gz" | sha256sum --check --strict -; \
    mkdir -p /opt/rattle; \
    tar -C /opt/rattle --strip-components=1 --no-same-owner -xzf "$work/rattle.tar.gz"; \
    rm "$work/rattle.tar.gz"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rust.tar.gz" "https://static.rust-lang.org/dist/${RUST_NIGHTLY}/rust-nightly-x86_64-unknown-linux-gnu.tar.gz"; \
    echo "${RUST_NIGHTLY_SHA256}  ${work}/rust.tar.gz" | sha256sum --check --strict -; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/rust-musl.tar.gz" "https://static.rust-lang.org/dist/${RUST_NIGHTLY}/rust-std-nightly-x86_64-unknown-linux-musl.tar.gz"; \
    echo "${RUST_NIGHTLY_MUSL_SHA256}  ${work}/rust-musl.tar.gz" | sha256sum --check --strict -; \
    tar -C "$work" -xzf "$work/rust.tar.gz"; \
    tar -C "$work" -xzf "$work/rust-musl.tar.gz"; \
    "$work/rust-nightly-x86_64-unknown-linux-gnu/install.sh" --prefix="$work/rust" --disable-ldconfig \
        --components=rustc,rust-std-x86_64-unknown-linux-gnu,cargo; \
    "$work/rust-std-nightly-x86_64-unknown-linux-musl/install.sh" --prefix="$work/rust" --disable-ldconfig; \
    rm -rf "$work/rust.tar.gz" "$work/rust-musl.tar.gz" "$work/rust-nightly-x86_64-unknown-linux-gnu" \
        "$work/rust-std-nightly-x86_64-unknown-linux-musl"; \
    export PATH="$work/rust/bin:$PATH" CARGO_HOME="$work/cargo" HOME="$work/home"; \
    rustc --version; \
    (cd /opt/rattle/rattle && ./bootstrap.sh); \
    du -sh /opt/rattle/rattle/build/* "$work"/* || true; \
    test -x /opt/rattle/rattle/build/rattle; \
    rm -rf "$work" /opt/rattle/rattle/build/stage1 /opt/rattle/rattle/build/stage2 \
        /opt/rattle/rattle/build/stage3 /opt/rattle/rattle/build/stage4 /opt/rattle/rattle/build/stage5 \
        /opt/rattle/rattle/build/cargo; \
    chmod -R a+rX,go-w /opt/rattle

# Bazel, which builds a lesson's crate and proves it by Rattle's rules: its release on GitHub by
# version and a sha256, the version Rattle's .bazelversion names. Not Bazelisk, which would
# download the version a folder names. /usr/local/bin/bazel, a script the last step installs, runs
# it once start.sh has filled the volume of the caches.
ARG BAZEL_VERSION=9.3.1
ARG BAZEL_SHA256=7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c
# step: Bazel 9.3.1
RUN set -eu; \
    test "$(cat /opt/rattle/rattle/.bazelversion)" = "$BAZEL_VERSION"; \
    mkdir -p /opt/rattle-bazel; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o /opt/rattle-bazel/bazel "https://github.com/bazelbuild/bazel/releases/download/${BAZEL_VERSION}/bazel-${BAZEL_VERSION}-linux-x86_64"; \
    echo "${BAZEL_SHA256}  /opt/rattle-bazel/bazel" | sha256sum --check --strict -; \
    chmod 0755 /opt/rattle-bazel/bazel

# The crate the next step builds: a lesson's module of Bazel as the prompt gives it, a library
# with a contract and a test, and a program; and the lock file of its modules, which pins the
# files of Bazel's registry the build reads.
# step: Урок для прогрева Bazel
COPY warm /opt/rattle-bazel/warm

# Rattle's library proved and linked once, here, and not at a lesson, where it would take many
# minutes: Bazel builds the crate above, with the settings of the image's bazelrc that make its
# actions the same as a lesson's, into a cache of its downloads and a cache of its actions under
# /opt/rattle-bazel, which start.sh copies into the volume. Its modules come from bcr.bazel.build,
# each file checked against the lock file, and their archives from the hosts the registry names,
# each checked against its sum there; the Rust of rules_rust from static.rust-lang.org, by the sums
# of rules_rust, and a crate of rules_rust from static.crates.io. The files of the registry it read
# are then copied, by their sha256 in the lock file, from the cache of downloads into a registry of
# the image, which a lesson reads with no network, and so are the patches the registry gives the
# modules fetched, by their sha256 in its source.json. The version the volume is filled by is the
# sha256 of the list of the caches' files.
# step: Библиотека Rattle, проверенная заранее
RUN set -eu; \
    umask 022; \
    work="$(mktemp -d)"; \
    export HOME="$work/home"; \
    cd /opt/rattle-bazel/warm; \
    flags="--lockfile_mode=error --repository_cache=/opt/rattle-bazel/repos --disk_cache=/opt/rattle-bazel/disk --incompatible_strict_action_env --symlink_prefix=/ --sandbox_default_allow_network=false"; \
    /opt/rattle-bazel/bazel --output_user_root="$work/root" test $flags --test_output=errors ...; \
    /opt/rattle-bazel/bazel --output_user_root="$work/root" run $flags //hello | grep -qx 'hello from Rattle'; \
    /opt/rattle-bazel/bazel --output_user_root="$work/root" shutdown; \
    grep -oE '"https://bcr\.bazel\.build/[^"]+": "[0-9a-f]{64}"' MODULE.bazel.lock \
        | sed -E 's|^"https://bcr\.bazel\.build/([^"]+)": "([0-9a-f]{64})"$|\1 \2|' \
        | while read -r path sum; do \
            mkdir -p "/opt/rattle-bazel/registry/$(dirname "$path")"; \
            cp "/opt/rattle-bazel/repos/content_addressable/sha256/${sum}/file" "/opt/rattle-bazel/registry/${path}"; \
            test "$(sha256sum < "/opt/rattle-bazel/registry/${path}" | cut -d ' ' -f 1)" = "$sum"; \
        done; \
    test -f /opt/rattle-bazel/registry/bazel_registry.json; \
    for source in $(find /opt/rattle-bazel/registry/modules -name source.json); do \
        grep -oE '"[^"]+\.patch": "sha256-[A-Za-z0-9+/=]+"' "$source" \
            | sed -E 's/^"([^"]+)": "sha256-([^"]+)"$/\1 \2/' \
            | while read -r name integrity; do \
                sum="$(printf '%s' "$integrity" | base64 -d | od -An -v -tx1 | tr -d ' \n')"; \
                if [ -f "/opt/rattle-bazel/repos/content_addressable/sha256/${sum}/file" ]; then \
                    mkdir -p "$(dirname "$source")/patches"; \
                    cp "/opt/rattle-bazel/repos/content_addressable/sha256/${sum}/file" "$(dirname "$source")/patches/${name}"; \
                    test "$(sha256sum < "$(dirname "$source")/patches/${name}" | cut -d ' ' -f 1)" = "$sum"; \
                fi; \
            done; \
    done; \
    chmod -R u+w "$work"; \
    rm -rf "$work" /opt/rattle-bazel/warm; \
    (cd /opt/rattle-bazel && find repos disk -type f | sort | sha256sum | cut -d ' ' -f 1) > /opt/rattle-bazel/version; \
    du -sh /opt/rattle-bazel/repos /opt/rattle-bazel/disk /opt/rattle-bazel/registry; \
    chmod -R a+rX,go-w /opt/rattle-bazel

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; the script it starts by; Bazel's bazelrc and the script
# that runs Bazel; rattle-doc; and the manifest and the settings of the language of AnTT's grammar.
# COPY --chmod gives its mode to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
COPY --chmod=0644 settings.json config.yaml start.sh bazelrc bazel rattle-doc antt/package.json antt/language-configuration.json /etc/gradus-ide/

# The learner: the base's user coder, and its group, take the learner's uid and gid, so that the
# files of the course's workspace/ stay theirs and the uid has a name in the container. -o: a gid
# such as macOS's 20 is taken in Debian already. /cache is the folder the volume of gradus's cache is
# mounted on, the uid's, since a new volume takes the owner of that folder; /run/ide the folder of
# code-server's socket, which code-server, as the learner, makes there, the uid's too — the
# container mounts a tmpfs of the uid on it, which takes nothing of the folder below. Bazel's
# bazelrc goes where Bazel reads its system's, and its script and rattle-doc onto the PATH. AnTT's
# grammar, of the commit of Rattle, becomes an extension of code-server in its folder of
# extensions, with the manifest of that folder, which code-server cannot write on the read-only
# root. Last, no program of the image keeps a set-uid or set-gid bit.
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
    install -m 0644 /etc/gradus-ide/bazelrc /etc/bazel.bazelrc; \
    install -m 0755 /etc/gradus-ide/bazel /usr/local/bin/bazel; \
    install -m 0755 /etc/gradus-ide/rattle-doc /usr/local/bin/rattle-doc; \
    extension=/usr/lib/gradus-ide/extensions/gradus.antt-1.0.0; \
    mkdir -p "$extension/syntaxes"; \
    install -m 0644 /etc/gradus-ide/package.json /etc/gradus-ide/language-configuration.json "$extension/"; \
    install -m 0644 /opt/rattle/antt/editors/antt.tmLanguage.json "$extension/syntaxes/"; \
    printf '[{"identifier":{"id":"gradus.antt"},"version":"1.0.0","location":{"$mid":1,"path":"%s","scheme":"file"},"relativeLocation":"gradus.antt-1.0.0","metadata":{"installedTimestamp":0,"source":"vsix"}}]\n' "$extension" \
        > /usr/lib/gradus-ide/extensions/extensions.json; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# No gallery of extensions. The caches of the tools under /cache, the volume.
ENV XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
