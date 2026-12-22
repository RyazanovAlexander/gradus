# The image of the LLM kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, with the Python kit's toolchain and extensions, and what a course
# on large language models needs from both sides — PyTorch's build for the CPU, NumPy and matplotlib
# to build and train a small model; llama.cpp's llama-server, which start.sh starts with the
# container, serving a small instruct model and a model of embeddings in GGUF by an API like
# OpenAI's on the container's loopback; the client openai with pydantic; and a small corpus of text
# —, built by gradus on the learner's machine, for the learner's uid, from this folder of the kit in
# the binary. Everything is pinned: the base by tag and digest, each download by its version and a
# sha256, Debian's package by its exact version from a snapshot; `just ci-lint` checks the pins. A
# version is raised by hand, with its sums, and with the description of the environment,
# README.html and README.ru.html, which names it. docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to Ruff's extension are those of the Python kit's image,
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

# Python, the subject's toolchain: CPython of python-build-standalone, a build that runs from any
# folder and needs of the system its C library alone, from its releases on GitHub by version and
# sha256 for each architecture, as the release's SHA256SUMS gives them; the build with no symbols of
# debugging, which a debugger of Python does not read. Unpacked into /usr/local, so that python,
# python3 and pip are on the PATH of every user. The base has no Python of its own.
ARG TARGETARCH
ARG PYTHON_VERSION=3.15.3
ARG PYTHON_RELEASE=20261215
ARG PYTHON_SHA256_AMD64=8b24d2ebd7326059c68fabc9101526523421fc54b3a56e89e77b113111677da5
ARG PYTHON_SHA256_ARM64=f3cc37a6c2bc9e6e7b1dbae6c4b831a9c40721e06030b8421d0dc1669057e46d
# step: Python 3.15.3
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) target=x86_64-unknown-linux-gnu; sum="$PYTHON_SHA256_AMD64" ;; \
        arm64) target=aarch64-unknown-linux-gnu; sum="$PYTHON_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/python.tar.gz" \
        "https://github.com/astral-sh/python-build-standalone/releases/download/${PYTHON_RELEASE}/cpython-${PYTHON_VERSION}%2B${PYTHON_RELEASE}-${target}-install_only_stripped.tar.gz"; \
    echo "${sum}  ${work}/python.tar.gz" | sha256sum --check --strict -; \
    tar -C /usr/local --strip-components=1 --no-same-owner -xzf "$work/python.tar.gz"; \
    rm -rf "$work"; \
    python --version | grep -qxF "Python ${PYTHON_VERSION}"; \
    python3 --version | grep -qxF "Python ${PYTHON_VERSION}"; \
    python -m pip --version

# pytest and what it needs, and basedpyright, the checker of types the tutor runs, as PyPI's wheels
# by version and sha256, each a wheel of pure Python for every architecture. pytest is installed by
# pip from the files, with no index and no dependency resolved over the network. basedpyright's
# wheel holds its checker in JavaScript, which it runs by Node of a package of its own; here it runs
# by the Node of code-server instead, from a folder of its own, out of Python's packages, by a
# script of two lines: the version of the language server of its extension below, so that the tutor
# and the IDE report the same.
ARG PYTEST_VERSION=9.2.0
ARG BASEDPYRIGHT_VERSION=1.40.2
# step: pytest 9.2.0 и basedpyright 1.40.2
RUN set -eu; \
    work="$(mktemp -d)"; \
    for wheel in \
        "51/39/1f5d8c8877a0fa327db959c19341d4be61660de1ab6b7391f9eb805bcd67/pytest-${PYTEST_VERSION}-py3-none-any.whl 07acdcf88ec174f907dc01af70bf52d49b014bbab03faeeade31c96b18c2e588" \
        "40/9e/2b38731e0fc536806f16490e1a12d7f0dc2a1235aa8cc07bcc75416a7daa/pluggy-1.7.0-py3-none-any.whl 7dd7b0d8832ba3cb632c306926ded123429211b83641b35dc5c41ad2d34f9bec" \
        "56/43/4ca9e49d27a1fcf6bece6f6aec0ea46bb9112489b93d4b688fb415457bdb/iniconfig-2.3.1-py3-none-any.whl 9121e2c1fdb355232495be3194c8dfe87ccc2d5dee45947b78e68f499790d7a7" \
        "ba/7b/5504f91c9c2733f693d7759e50ede5d27119d4da7e5836c46d3b5ff81d56/packaging-26.4-py3-none-any.whl 81383611a09c1bc0b08b76e0fd5829d7c6824c65b27a6aee339da133f4233ea2" \
        "71/46/17f022dd3e953bf20a04a028a21ec746d942f8d2af30fa0f124fa0e6a684/pygments-2.21.0-py3-none-any.whl 2363c69b61c4a97c838da3b130dcd6468f4848992b21a82f2a63ec34377137d9" \
        "de/53/0031b22e118264a57a3b64dfc0c8f0659b81af5bccd419ac62933013c601/basedpyright-${BASEDPYRIGHT_VERSION}-py3-none-any.whl 3a53aeb93a86675ded0e12bc27bd8476c1742356de07ad8cab67bff18110c690"; \
    do \
        path="${wheel% *}"; \
        file="$work/${path##*/}"; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
            -o "$file" "https://files.pythonhosted.org/packages/${path}"; \
        echo "${wheel#* }  ${file}" | sha256sum --check --strict -; \
        echo "./${file##*/} --hash=sha256:${wheel#* }" >> "$work/wheels.txt"; \
    done; \
    mv "$work/basedpyright-${BASEDPYRIGHT_VERSION}-py3-none-any.whl" "$work/basedpyright.zip"; \
    sed -i '/^\.\/basedpyright-/d' "$work/wheels.txt"; \
    (cd "$work"; PIP_ROOT_USER_ACTION=ignore python -m pip install --require-hashes --no-index --only-binary :all: --no-deps --no-cache-dir \
        --no-compile --disable-pip-version-check -r wheels.txt); \
    python -m zipfile -e "$work/basedpyright.zip" /usr/local/lib/basedpyright; \
    rm -rf "$work"; \
    printf '%s\n' '#!/bin/sh' \
        'exec /usr/lib/code-server/lib/node /usr/local/lib/basedpyright/basedpyright/index.js "$@"' \
        > /usr/local/bin/basedpyright; \
    chmod -R a+rX,go-w /usr/local/lib/basedpyright; \
    chmod 0755 /usr/local/bin/basedpyright; \
    python -m pytest --version | grep -qxF "pytest ${PYTEST_VERSION}"; \
    basedpyright --version | grep -qxF "basedpyright ${BASEDPYRIGHT_VERSION}"

# detachhead.basedpyright, the language server of Python in the IDE, as Open VSX's .vsix by version
# and sha256 — one file for every architecture, its server in JavaScript —, installed from the file
# into a folder of the image that is root's, read-only to the learner and, with the root read-only,
# to everyone at run time.
ARG BASEDPYRIGHT_EXTENSION_SHA256=9c87b0b992714ca2f9298cb7e98bda621612f0ee96121a8e77ee7fcccce2f351
# step: Расширение basedpyright 1.40.2
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/basedpyright.vsix" \
        "https://open-vsx.org/api/detachhead/basedpyright/${BASEDPYRIGHT_VERSION}/file/detachhead.basedpyright-${BASEDPYRIGHT_VERSION}.vsix"; \
    echo "${BASEDPYRIGHT_EXTENSION_SHA256}  ${work}/basedpyright.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/basedpyright.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/detachhead.basedpyright-${BASEDPYRIGHT_VERSION}/dist/server.js"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# ms-python.python, the Python extension — the tests of pytest in the view of testing, the
# interpreter, the files run —, ms-python.vscode-python-envs, the environments it depends on, and
# ms-python.debugpy, the debugger of a lens of a test or a profile of `launch` in code-server's
# settings, each as Open VSX's .vsix of its platform by version and sha256 for each architecture,
# which holds its native programs and debugpy and so downloads nothing at its first start. Installed
# in one command with no gallery, so that the extensions the Python extension names in its pack are
# taken from these files or not at all: Pylance, which it names first, is not on Open VSX, and
# basedpyright is the language server. debugpy traces only the program it starts, a child of the
# learner's uid, which needs no capability (DECISIONS.md, entry 35). At each start the debugpy
# extension writes the address of its debugger into a folder of its own folder, which the read-only
# root does not let it make: the folder is a link to one of the container's tmpfs, which start.sh
# makes.
ARG PYTHON_EXTENSION_VERSION=2026.14.0
ARG PYTHON_EXTENSION_SHA256_AMD64=c9ea6c59f87384b8a099b5b775e4447855bff6c9cb17d3f58c67e9d3034c6b20
ARG PYTHON_EXTENSION_SHA256_ARM64=f93bc60ed560702cbb68aa40ed8168179bf64018cdaaaeacae79ddd829eedcf3
ARG PYTHON_ENVS_VERSION=1.46.0
ARG PYTHON_ENVS_SHA256_AMD64=0f190f6bdad79ea27b108a8d93778d9b201b509f18a57695ba31b74aec74ce09
ARG PYTHON_ENVS_SHA256_ARM64=ff2b699529ba8a2b2dbcfb0c54197c4e777a99b78687595f039480085259cddd
ARG DEBUGPY_EXTENSION_VERSION=2026.6.0
ARG DEBUGPY_EXTENSION_SHA256_AMD64=c7744af4bf72978f5792624a71c80e2b622a1118574fada3a903d70ac03d5bca
ARG DEBUGPY_EXTENSION_SHA256_ARM64=4e7aa92b0459c1010ee010a79b35ecc16328b943a84589bd9e8ead3d4eb0010b
# step: Расширения Python 2026.14.0 и debugpy 2026.6.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; \
            python_sum="$PYTHON_EXTENSION_SHA256_AMD64"; envs_sum="$PYTHON_ENVS_SHA256_AMD64"; \
            debugpy_sum="$DEBUGPY_EXTENSION_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; \
            python_sum="$PYTHON_EXTENSION_SHA256_ARM64"; envs_sum="$PYTHON_ENVS_SHA256_ARM64"; \
            debugpy_sum="$DEBUGPY_EXTENSION_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    for extension in \
        "vscode-python-envs ${PYTHON_ENVS_VERSION} ${envs_sum}" \
        "python ${PYTHON_EXTENSION_VERSION} ${python_sum}" \
        "debugpy ${DEBUGPY_EXTENSION_VERSION} ${debugpy_sum}"; \
    do \
        set -- $extension; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
            -o "$work/$1.vsix" \
            "https://open-vsx.org/api/ms-python/$1/${platform}/$2/file/ms-python.$1-$2@${platform}.vsix"; \
        echo "$3  ${work}/$1.vsix" | sha256sum --check --strict -; \
    done; \
    HOME="$work/home" EXTENSIONS_GALLERY='{"serviceUrl":""}' /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/vscode-python-envs.vsix" \
        --install-extension "$work/python.vsix" \
        --install-extension "$work/debugpy.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/ms-python.vscode-python-envs-${PYTHON_ENVS_VERSION}/package.json"; \
    test -f "/usr/lib/gradus-ide/extensions/ms-python.python-${PYTHON_EXTENSION_VERSION}/package.json"; \
    test -f "/usr/lib/gradus-ide/extensions/ms-python.debugpy-${DEBUGPY_EXTENSION_VERSION}/package.json"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide; \
    ln -s /tmp/debugpy-endpoints \
        "/usr/lib/gradus-ide/extensions/ms-python.debugpy-${DEBUGPY_EXTENSION_VERSION}/.noConfigDebugAdapterEndpoints"

# charliermarsh.ruff, the Ruff extension, which lints and formats Python in the IDE, as Open VSX's
# .vsix of its platform by version and sha256 for each architecture, which holds Ruff's own program
# of RUFF_VERSION: that program is the `ruff` of the PATH too, which the tutor runs, so that the
# tutor and the IDE judge alike.
ARG RUFF_EXTENSION_VERSION=2026.100.0
ARG RUFF_EXTENSION_SHA256_AMD64=7123e2d9d0e719570d0377ee3554a433c2c1b2c55ae8984c7e7e25fc0a36040f
ARG RUFF_EXTENSION_SHA256_ARM64=f6b9120e13904074ad75471de554005887805e9b6c7aa5b4f8288a800c16e1d0
ARG RUFF_VERSION=0.17.7
# step: Расширение Ruff 2026.100.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=linux-x64; sum="$RUFF_EXTENSION_SHA256_AMD64" ;; \
        arm64) platform=linux-arm64; sum="$RUFF_EXTENSION_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/ruff.vsix" \
        "https://open-vsx.org/api/charliermarsh/ruff/${platform}/${RUFF_EXTENSION_VERSION}/file/charliermarsh.ruff-${RUFF_EXTENSION_VERSION}@${platform}.vsix"; \
    echo "${sum}  ${work}/ruff.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/ruff.vsix"; \
    rm -rf "$work"; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide; \
    ln -s "/usr/lib/gradus-ide/extensions/charliermarsh.ruff-${RUFF_EXTENSION_VERSION}/bundled/libs/bin/ruff" \
        /usr/local/bin/ruff; \
    ruff --version | grep -qxF "ruff ${RUFF_VERSION}"


# libgomp1, the runtime of OpenMP that llama.cpp's programs for the CPU are linked with and the base
# does not have, by its exact version from Debian's archive and its security updates as they stood
# at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS by the base's ca-certificates and checked by
# apt against Debian's keyring of the base, as the Go kit takes gcc. It is built from gcc-14, as the
# base's libgcc-s1 is, and must be of the same version: the step fails, saying so, where the base's
# is another, and where the install would change it.
ARG DEBIAN_SNAPSHOT=20261209T000000Z
ARG LIBGOMP_VERSION=14.2.0-19
# step: libgomp 14.2.0
RUN set -eu; \
    libgcc="$(dpkg-query -W -f '${Version}' libgcc-s1)"; \
    if [ "$libgcc" != "$LIBGOMP_VERSION" ]; then \
        echo "libgomp1 ${LIBGOMP_VERSION} is not the version of the base's libgcc-s1, ${libgcc}: raise LIBGOMP_VERSION to it, and DEBIAN_SNAPSHOT to a snapshot that holds it." >&2; \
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
        "libgomp1=${LIBGOMP_VERSION}"; \
    if [ "$(dpkg-query -W -f '${Version}' libgcc-s1)" != "$libgcc" ]; then \
        echo "the install changed the base's libgcc-s1 ${libgcc}: libgomp1 must be of its version." >&2; \
        exit 1; \
    fi; \
    rm -rf /var/lib/apt/lists/*

# llama.cpp, the runtime of the models: the archive of its build for the CPU on Ubuntu, from its
# releases on GitHub by build and sha256 for each architecture, the build the release v1.2.0 names.
# Its programs find their libraries beside them, by their RUNPATH, and need of the system its C and
# C++ libraries, OpenSSL and libgomp1, above. Unpacked into a folder of its own; llama-server, which
# serves a model by an API like OpenAI's, llama-cli, which talks to one in a terminal, and
# llama-tokenize, which shows the tokens of a text, are on the PATH. Each libggml-cpu-*.so is the
# same code built for one family of CPUs, of which llama.cpp loads the best the machine runs.
ARG LLAMA_BUILD=b13368
ARG LLAMA_VERSION=1.2.0
ARG LLAMA_SHA256_AMD64=20bc773e5520fd593df1cd7f51d9845f4b7e565296fbda940db739727358ba83
ARG LLAMA_SHA256_ARM64=d8d87879ea308f4f3e6bfcd2ed2b913e39da20d1da890958607be6aa51494580
# step: llama.cpp 1.2.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) platform=x64; sum="$LLAMA_SHA256_AMD64" ;; \
        arm64) platform=arm64; sum="$LLAMA_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/llama.tar.gz" \
        "https://github.com/ggml-org/llama.cpp/releases/download/${LLAMA_BUILD}/llama-${LLAMA_BUILD}-bin-ubuntu-${platform}.tar.gz"; \
    echo "${sum}  ${work}/llama.tar.gz" | sha256sum --check --strict -; \
    mkdir -p /usr/local/lib/llama.cpp; \
    tar -C /usr/local/lib/llama.cpp --strip-components=1 --no-same-owner -xzf "$work/llama.tar.gz"; \
    rm -rf "$work"; \
    chmod -R a+rX,go-w /usr/local/lib/llama.cpp; \
    for program in llama-server llama-cli llama-tokenize; do \
        ln -s "/usr/local/lib/llama.cpp/${program}" "/usr/local/bin/${program}"; \
    done; \
    llama-server --version 2>&1 | grep -q "^version: ${LLAMA_VERSION}.* (build ${LLAMA_BUILD#b}, "

# The models llama-server serves, in GGUF, from Hugging Face by the commit of their repository and a
# sha256, one file for every architecture: Qwen3-0.6B, a small instruct model of Qwen, which knows
# many languages and calls tools, quantized to 8 bits by Qwen itself; and nomic-embed-text-v2-moe,
# a model of embeddings of nomic-ai that knows many languages, quantized to 4 bits by nomic-ai. Both
# are under Apache-2.0. Two steps, so that one raised downloads the other again from no host.
ARG QWEN_COMMIT=23749fefcc72300e3a2ad315e1317431b06b590a
ARG QWEN_SHA256=9465e63a22add5354d9bb4b99e90117043c7124007664907259bd16d043bb031
# step: Модель Qwen3-0.6B
RUN set -eu; \
    mkdir -p /usr/local/share/llm/models; \
    file=/usr/local/share/llm/models/Qwen3-0.6B-Q8_0.gguf; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$file" "https://huggingface.co/Qwen/Qwen3-0.6B-GGUF/resolve/${QWEN_COMMIT}/Qwen3-0.6B-Q8_0.gguf"; \
    echo "${QWEN_SHA256}  ${file}" | sha256sum --check --strict -; \
    chmod 0644 "$file"

ARG NOMIC_COMMIT=ffbcf4c99e5d617dda10ec8c0e9f75754b0cbb80
ARG NOMIC_SHA256=b5fb2811647b8ef461519a68a3bf67014a84a66a130c8a2af9413ff9f06d3f22
# step: Модель nomic-embed-text-v2-moe
RUN set -eu; \
    file=/usr/local/share/llm/models/nomic-embed-text-v2-moe.Q4_K_M.gguf; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$file" "https://huggingface.co/nomic-ai/nomic-embed-text-v2-moe-GGUF/resolve/${NOMIC_COMMIT}/nomic-embed-text-v2-moe.Q4_K_M.gguf"; \
    echo "${NOMIC_SHA256}  ${file}" | sha256sum --check --strict -; \
    chmod 0644 "$file"

# The corpus a lesson trains a small model on: Tiny Shakespeare, about a megabyte of Shakespeare's
# plays, in the public domain, as the repository char-rnn keeps it, by its commit and a sha256.
ARG CORPUS_COMMIT=370cbcd448eb7daf32f21a6be560b70e0b33c4e3
ARG CORPUS_SHA256=86c4e6aa9db7c042ec79f339dcb96d42b0075e16b8fc2e86bf0ca57e2dc565ed
# step: Корпус Tiny Shakespeare
RUN set -eu; \
    mkdir -p /usr/local/share/llm/corpus; \
    file=/usr/local/share/llm/corpus/tinyshakespeare.txt; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$file" "https://raw.githubusercontent.com/karpathy/char-rnn/${CORPUS_COMMIT}/data/tinyshakespeare/input.txt"; \
    echo "${CORPUS_SHA256}  ${file}" | sha256sum --check --strict -; \
    chmod -R a+rX,go-w /usr/local/share/llm

# PyTorch, by its build for the CPU alone, from PyTorch's own index, download.pytorch.org, by version
# and sha256 for each architecture — PyPI's wheel for Linux is the build for CUDA, which needs
# gigabytes of NVIDIA's libraries —, and what it needs, as PyPI's wheels by version and sha256:
# SymPy, with mpmath, of the mathematics kit's image, filelock, typing_extensions, setuptools,
# NetworkX, Jinja with MarkupSafe, and fsspec. A wheel of pure Python is the same for every
# architecture, the rest one for each: the list marks each wheel any, amd64 or arm64, and the build
# takes those of its own. pip installs them from the files, with no index and no dependency resolved
# over the network. Last, a gradient computed. The checks write no compiled module beside the
# packages: the container reads them from /tmp alone, below.
ARG TORCH_VERSION=2.16.0
ARG TORCH_SHA256_AMD64=c04dcb9e8ec0660a8f71424c22969d3ac023a5f0e216d085aef4d4f80f139b9c
ARG TORCH_SHA256_ARM64=7be3ae781359c891b7a4c9566c0e623de8bc6d98817e67a8a0dfc2a39a7cd000
# step: PyTorch 2.16.0
RUN set -eu; \
    export PYTHONDONTWRITEBYTECODE=1; \
    case "$TARGETARCH" in \
        amd64) machine=x86_64; sum="$TORCH_SHA256_AMD64" ;; \
        arm64) machine=aarch64; sum="$TORCH_SHA256_ARM64" ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/torch-${TORCH_VERSION}+cpu-cp315-cp315-manylinux_2_28_${machine}.whl" \
        "https://download.pytorch.org/whl/cpu/torch-${TORCH_VERSION}%2Bcpu-cp315-cp315-manylinux_2_28_${machine}.whl"; \
    echo "${sum}  ${work}/torch-${TORCH_VERSION}+cpu-cp315-cp315-manylinux_2_28_${machine}.whl" | sha256sum --check --strict -; \
    echo "./torch-${TORCH_VERSION}+cpu-cp315-cp315-manylinux_2_28_${machine}.whl --hash=sha256:${sum}" > "$work/wheels.txt"; \
    for wheel in \
        "any a2/09/77d55d46fd61b4a135c444fc97158ef34a095e5681d0a6c10b75bf356191/sympy-1.14.0-py3-none-any.whl e091cc3e99d2141a0ba2847328f5479b05d94a6635cb96148ccb3f34671bd8f5" \
        "any 43/e3/7d92a15f894aa0c9c4b49b8ee9ac9850d6e63b03c9c32c0367a13ae62209/mpmath-1.3.0-py3-none-any.whl a0b2b9fe80bbcd81a6647ff13108738cfb482d481d826cc0e02f5b35e5c88d2c" \
        "any 98/67/9a25620cfe8714d1cbc824dfa137726f51c3f96907d03481d59dc4b9a826/filelock-4.7.0-py3-none-any.whl 4683ff145006a0a568ae9ebcacedab5b7c36974ff1852beb8d24eb543b68769b" \
        "any 49/d3/b8441a820a491ddfc024b0b0cf0393375b75ea13866d9c66727e54c2fc80/typing_extensions-4.16.0-py3-none-any.whl 481caa481374e813c1b176ada14e97f1f67a4539ce9cfeb3f350d78d6370c2e8" \
        "any ef/55/6dc6d6bb953bdfc52519a0059592c52b6e3b8ad51cf8256dffceb55b0610/setuptools-84.2.1-py3-none-any.whl ca140b45d5325a9478f880e351484f62fef15f336462e449ca0c03c873d589c2" \
        "any 7e/cd/fe58041e9011f307c490e3e17dd48cc516448f7c698a3f2d9d9d65d7e6a8/networkx-3.7-py3-none-any.whl e3fd2c13a7814cee3746340d8d7f8598a67f16a58bf47fb7f8793fab6efca1b0" \
        "any 62/a1/3d680cbfd5f4b8f15abc1d571870c5fc3e594bb582bc3b64ea099db13e56/jinja2-3.1.6-py3-none-any.whl 85ece4451f492d0c13c5dd7c13a64681a86afae63a5f347908daf103ce6d2f67" \
        "amd64 82/96/ef49135ce260db4ca4a12b119ed468449cd248db6b1468e2112b546d7a2e/markupsafe-3.0.4-cp315-cp315-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl 925f929d6b59a8b3f8b8c6ac363cd0af7eecc81efb3071770b3c6717c450a369" \
        "arm64 aa/85/b64fdb1f304848518742136983c24e96d967bfb59a0ea160e92736901ab0/markupsafe-3.0.4-cp315-cp315-manylinux2014_aarch64.manylinux_2_17_aarch64.manylinux_2_28_aarch64.whl 4bced6e2a6dba6a28f7dd3c6ce14df1b2dd495923f16ea484cad03decd463b2b" \
        "any 6c/c0/a98505f18594f1bce828bb159cec0fcf9860562f1a2c85913409fc8f3d9e/fsspec-2026.9.0-py3-none-any.whl 8dd6e646e99ea382bd85f97a45e6b526a442d79423a7dc673f1e2756d05fcb5f"; \
    do \
        set -- $wheel; \
        if [ "$1" != any ] && [ "$1" != "$TARGETARCH" ]; then continue; fi; \
        file="$work/${2##*/}"; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
            -o "$file" "https://files.pythonhosted.org/packages/$2"; \
        echo "$3  ${file}" | sha256sum --check --strict -; \
        echo "./${file##*/} --hash=sha256:$3" >> "$work/wheels.txt"; \
    done; \
    (cd "$work"; PIP_ROOT_USER_ACTION=ignore python -m pip install --require-hashes --no-index --only-binary :all: --no-deps --no-cache-dir \
        --no-compile --disable-pip-version-check -r wheels.txt); \
    rm -rf "$work"; \
    python -c 'import sys, torch; sys.exit(torch.__version__ != sys.argv[1] or torch.cuda.is_available())' "${TORCH_VERSION}+cpu"; \
    python -c 'import torch; x = torch.ones(2, 2, requires_grad=True); (x * x).sum().backward(); assert x.grad.eq(2).all()'

# NumPy, matplotlib, which draws a graph into a file, with what it needs, those of the mathematics
# kit's image; and openai, the client of an API like OpenAI's, which llama-server serves, with
# pydantic, which gives an answer the shape of a class, and what they need: as PyPI's wheels by
# version and sha256, marked any, amd64 or arm64, as above. Last, pip checks that what every package
# needs is installed, and a graph is drawn and saved, as a lesson draws one, with no compiled
# module written, as above.
ARG NUMPY_VERSION=2.5.5
ARG MATPLOTLIB_VERSION=3.11.2
ARG OPENAI_VERSION=3.74.1
ARG PYDANTIC_VERSION=2.14.4
# step: NumPy 2.5.5, matplotlib 3.11.2, openai 3.74.1 и pydantic 2.14.4
RUN set -eu; \
    export PYTHONDONTWRITEBYTECODE=1; \
    case "$TARGETARCH" in \
        amd64|arm64) ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    for wheel in \
        "amd64 d0/ce/ef0ca1a7dbf657a68ec52ce150cc477a7cdd8d09c7ef77662cdecbca39e4/numpy-${NUMPY_VERSION}-cp315-cp315-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl 9c3e1ac3cd5d3329f4d38709ff4c21f0621bbe8779c094d6de8ec8347246fcdc" \
        "arm64 08/64/c39a7b41df0d433ff37fd4fdd6e32b3fa3b51a82110bbcd386d0e37f5da6/numpy-${NUMPY_VERSION}-cp315-cp315-manylinux_2_27_aarch64.manylinux_2_28_aarch64.whl a207eb88a18e30add597c366c1db7e79f48fc94084b8e7dbd0eefb95a645db12" \
        "amd64 a1/97/d7e90225ac145046787a2ee0fa4cdc7e4d5cb6772ea232130b10f8a4095a/matplotlib-${MATPLOTLIB_VERSION}-cp315-cp315-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl cc82dde2a0d3e3ad472edce04897ad7146b8d8bfd1df8a32992eebb81af18fdc" \
        "arm64 1e/a0/6aa72c7cd7cf4dfac652744d7a3310007cec3ce8e5ab9be607bec7096471/matplotlib-${MATPLOTLIB_VERSION}-cp315-cp315-manylinux_2_26_aarch64.manylinux_2_28_aarch64.whl 399fef672f7046ef7d6a57572b2a6f9845f3f5afcff04e7b2df7a363a9f42190" \
        "amd64 ae/94/39660e8dc309f96bf7971eb4ec5659f272f84e42b34c9990a96ecce8442c/contourpy-1.4.0-cp315-cp315-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl 018227e134b73090b06f911e773a526c77c9af426be29065500ce096a5accd4c" \
        "arm64 f0/90/957549e3b03c407c670e3e191db63f4aef60dab6605bc967af3a806b543e/contourpy-1.4.0-cp315-cp315-manylinux_2_26_aarch64.manylinux_2_28_aarch64.whl 5545ff38229c15d11d822fc6f7415b932da9f4975f53e305b7b96ebfb01f889c" \
        "amd64 89/b1/ba7b9c0164ce1cf62bf2872db63b8483289cf0f3110d6f9390eb09e409ed/kiwisolver-1.5.1-cp315-cp315-manylinux2014_x86_64.manylinux_2_17_x86_64.whl ca7f6fe0f37ca978a1e5eb7a3a68e6413f417e78e838324947ffd420202b198b" \
        "arm64 13/dc/34da54efb4976616d45c20aae32d70e89d6e7395ed908029154d1609ef22/kiwisolver-1.5.1-cp315-cp315-manylinux_2_24_aarch64.manylinux_2_28_aarch64.whl 5b973887ff782cfd6b67c9904ad8ca542e0bc5e4961503408b423b5a688b4d38" \
        "amd64 85/11/e46fa0bcc0fc117f1eacc206b3d51f04d583fab328b4b740672d0438d83f/pillow-13.0.0-cp315-cp315-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl 8f36aa77f74b14a2103622b196402c71330e4e7cf4122ee45c854e9a01e0eecf" \
        "arm64 1e/d0/c0ff25bb0427ec70f32aac995453321fc3c4494a46c7292ff02d9d260b04/pillow-13.0.0-cp315-cp315-manylinux_2_27_aarch64.manylinux_2_28_aarch64.whl 4f8db54177035a2b5f717f94475b74907e12a96dc74f6d487f3966b0a4694071" \
        "any 43/ef/3575cacafe63d7d78b639e815bb3637cd0a66c6365efc5aed636a92cdb12/fonttools-4.69.1-py3-none-any.whl 20e9dfac71694d9eeae48bb53c877bdf43b914794d69a769940728a1929cc835" \
        "any e7/05/c19819d5e3d95294a6f5947fb9b9629efb316b96de511b418c53d245aae6/cycler-0.12.1-py3-none-any.whl 85cef7cff222d8644161529808465972e51340599459b8ac3ccbac5a854e0d30" \
        "any ec/8b/ce4d6756098c77d74e9a6d7c9c3f705d72c66f9e05f4af7a0305c6a2dbb3/pyparsing-3.3.4-py3-none-any.whl 908d480b884e4c8418067f47abf4c4a90ac920b2b4e9436d6ca18080337b2dac" \
        "any 2f/a9/52b89563d154433d79b51ed1eb4842bf7334cb2696891a7fe135618853d7/python_dateutil-4.0.0-py3-none-any.whl a5e246f79eb80475e691bf93862cead98decd8a498cf53ba0516fcdc0f50dc1c" \
        "any 0a/66/9a06c2227fedfd4919f0eaaa8b94377d9730882a7e4f95823c9a331ab5e1/tzdata-2026.6-py2.py3-none-any.whl 0a10eec6e13ef16b627fabed9a5f2ba61a62b1c67f327305f4e7e412a70b4aec" \
        "any b3/a5/1769fc64d784b4678f0d7b385aad5fd2789edcfa3cd4423bdfb2ee64c579/openai-${OPENAI_VERSION}-py3-none-any.whl 9ec74ea45877387c6eb84c18eeedf2b7ca1327cd164d1a3abe1cb0d36cd28c6a" \
        "any a9/16/7757fb84c819accc7d7e9af5291b261e4abb8627ee040f99e7d35ef2457a/anyio-4.16.0-py3-none-any.whl c66ae634e0b8228396b801741beb3294326d4b6102f7bba4041c0dfb58c29026" \
        "any ec/bc/be583006efe6a5bd50d64d3bbbea90d2bd42a5541868eda4d13359e17d18/httpx2-2.18.1-py3-none-any.whl 72412b3d2491b60287ed0d261b197e3b1b884212a2054925cc486a8f3d878372" \
        "any 3a/99/f09b0debe5548a1c72bda118309d664b281d463670d7afc54094e21784ab/httpcore2-2.18.1-py3-none-any.whl 7efa2a2bb6ee1c499859276252e65083b7ac434f9781a96c9a6d7178b9eec252" \
        "any 04/4b/29cac41a4d98d144bf5f6d33995617b185d14b22401f75ca86f384e87ff1/h11-0.16.0-py3-none-any.whl 63cf8bbe7522de3bf65932fda1d9c2772064ffb3dae62d55932da54b31cb6c86" \
        "any 30/a7/caf58945e4b58d65a2e1600a58874c054186ed409c4ea39de423a0862dcb/idna-3.22-py3-none-any.whl 31a31af1332d71003834bba75d6ace36b5c68932a27e803d745d3fb0e78988e4" \
        "any 51/e9/3a7820be2bb0fe53b6bc9c3be26d3d1158004e4c3ab953aa6840b955b1e9/truststore-0.10.5-py3-none-any.whl 9aaaedaefaf06d8b206278cf8b5012bc897f485a874503501e12d776df78951c" \
        "amd64 d2/b2/33c6b77b5466f571c5bbacbba3c28ea5b50fba97c5b21ba193ea3aaf71ba/jiter-0.21.0-cp315-cp315-manylinux2014_x86_64.manylinux_2_17_x86_64.whl 25c2c7644a515cdf9a26ecdc58210bec485110cc4d4c2d26b48d1d66f481210b" \
        "arm64 99/ba/9d6932f2d54bc235a5a614e3372043ae23091eaa8fbc1446f1a1142c3070/jiter-0.21.0-cp315-cp315-manylinux2014_aarch64.manylinux_2_17_aarch64.whl 19034fa171be07db95bbba66deeecd9342c3696a1a497539107999a28e171a94" \
        "any 8a/8c/824a686c4ba815ddb0722f9e66272088bccd4e1ae1d2f7015375e4a4fc7f/pydantic-${PYDANTIC_VERSION}-py3-none-any.whl 653a2ad9f6d8858529c77c72717d0ea991d6c6837fe683246b2f4b2bbfc3fadc" \
        "amd64 e9/8f/a8f56878763b6fdeca69b73d9b4c44aa4526bfa6a386da21792ed0b766ce/pydantic_core-2.50.5-cp315-cp315-manylinux2014_x86_64.manylinux_2_17_x86_64.whl 0d6e614776c8c99495dcfc6ce8f826277fb4388a5e5cbee23c199cbe39e6dcb3" \
        "arm64 91/3f/8d12c17b4a55097c164759b38136bbd2abe3f2668f0d908fd3d0d4a7e0fd/pydantic_core-2.50.5-cp315-cp315-manylinux2014_aarch64.manylinux_2_17_aarch64.whl 568e928322f0b6b94671fc1a4dbc867627af74695b0c060ac6d4f25b6a7425d8" \
        "any 99/91/8acff4f5e50511b911bbccb72b8628a49c68ce14148cd9f6431094859a90/annotated_types-0.8.0-py3-none-any.whl f072f4d804ea359e4eaf198b1af7a8b0943881a87f31bb764f8bf219bb9419e0" \
        "any de/0c/ea2544850a7c135e15033a5c7a8e7211136184b7ae63e2239d557c2b3019/typing_inspection-0.4.5-py3-none-any.whl bc210535442b39e1bf2805e0c7a17dfd6a4ace760c84c7f7d16245d23a6b1c39" \
        "any e9/44/75a9c9421471a6c4805dbf2356f7c181a29c1879239abab1ea2cc8f38b40/sniffio-1.3.1-py3-none-any.whl 2f6da418d1f1e0fddd844478f41680e794e6051915791a034ff65e5f100525a2"; \
    do \
        set -- $wheel; \
        if [ "$1" != any ] && [ "$1" != "$TARGETARCH" ]; then continue; fi; \
        file="$work/${2##*/}"; \
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
            -o "$file" "https://files.pythonhosted.org/packages/$2"; \
        echo "$3  ${file}" | sha256sum --check --strict -; \
        echo "./${file##*/} --hash=sha256:$3" >> "$work/wheels.txt"; \
    done; \
    (cd "$work"; PIP_ROOT_USER_ACTION=ignore python -m pip install --require-hashes --no-index --only-binary :all: --no-deps --no-cache-dir \
        --no-compile --disable-pip-version-check -r wheels.txt); \
    python -m pip check; \
    python -c 'import sys, numpy, matplotlib, openai, pydantic; sys.exit([numpy.__version__, matplotlib.__version__, openai.__version__, pydantic.__version__] != sys.argv[1:])' \
        "$NUMPY_VERSION" "$MATPLOTLIB_VERSION" "$OPENAI_VERSION" "$PYDANTIC_VERSION"; \
    MPLCONFIGDIR="$work/matplotlib" MPLBACKEND=Agg python -c 'import sys, matplotlib.pyplot as plt; plt.plot([0, 1], [0, 1]); plt.savefig(sys.argv[1])' "$work/graph.svg"; \
    grep -q '<svg' "$work/graph.svg"; \
    rm -rf "$work"

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script the container starts by. COPY --chmod
# gives its mode to the folder it makes too, which the next step gives its own.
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

# What Python, pytest, Ruff, matplotlib and PyTorch write beside a lesson's files goes under /tmp,
# the container's own tmpfs, out of the lesson's folder, which keeps its sources and the graphs it
# draws: the compiled modules under one folder by the path of their source — the first import of
# PyTorch and NumPy in a new container compiles them, 2.2 seconds where a later one takes 0.9, and
# 34 MB of the tmpfs, measured —; Ruff's cache;
# matplotlib's configuration and its cache of fonts; and no cache of pytest, whose last failures,
# kept by the names of the tests, would mix the lessons of a course whose tests are named alike.
# matplotlib draws into files, by Agg, with no window to show. OPENAI_BASE_URL is the address of the
# instruct model's llama-server, which the client openai takes by default; that of the embeddings is
# in LLM_EMBEDDINGS_URL; the models and the corpus lie under LLM_HOME. pip takes no index, as the
# container has no network; no gallery of extensions. The volume of /cache holds what a tool keeps
# by XDG.
ENV PYTHONPYCACHEPREFIX=/tmp/pycache \
    RUFF_CACHE_DIR=/tmp/ruff-cache \
    MPLCONFIGDIR=/tmp/matplotlib \
    MPLBACKEND=Agg \
    PYTEST_ADDOPTS="-p no:cacheprovider" \
    OPENAI_BASE_URL=http://127.0.0.1:8080/v1 \
    LLM_EMBEDDINGS_URL=http://127.0.0.1:8081/v1 \
    LLM_HOME=/usr/local/share/llm \
    PIP_NO_INDEX=1 \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
