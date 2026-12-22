# The image of the container of the compilers kit (DECISIONS.md, entries 35 and 41), wholly the
# kit's: code-server, the IDE of a lesson, with the toolchain of the subject — GCC 16, built here
# from its sources, and Clang 23 with clangd, clang-tidy and clang-format from LLVM's release, each
# with its sanitizers, both on GCC's libstdc++; LLVM 23 of the same release, its headers, its
# libraries and its programs llc, opt, lli, llvm-as and llvm-dis, a backend a lesson's compiler is
# written on; QBE, a small backend, built from its sources; Bison and Flex, generators of parsers
# and of lexers, from Debian; CMake and Ninja, which build a lesson; GoogleTest, the library of a
# lesson's tests; gdb, built from its sources; Valgrind, built from its sources; the clangd
# extension and CodeLLDB in the IDE —, built by gradus on the learner's machine, for the learner's
# uid, from this folder of the kit in the binary. Everything is pinned: the base by tag and digest,
# each download by its version and a sha256, Debian's packages by exact versions from a snapshot of
# the archive, checked by apt's signatures; `just ci-lint` checks the pins. A version is raised by
# hand, with its sums, and with the description of the environment, README.html and README.ru.html,
# which names it. docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to gcc are those of the Go kit's image, word for word, and
# those up to GCC those of the C kit's, so that BuildKit's cache and Docker's layers serve the
# images alike: GCC, the longest step, is built once for the C, C++, CPU and compilers kits. The
# step of Clang is the kit's own, which keeps LLVM's libraries of the same archive, so that the
# archive, 1.2 GB, is downloaded once; the steps after it follow the C++ kit's, word for word but
# where they say otherwise. No `# syntax=` line: no frontend of BuildKit is pulled.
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
# ld.so.conf.d. C++ too: the step is the C kit's word for word, so that both kits take it from
# BuildKit's cache alike. Executables are PIE by default, as Debian's gcc makes them. `cc`, which make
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

# What a lesson's compiler takes of Debian, from the same snapshot of its archive: Bison and Flex,
# the generators of a parser and of a lexer, with GNU m4, which they run; and zlib, zstd and
# libxml2, the libraries LLVM's own link against, which `llvm-config --system-libs` names — zstd's
# static library by its path.
# step: Bison, Flex и библиотеки LLVM
RUN set -eu; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "bison=2:3.8.2+dfsg-1+b2" \
        "flex=2.6.4-8.2+b4" \
        "zlib1g-dev=1:1.3.dfsg+really1.3.1-1+deb13u1" \
        "libzstd-dev=1.5.7+dfsg-1+deb13u1" \
        "libxml2-dev=2.12.7+dfsg+really2.9.14-2.1+deb13u3"; \
    rm -rf /var/lib/apt/lists/*; \
    bison --version | grep -q '^bison (GNU Bison) 3\.8\.2$'; \
    flex --version | grep -qxF 'flex 2.6.4'

# Clang and LLVM, from LLVM's release on GitHub by version and sha256 for each architecture, of
# which the step keeps in /opt/llvm the programs of a course of C and C++, as the C++ kit's step of
# Clang keeps them, and what a compiler is written on, the rest of the release left out:
# clang, clang++ and clang-cpp; clangd, the language server of the IDE; clang-tidy and
# clang-format; clang-scan-deps, by which CMake finds the modules a source of C++ imports;
# llvm-symbolizer, which the sanitizers of both compilers call for the lines of a report; llvm-cov
# and llvm-profdata, of coverage; Clang's own headers and runtimes, the sanitizers' among them;
# LLVM's headers, of C++ and of C, and its static libraries, of every target the release builds;
# llvm-config, which names the flags and the libraries of LLVM's components to a lesson's build; llc,
# LLVM's code generator, opt, its optimizer, lli, which runs a module of IR, and llvm-as and
# llvm-dis, which turn IR from text into bitcode and back. Each program is static but for the C
# library, and each links into /usr/local/bin. The release has no libLLVM.so, and its package of
# CMake asks for every program of the release, so a lesson links LLVM by llvm-config
# (lesson.cmake). The .tar.zst archive, the smaller, read with a window of 2 GiB, as it was
# written. Checked: a program of LLVM's IRBuilder, built by GCC above against them, writes an object
# of the machine's target, and the program it makes runs.
ARG TARGETARCH
ARG LLVM_VERSION=23.1.8
ARG LLVM_SHA256_AMD64=d14d3b1a4aa77813d489e79ea27c9dd8f9d560f6be416ece307dffaf8e3a4c0b
ARG LLVM_SHA256_ARM64=788ba56506544d98bb5a29e59ac1c80055d879faeb5b1c6c74c199a39ad68f38
# step: Clang и LLVM 23.1.8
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
    zstd --long=31 -dc "$work/llvm.tar.zst" | tar -C /opt/llvm --strip-components=1 --no-same-owner --wildcards -x \
        "$top/bin/clang-${major}" "$top/bin/clang" "$top/bin/clang++" "$top/bin/clang-cpp" \
        "$top/bin/clangd" "$top/bin/clang-tidy" "$top/bin/clang-format" "$top/bin/clang-scan-deps" \
        "$top/bin/llvm-symbolizer" "$top/bin/llvm-cov" "$top/bin/llvm-profdata" \
        "$top/bin/llvm-config" "$top/bin/llc" "$top/bin/opt" "$top/bin/lli" "$top/bin/llvm-as" "$top/bin/llvm-dis" \
        "$top/lib/clang/${major}" "$top/include/llvm" "$top/include/llvm-c" "$top/lib/libLLVM*.a"; \
    rm -rf "$work"; \
    for program in clang clang++ clang-cpp clangd clang-tidy clang-format clang-scan-deps llvm-symbolizer llvm-cov llvm-profdata \
        llvm-config llc opt lli llvm-as llvm-dis; do \
        ln -s "/opt/llvm/bin/$program" "/usr/local/bin/$program"; \
    done; \
    chmod -R a+rX,go-w /opt/llvm; \
    clang --version | grep -q "^clang version ${LLVM_VERSION} "; \
    clangd --version | grep -q "clangd version ${LLVM_VERSION} "; \
    clang-tidy --version | grep -q "LLVM version ${LLVM_VERSION}\$"; \
    clang-format --version | grep -q "clang-format version ${LLVM_VERSION} "; \
    test "$(llvm-config --version)" = "$LLVM_VERSION"; \
    test "$(llvm-config --shared-mode)" = static; \
    llc --version | grep -q "LLVM version ${LLVM_VERSION}\$"; \
    opt --version | grep -q "LLVM version ${LLVM_VERSION}\$"; \
    printf 'int main(void) { return 0; }\n' | clang -std=c23 -fsanitize=address,undefined -x c -o /tmp/clang-check -; \
    /tmp/clang-check; \
    rm /tmp/clang-check; \
    work="$(mktemp -d)"; \
    printf '%s\n' '#include <llvm/IR/IRBuilder.h>' '#include <llvm/IR/LegacyPassManager.h>' \
        '#include <llvm/IR/Module.h>' '#include <llvm/IR/Verifier.h>' '#include <llvm/MC/TargetRegistry.h>' \
        '#include <llvm/Support/FileSystem.h>' '#include <llvm/Support/TargetSelect.h>' \
        '#include <llvm/Target/TargetMachine.h>' '#include <llvm/TargetParser/Host.h>' \
        'int main() {' \
        '    llvm::InitializeNativeTarget(); llvm::InitializeNativeTargetAsmPrinter();' \
        '    llvm::LLVMContext context; llvm::Module module("check", context); llvm::IRBuilder<> builder(context);' \
        '    auto *function = llvm::Function::Create(llvm::FunctionType::get(builder.getInt32Ty(), false), llvm::Function::ExternalLinkage, "main", module);' \
        '    builder.SetInsertPoint(llvm::BasicBlock::Create(context, "entry", function));' \
        '    builder.CreateRet(builder.CreateMul(builder.getInt32(6), builder.getInt32(7)));' \
        '    if (llvm::verifyModule(module, &llvm::errs())) return 1;' \
        '    llvm::Triple triple(llvm::sys::getDefaultTargetTriple()); std::string error;' \
        '    auto *target = llvm::TargetRegistry::lookupTarget(triple, error); if (!target) return 1;' \
        '    auto *machine = target->createTargetMachine(triple, "generic", "", {}, llvm::Reloc::PIC_);' \
        '    module.setDataLayout(machine->createDataLayout()); module.setTargetTriple(triple);' \
        '    std::error_code code; llvm::raw_fd_ostream out("check.o", code, llvm::sys::fs::OF_None); if (code) return 1;' \
        '    llvm::legacy::PassManager passes;' \
        '    if (machine->addPassesToEmitFile(passes, out, nullptr, llvm::CodeGenFileType::ObjectFile)) return 1;' \
        '    passes.run(module); return 0;' \
        '}' > "$work/check.cpp"; \
    cd "$work"; \
    g++ -std=c++26 -fno-rtti $(llvm-config --cppflags) -c check.cpp -o generator.o; \
    g++ -o generator generator.o $(llvm-config --ldflags --libs core native) $(llvm-config --system-libs); \
    ./generator; \
    cc -o check check.o; \
    status=0; ./check || status=$?; \
    test "$status" = 42; \
    cd /; \
    rm -rf "$work"

# gdb, the GNU debugger, from its sources at sourceware.org by version and sha256 — the archive GNU
# signs, its signature checked once by hand when the sum was written —, built by GCC above into
# /usr/local, gdb alone of what the archive holds, with no Python, which the base does not have. It
# starts the program it debugs with no address randomization, as it does by default: the kit's
# boundary allows it, widened by aslr in kit.yaml.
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
        --with-expat --disable-sim --disable-gdbserver --disable-werror; \
    make -j"$(nproc)" all-gdb; \
    make install-strip-gdb; \
    cd /; \
    rm -rf "$work"; \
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


# Clang on GCC's libstdc++, the C++ library of both compilers: a file of Clang's settings beside
# its programs, which clang, clang++, clangd, clang-tidy and clang-scan-deps read at each start, and
# which points them to GCC 16 above — its headers, its libstdc++ and its runtime —, where with none
# Clang takes Debian's GCC 14, whose libstdc++ has no C++26. Checked: both compilers build a program
# of C++26 by `import std;`, of libstdc++'s module, and run it.
# clangd finds the command of a module's source by the folders above that source, so beside
# libstdc++'s std.cc and std.compat.cc lies a compile_commands.json of theirs, by which clangd
# builds the module std a lesson imports; it writes what it builds into .cache of that folder, an
# empty folder here, where the container mounts a tmpfs of the kit's (kit.yaml), the root being
# read-only. CLANGD_STD_CACHE is that folder, the one kit.yaml names, which the step checks, so that a
# GCC raised and the folder moving with it fail the build until kit.yaml moves too.
ARG CLANGD_STD_CACHE=/usr/local/include/c++/16.2.0/bits/.cache
# step: Clang на libstdc++ GCC 16
RUN set -eu; \
    gcc_dir="$(dirname "$(gcc -print-libgcc-file-name)")"; \
    for driver in clang clang++; do \
        printf -- '--gcc-install-dir=%s\n' "$gcc_dir" > "/opt/llvm/bin/${driver}.cfg"; \
    done; \
    chmod 0644 /opt/llvm/bin/clang.cfg /opt/llvm/bin/clang++.cfg; \
    test "$(clang++ -print-file-name=libstdc++.so)" = "$(g++ -print-file-name=libstdc++.so)"; \
    modules="$(g++ -print-file-name=libstdc++.modules.json)"; \
    std="$(realpath "$(dirname "$modules")/$(sed -n 's/.*"source-path": "\(.*\/std\.cc\)".*/\1/p' "$modules")")"; \
    bits="$(dirname "$std")"; \
    test -f "$bits/std.compat.cc"; \
    if [ "$bits/.cache" != "$CLANGD_STD_CACHE" ]; then \
        echo "clangd writes the module std into ${bits}/.cache, not ${CLANGD_STD_CACHE}: raise CLANGD_STD_CACHE and the tmpfs of kit.yaml to it." >&2; \
        exit 1; \
    fi; \
    printf '[\n%s,\n%s\n]\n' \
        "{\"directory\": \"$bits\", \"command\": \"/usr/local/bin/clang++ -std=c++26 -Wno-reserved-module-identifier --precompile $bits/std.cc\", \"file\": \"$bits/std.cc\"}" \
        "{\"directory\": \"$bits\", \"command\": \"/usr/local/bin/clang++ -std=c++26 -Wno-reserved-module-identifier --precompile $bits/std.compat.cc\", \"file\": \"$bits/std.compat.cc\"}" \
        > "$bits/compile_commands.json"; \
    chmod 0644 "$bits/compile_commands.json"; \
    mkdir -m 0755 "$bits/.cache"; \
    work="$(mktemp -d)"; \
    printf '%s\n' 'import std;' 'int main() { std::println("{}", std::ranges::max(std::vector{1, 2, 3})); }' > "$work/main.cpp"; \
    cd "$work"; \
    g++ -std=c++26 -fmodules -c "$std" -o std.o; \
    g++ -std=c++26 -fmodules -o check-gcc main.cpp std.o; \
    test "$(./check-gcc)" = 3; \
    cp "$std" std.cppm; \
    clang++ -std=c++26 -Wno-reserved-module-identifier --precompile std.cppm -o std.pcm; \
    clang++ -std=c++26 -fmodule-file=std=std.pcm -o check-clang main.cpp std.pcm; \
    test "$(./check-clang)" = 3; \
    cd /; \
    rm -rf "$work"

# CMake, which builds a lesson, its modules and `import std;` among them, from Kitware's release on
# GitHub by version and sha256 for each architecture, in /opt/cmake, of which cmake and ctest link
# into /usr/local/bin, its documentation left out; and Ninja, the generator CMake builds modules
# with, from its release on GitHub by version and sha256 for each architecture, unpacked by CMake,
# which reads a .zip, into /usr/local/bin.
ARG CMAKE_VERSION=4.5.2
ARG CMAKE_SHA256_AMD64=0a00a79ae6bf9f829d9b88a9b1a770db7a5d6fc188cc18cdec698916ec9c257a
ARG CMAKE_SHA256_ARM64=293b43e1be5c99147cdbe5eac3b217991df9da70657f45f04bf017d809faf553
ARG NINJA_VERSION=1.13.2
ARG NINJA_SHA256_AMD64=5749cbc4e668273514150a80e387a957f933c6ed3f5f11e03fb30955e2bbead6
ARG NINJA_SHA256_ARM64=fd2cacc8050a7f12a16a2e48f9e06fca5c14fc4c2bee2babb67b58be17a607fc
# step: CMake 4.5.2 и Ninja 1.13.2
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) cmake_platform=x86_64; cmake_sum="$CMAKE_SHA256_AMD64"; ninja_file=ninja-linux.zip; ninja_sum="$NINJA_SHA256_AMD64" ;; \
        arm64) cmake_platform=aarch64; cmake_sum="$CMAKE_SHA256_ARM64"; ninja_file=ninja-linux-aarch64.zip; ninja_sum="$NINJA_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/cmake.tar.gz" \
        "https://github.com/Kitware/CMake/releases/download/v${CMAKE_VERSION}/cmake-${CMAKE_VERSION}-linux-${cmake_platform}.tar.gz"; \
    echo "${cmake_sum}  ${work}/cmake.tar.gz" | sha256sum --check --strict -; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/ninja.zip" "https://github.com/ninja-build/ninja/releases/download/v${NINJA_VERSION}/${ninja_file}"; \
    echo "${ninja_sum}  ${work}/ninja.zip" | sha256sum --check --strict -; \
    mkdir /opt/cmake; \
    tar -C /opt/cmake --strip-components=1 --no-same-owner -xzf "$work/cmake.tar.gz"; \
    rm -rf /opt/cmake/doc /opt/cmake/man /opt/cmake/share/emacs /opt/cmake/share/vim /opt/cmake/share/bash-completion; \
    for program in cmake ctest; do \
        ln -s "/opt/cmake/bin/$program" "/usr/local/bin/$program"; \
    done; \
    mkdir "$work/ninja"; \
    cd "$work/ninja"; \
    cmake -E tar xf "$work/ninja.zip"; \
    install -m 0755 ninja /usr/local/bin/ninja; \
    cd /; \
    rm -rf "$work"; \
    chmod -R a+rX,go-w /opt/cmake; \
    cmake --version | grep -qxF "cmake version ${CMAKE_VERSION}"; \
    test "$(ninja --version)" = "$NINJA_VERSION"

# GoogleTest, Google's library of tests in C++, with gMock, its mocks, from its release on GitHub by
# version and sha256, built by CMake and Ninja with GCC above into /usr/local: its headers, its
# static libraries — gtest, gtest_main, gmock and gmock_main —, and its package of CMake, so that a
# lesson finds it by find_package(GTest), the same for both compilers, whose libstdc++ is one.
# Checked: a test of each compiler finds it, builds and passes.
ARG GOOGLETEST_VERSION=1.18.0
ARG GOOGLETEST_SHA256=6e3191c1455468b3fc35a417fb565c1c5071aee1b7e7f85e30cf48a98d37d8b5
# step: GoogleTest 1.18.0
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/googletest.tar.gz" \
        "https://github.com/google/googletest/releases/download/v${GOOGLETEST_VERSION}/googletest-${GOOGLETEST_VERSION}.tar.gz"; \
    echo "${GOOGLETEST_SHA256}  ${work}/googletest.tar.gz" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xzf "$work/googletest.tar.gz"; \
    cmake -S "$work/googletest-${GOOGLETEST_VERSION}" -B "$work/build" -G Ninja \
        -DCMAKE_CXX_COMPILER=g++ -DCMAKE_BUILD_TYPE=RelWithDebInfo -DCMAKE_INSTALL_PREFIX=/usr/local; \
    cmake --build "$work/build"; \
    cmake --install "$work/build" --strip; \
    mkdir "$work/check"; \
    printf '%s\n' 'cmake_minimum_required(VERSION 4.5)' 'project(check LANGUAGES CXX)' \
        'find_package(GTest REQUIRED)' 'add_executable(check check.cpp)' \
        'target_compile_features(check PRIVATE cxx_std_26)' \
        'target_link_libraries(check PRIVATE GTest::gtest_main GTest::gmock)' > "$work/check/CMakeLists.txt"; \
    printf '%s\n' '#include <gmock/gmock.h>' '#include <gtest/gtest.h>' \
        'TEST(Check, Sums) { EXPECT_DOUBLE_EQ(0.1 + 0.2, 0.3); }' \
        'TEST(Check, Matches) { const std::vector numbers{1, 2}; EXPECT_THAT(numbers, ::testing::ElementsAre(1, 2)); }' > "$work/check/check.cpp"; \
    for compiler in g++ clang++; do \
        cmake -S "$work/check" -B "$work/check-$compiler" -G Ninja -DCMAKE_CXX_COMPILER="$compiler"; \
        cmake --build "$work/check-$compiler"; \
        "$work/check-$compiler/check" > /dev/null; \
    done; \
    rm -rf "$work"; \
    grep -q "VERSION \"${GOOGLETEST_VERSION}\"" /usr/local/lib/cmake/GTest/GTestConfigVersion.cmake

# QBE, a small backend of a compiler — its intermediate language of SSA in, the assembly of amd64,
# arm64 or riscv64 out —, from its release at c9x.me by version and sha256, MIT, built by GCC above
# into /usr/local/bin/qbe: the program alone, its documentation, tests and its example minic left
# out. Checked: a function of its language becomes the machine's assembly, which cc assembles and
# links, and the program runs.
ARG QBE_VERSION=1.3
ARG QBE_SHA256=d587905d620dc5e1d2bfa7c2cc642b9b837aa89a3188c6e37b53d756cf66e320
# step: QBE 1.3
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/qbe.tar.xz" "https://c9x.me/compile/release/qbe-${QBE_VERSION}.tar.xz"; \
    echo "${QBE_SHA256}  ${work}/qbe.tar.xz" | sha256sum --check --strict -; \
    tar -C "$work" --no-same-owner -xJf "$work/qbe.tar.xz"; \
    make -C "$work/qbe-${QBE_VERSION}" -j"$(nproc)" CC=gcc; \
    install -m 0755 -s "$work/qbe-${QBE_VERSION}/qbe" /usr/local/bin/qbe; \
    printf '%s\n' 'export function w $main() {' '@start' '    %x =w mul 6, 7' '    ret %x' '}' > "$work/check.ssa"; \
    qbe -o "$work/check.s" "$work/check.ssa"; \
    cc -o "$work/check" "$work/check.s"; \
    status=0; "$work/check" || status=$?; \
    test "$status" = 42; \
    rm -rf "$work"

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

# code-server's settings and keys, copied into its user's data at each start, and clangd's, copied
# where clangd reads them; code-server's configuration file, which it reads and, read-only, does
# not write; and the script it starts by. COPY --chmod gives its mode to the folder it makes too,
# which the step of the learner gives its own.
# step: Настройки code-server
COPY --chmod=0644 settings.json keybindings.json clangd.yaml config.yaml start.sh /etc/gradus-ide/

# The kit's presets of a lesson, which a lesson's CMakePresets.json includes by their path; the file
# CMake includes at a lesson's project() by them, lesson.cmake, with the functions a lesson's
# CMakeLists.txt calls, lesson_link_llvm and lesson_add_programs; the script by which CTest runs a
# program of a lesson's tests through the lesson's compiler, program.cmake; and the script of the
# check, which `cmake -P` runs in the lesson's folder. COPY --chmod gives its mode to the folder it
# makes too, which the step of the learner gives its own.
# step: Пресеты CMake урока
COPY --chmod=0644 CMakePresets.json lesson.cmake program.cmake check.cmake /usr/local/share/compilers-lesson/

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
    chmod 0755 /etc/gradus-ide /etc/gradus-ide/start.sh /usr/local/share/compilers-lesson; \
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
