# The image of the C kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, with the toolchain of the subject — GCC 16, built here from its
# sources, and Clang 23 with clangd, clang-tidy and clang-format from LLVM's release, each with its
# sanitizers; GNU make, which builds a lesson; Unity, the library of a lesson's tests; gdb, built
# from its sources; Valgrind, built from its sources; the clangd extension and CodeLLDB in the IDE —,
# built by gradus on the learner's machine, for the learner's uid, from this folder of the kit in the
# binary. Everything is pinned: the base by tag and digest, each download by its version and a
# sha256, Debian's packages by exact versions from a snapshot of the archive, checked by apt's
# signatures; `just ci-lint` checks the pins. A version is raised by hand, with its sums, and with
# the description of the environment, README.html and README.ru.html, which names it.
# docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to gcc are those of the Go kit's image, word for word, and
# those up to Valgrind are meant to be the C++ kit's too, so that BuildKit's cache and Docker's
# layers serve the images alike: GCC, the longest step, is built once for both. No `# syntax=` line:
# no frontend of BuildKit is pulled.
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

# Debian's gcc and libc6-dev, which build GCC below, and glibc's headers, which every program of the
# image builds against, by exact versions from Debian's archive and its security updates as they
# stood at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS by the base's ca-certificates and
# checked by apt against Debian's keyring of the base. The snapshot is the first that holds the
# base's libc6, and libc6-dev must be of the same version: the step fails, saying so, where the
# base's libc6 is another, and where the install would change it. The step's name gives both
# versions as Debian's, without their epoch and revision.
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

# What the builds below need of Debian, from the same snapshot of its archive: g++, which builds GCC
# and gdb; GNU make, which builds them and a lesson, 4.4.1, GNU's latest; GMP, MPFR and MPC, which
# GCC's compilers and gdb link against; Expat and ncurses, gdb's XML and its text interface; xz,
# zstd and bzip2, which unpack the archives below; and the symbols of glibc, of the base's version,
# in /usr/lib/debug, without which Valgrind cannot start: it finds functions of the dynamic loader by
# them, which Debian ships stripped.
# step: Пакеты Debian для сборки
RUN set -eu; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "libc6-dbg=${LIBC6_DEV_VERSION}" \
        "g++=4:14.2.0-1" \
        "make=4.4.1-2" \
        "libgmp-dev=2:6.3.0+dfsg-3" \
        "libmpfr-dev=4.2.2-1" \
        "libmpc-dev=1.3.1-1+b3" \
        "libexpat1-dev=2.9.0-1~deb13u1" \
        "libncurses-dev=6.5+20250216-2" \
        "xz-utils=5.8.1-1+deb13u2" \
        "zstd=1.5.7+dfsg-1+deb13u1" \
        "bzip2=1.0.8-6"; \
    rm -rf /var/lib/apt/lists/*; \
    for program in g++ make xz zstd bzip2; do \
        command -v "$program" > /dev/null; \
    done

# GCC, the GNU compilers of C and C++, from its sources at sourceware.org by version and sha256 —
# the archive GNU signs, its signature checked once by hand when the sum was written —, built by
# Debian's gcc in one stage, with no bootstrap, into /usr/local, ahead of Debian's gcc in PATH: its
# drivers, its sanitizers' runtimes and its own libraries, which the loader finds by a file of
# ld.so.conf.d. C++ too, so that the C++ kit, whose step this is word for word, takes it from
# BuildKit's cache. Executables are PIE by default, as Debian's gcc makes them. `cc`, which make
# calls by default, is this gcc. What the step writes stays in one folder, removed in the same step.
ARG GCC_SOURCE_VERSION=16.2.0
ARG GCC_SOURCE_SHA256=e6738e29597f733270731aa90600f37ffdc045079dfc27ec7e8192cc81085c3e
# step: GCC 16.2.0
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/gcc.tar.xz" "https://sourceware.org/pub/gcc/releases/gcc-${GCC_SOURCE_VERSION}/gcc-${GCC_SOURCE_VERSION}.tar.xz"; \
    echo "${GCC_SOURCE_SHA256}  ${work}/gcc.tar.xz" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xJf "$work/gcc.tar.xz"; \
    mkdir "$work/build"; \
    cd "$work/build"; \
    "$work/gcc-${GCC_SOURCE_VERSION}/configure" --prefix=/usr/local \
        --enable-languages=c,c++ --disable-multilib --disable-bootstrap --disable-nls \
        --enable-default-pie --enable-checking=release; \
    make -j"$(nproc)"; \
    make install-strip; \
    cd /; \
    rm -rf "$work"; \
    dirname "$(/usr/local/bin/gcc -print-file-name=libasan.so)" > /etc/ld.so.conf.d/gcc.conf; \
    ldconfig; \
    ln -s gcc /usr/local/bin/cc; \
    hash -r; \
    gcc --version | grep -q " ${GCC_SOURCE_VERSION}\$"; \
    g++ --version | grep -q " ${GCC_SOURCE_VERSION}\$"; \
    cc --version | grep -q " ${GCC_SOURCE_VERSION}\$"; \
    printf 'int main(void) { return 0; }\n' | gcc -std=c23 -fsanitize=address,undefined -x c -o /tmp/gcc-check -; \
    /tmp/gcc-check; \
    rm /tmp/gcc-check

# Clang, from LLVM's release on GitHub by version and sha256 for each architecture, of which the step
# keeps the programs of a course of C and C++ in /opt/llvm, the rest of the release left out:
# clang, clang++ and clang-cpp; clangd, the language server of the IDE; clang-tidy and
# clang-format; llvm-symbolizer, which the sanitizers of both compilers call for the lines of a
# report; llvm-cov and llvm-profdata, of coverage; and Clang's own headers and runtimes, the
# sanitizers' among them. Each is static but for the C library, and each links into /usr/local/bin.
# The .tar.zst archive, the smaller, read with a window of 2 GiB, as it was written.
ARG TARGETARCH
ARG LLVM_VERSION=23.1.8
ARG LLVM_SHA256_AMD64=d14d3b1a4aa77813d489e79ea27c9dd8f9d560f6be416ece307dffaf8e3a4c0b
ARG LLVM_SHA256_ARM64=788ba56506544d98bb5a29e59ac1c80055d879faeb5b1c6c74c199a39ad68f38
# step: Clang 23.1.8
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=X64; sum="$LLVM_SHA256_AMD64" ;; \
        arm64) platform=ARM64; sum="$LLVM_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/llvm.tar.zst" \
        "https://github.com/llvm/llvm-project/releases/download/llvmorg-${LLVM_VERSION}/LLVM-${LLVM_VERSION}-Linux-${platform}.tar.zst"; \
    echo "${sum}  ${work}/llvm.tar.zst" | sha256sum --check --strict -; \
    major="${LLVM_VERSION%%.*}"; \
    top="LLVM-${LLVM_VERSION}-Linux-${platform}"; \
    mkdir /opt/llvm; \
    zstd --long=31 -dc "$work/llvm.tar.zst" | tar -C /opt/llvm --strip-components=1 --no-same-owner -x \
        "$top/bin/clang-${major}" "$top/bin/clang" "$top/bin/clang++" "$top/bin/clang-cpp" \
        "$top/bin/clangd" "$top/bin/clang-tidy" "$top/bin/clang-format" \
        "$top/bin/llvm-symbolizer" "$top/bin/llvm-cov" "$top/bin/llvm-profdata" \
        "$top/lib/clang/${major}"; \
    rm -rf "$work"; \
    for program in clang clang++ clang-cpp clangd clang-tidy clang-format llvm-symbolizer llvm-cov llvm-profdata; do \
        ln -s "/opt/llvm/bin/$program" "/usr/local/bin/$program"; \
    done; \
    chmod -R a+rX,go-w /opt/llvm; \
    clang --version | grep -q "^clang version ${LLVM_VERSION} "; \
    clangd --version | grep -q "clangd version ${LLVM_VERSION} "; \
    clang-tidy --version | grep -q "LLVM version ${LLVM_VERSION}\$"; \
    clang-format --version | grep -q "clang-format version ${LLVM_VERSION} "; \
    printf 'int main(void) { return 0; }\n' | clang -std=c23 -fsanitize=address,undefined -x c -o /tmp/clang-check -; \
    /tmp/clang-check; \
    rm /tmp/clang-check

# gdb, the GNU debugger, from its sources at sourceware.org by version and sha256 — the archive GNU
# signs, its signature checked once by hand when the sum was written —, built by GCC above into
# /usr/local, gdb alone of what the archive holds, with no Python, which the base does not have. Its
# file of commands for every user turns off the step that would start a program with no address
# randomization: the boundary's seccomp refuses it, and gdb would warn of it at each start.
ARG GDB_VERSION=17.2
ARG GDB_SHA256=1c036c0d72e4b3d1fb5c94c88632add6f9d76f4d7c4d2ea793c12a9f19a3228c
# step: gdb 17.2
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/gdb.tar.xz" "https://sourceware.org/pub/gdb/releases/gdb-${GDB_VERSION}.tar.xz"; \
    echo "${GDB_SHA256}  ${work}/gdb.tar.xz" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xJf "$work/gdb.tar.xz"; \
    mkdir "$work/build"; \
    cd "$work/build"; \
    "$work/gdb-${GDB_VERSION}/configure" --prefix=/usr/local --disable-nls --without-python \
        --with-expat --disable-sim --disable-gdbserver --disable-werror \
        --with-system-gdbinit=/etc/gdb/gdbinit; \
    make -j"$(nproc)" all-gdb; \
    make install-strip-gdb; \
    cd /; \
    rm -rf "$work"; \
    mkdir -p /etc/gdb; \
    printf '%s\n' 'set disable-randomization off' > /etc/gdb/gdbinit; \
    gdb --version | grep -q "^GNU gdb (GDB) ${GDB_VERSION}\$"

# Valgrind, from its sources at sourceware.org by version and sha256, built into /usr/local:
# Memcheck, which finds leaks and reads of memory never written, and Helgrind and DRD, which find a
# data race between threads where no lock orders them.
ARG VALGRIND_VERSION=3.27.1
ARG VALGRIND_SHA256=5d589152eb8071c02feab8ce6ab719e431a1fbc3e2b1700f5432632a8b9264dc
# step: Valgrind 3.27.1
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/valgrind.tar.bz2" "https://sourceware.org/pub/valgrind/valgrind-${VALGRIND_VERSION}.tar.bz2"; \
    echo "${VALGRIND_SHA256}  ${work}/valgrind.tar.bz2" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xjf "$work/valgrind.tar.bz2"; \
    cd "$work/valgrind-${VALGRIND_VERSION}"; \
    ./configure --prefix=/usr/local; \
    make -j"$(nproc)"; \
    make install; \
    cd /; \
    rm -rf "$work" /usr/local/share/doc/valgrind; \
    valgrind --version | grep -qxF "valgrind-${VALGRIND_VERSION}"

# Unity, ThrowTheSwitch's library of tests in C, from its release on GitHub by version and sha256:
# its headers in /usr/local/include, so that a test includes <unity.h>, and the library built by GCC
# above as /usr/local/lib/libunity.a, which a test links by -lunity, the same for both compilers.
# Double precision is on, in the library and in the header a test reads, so that a test may compare
# doubles: unity.c reads its own headers beside it, so the flag turns it on there.
ARG UNITY_VERSION=2.7.0
ARG UNITY_SHA256=e84eb301ca7967831e68b1728f911e87fa2d345d8ddb64f897bc2f2ee24a321c
# step: Unity 2.7.0
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/unity.tar.gz" "https://github.com/ThrowTheSwitch/Unity/archive/refs/tags/v${UNITY_VERSION}.tar.gz"; \
    echo "${UNITY_SHA256}  ${work}/unity.tar.gz" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xzf "$work/unity.tar.gz"; \
    src="$work/Unity-${UNITY_VERSION}/src"; \
    install -m 0644 "$src/unity.h" /usr/local/include/unity.h; \
    { printf '%s\n' '#ifndef UNITY_INCLUDE_DOUBLE' '#define UNITY_INCLUDE_DOUBLE' '#endif'; cat "$src/unity_internals.h"; } \
        > /usr/local/include/unity_internals.h; \
    chmod 0644 /usr/local/include/unity_internals.h; \
    gcc -std=c23 -O2 -g -DUNITY_INCLUDE_DOUBLE -c "$src/unity.c" -o "$work/unity.o"; \
    ar rcs /usr/local/lib/libunity.a "$work/unity.o"; \
    printf '%s\n' '#include <unity.h>' 'void setUp(void) {}' 'void tearDown(void) {}' \
        'static void test_doubles(void) { TEST_ASSERT_EQUAL_DOUBLE(0.3, 0.1 + 0.2); }' \
        'int main(void) { UNITY_BEGIN(); RUN_TEST(test_doubles); return UNITY_END(); }' \
        > "$work/check.c"; \
    for compiler in gcc clang; do \
        "$compiler" -std=c23 -o "$work/check" "$work/check.c" -lunity; \
        "$work/check" > /dev/null; \
    done; \
    rm -rf "$work"; \
    grep -q "UNITY_VERSION_MAJOR *${UNITY_VERSION%%.*}\$" /usr/local/include/unity.h

# llvm-vs-code-extensions.vscode-clangd, the clangd extension, as Open VSX's .vsix by version and
# sha256, one file for every architecture, which runs the clangd above; and vadimcn.vscode-lldb,
# CodeLLDB, the debugger of the IDE, the .vsix of its platform from its releases on GitHub, by
# version and sha256 for each architecture, which holds its own LLDB and Python and so downloads
# nothing at its first start. LLDB traces only the program it starts, a child of the learner's uid,
# which needs no capability (DECISIONS.md, entry 35). Both installed from the files into a folder of
# the image that is root's, read-only to the learner and, with the root read-only, to everyone at
# run time.
ARG CLANGD_EXTENSION_VERSION=0.6.0
ARG CLANGD_EXTENSION_SHA256=32030694fa6c0ef438f4e4219f84677cd32f603c7faa4c71a283efc1f5b51751
ARG CODELLDB_VERSION=1.12.3
ARG CODELLDB_SHA256_AMD64=1cd7f386598022b51a5b93b9ffa23e812b23f519cfe1833384ec4bef4bfd1be1
ARG CODELLDB_SHA256_ARM64=0887f67d440554617894266f80706b700907c36b95e6e49d23b95a0e05318101
# step: Расширения clangd 0.6.0 и CodeLLDB 1.12.3
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$CODELLDB_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$CODELLDB_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/clangd.vsix" \
        "https://open-vsx.org/api/llvm-vs-code-extensions/vscode-clangd/${CLANGD_EXTENSION_VERSION}/file/llvm-vs-code-extensions.vscode-clangd-${CLANGD_EXTENSION_VERSION}.vsix"; \
    echo "${CLANGD_EXTENSION_SHA256}  ${work}/clangd.vsix" | sha256sum --check --strict -; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/codelldb.vsix" \
        "https://github.com/vadimcn/codelldb/releases/download/v${CODELLDB_VERSION}/codelldb-${platform}.vsix"; \
    echo "${sum}  ${work}/codelldb.vsix" | sha256sum --check --strict -; \
    for extension in clangd codelldb; do \
        HOME="$work/home" /usr/lib/code-server/bin/code-server \
            --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
            --install-extension "$work/$extension.vsix"; \
    done; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/llvm-vs-code-extensions.vscode-clangd-${CLANGD_EXTENSION_VERSION}/package.json"; \
    test -f "/usr/lib/gradus-ide/extensions/vadimcn.vscode-lldb-${CODELLDB_VERSION}/platform.ok"; \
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

# No gallery of extensions, as the container has no network.
ENV EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
