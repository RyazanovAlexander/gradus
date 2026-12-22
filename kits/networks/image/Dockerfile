# The image of the networks kit's container (DECISIONS.md, entries 35, 41 and 44), wholly the kit's:
# code-server, the IDE of a lesson, with Python, the language of the lesson's programs — pip, pytest,
# basedpyright, which checks types, and Ruff, which lints and formats; the extensions of
# basedpyright, Python, debugpy and Ruff —, the tools of a network — iproute2, tcpdump and tshark,
# ping and traceroute, nftables, dig, dnsmasq, openssl, iperf3, nmap, BIRD and the rest, Debian's
# own —, scapy, and netlab, the kit's library that makes the networks of a lesson in the user
# namespaces the kit's boundary allows, built by gradus on the learner's machine, for the learner's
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
# rest from BuildKit's cache. The steps up to the tools of a network are those of the Python kit's
# image, word for word, so that BuildKit's cache and Docker's layers serve both images. No
# `# syntax=` line: no frontend of BuildKit is pulled.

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

# scapy, which builds, sends, sniffs and reads packets in Python, as PyPI's wheel by version and
# sha256, pure Python for every architecture, installed by pip from the file with no index and no
# dependency: what it needs is Python's own.
ARG SCAPY_VERSION=2.8.0
# step: scapy 2.8.0
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/scapy-${SCAPY_VERSION}-py3-none-any.whl" \
        "https://files.pythonhosted.org/packages/b9/1e/f07107ed79e69a659f1ab65ee7894d71fc1cf15108cf475782d3979a480d/scapy-${SCAPY_VERSION}-py3-none-any.whl"; \
    echo "abf855145ee829a42b2eb28983cd6a0a52b12a31d3f861cb7be36791195ed9aa  ${work}/scapy-${SCAPY_VERSION}-py3-none-any.whl" | sha256sum --check --strict -; \
    echo "./scapy-${SCAPY_VERSION}-py3-none-any.whl --hash=sha256:abf855145ee829a42b2eb28983cd6a0a52b12a31d3f861cb7be36791195ed9aa" > "$work/wheels.txt"; \
    (cd "$work"; PIP_ROOT_USER_ACTION=ignore python -m pip install --require-hashes --no-index --only-binary :all: --no-deps --no-cache-dir \
        --no-compile --disable-pip-version-check -r wheels.txt); \
    rm -rf "$work"; \
    python -c "import scapy; assert scapy.VERSION == '${SCAPY_VERSION}', scapy.VERSION"

# The tools of a network, Debian's packages by exact versions from Debian's archive and its security
# updates as they stood at DEBIAN_SNAPSHOT, snapshot.debian.org, over HTTPS by the base's
# ca-certificates and checked by apt against Debian's keyring of the base; what they depend on comes
# from the same snapshot, so the step installs the same files at every build. iproute2's ip, tc, ss
# and bridge, and util-linux's unshare and nsenter of the base, make the networks of a lesson; ping,
# arping, tracepath, traceroute and mtr probe them; tcpdump, tshark and termshark capture and read
# their traffic; nftables, iptables and conntrack filter it and translate its addresses; dig asks a
# server of DNS, dnsmasq is one; openssl makes keys and certificates and speaks TLS, as the base's
# cURL speaks HTTP; netcat and socat join a socket to a terminal; iperf3 measures a link; nmap scans
# ports; BIRD speaks the protocols of routing; ethtool reads an interface. The set-uid bits they
# come with go in the last step: in a network of the lesson the learner's uid is root already, and
# out of it they give nothing. The system's resolver reads the hosts of /etc/hosts alone, not DNS:
# the servers of /etc/resolv.conf, which Docker writes and a network of the lesson cannot reach or
# change, would keep a program of a host that looks a name or an address up for seconds; a lesson's
# DNS is asked by dig, by its own client, or by its server's address.
ARG DEBIAN_SNAPSHOT=20261220T000000Z
# step: Сетевые инструменты Debian 13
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
        "iproute2=6.15.0-1" \
        "iputils-ping=3:20240905-3" \
        "iputils-arping=3:20240905-3" \
        "iputils-tracepath=3:20240905-3" \
        "traceroute=1:2.1.6-1" \
        "mtr-tiny=0.95-1.1+b1" \
        "tcpdump=4.99.5-2" \
        "tshark=4.4.19-0+deb13u1" \
        "termshark=2.4.0-2+b8" \
        "nftables=1.1.3-1" \
        "iptables=1.8.11-2" \
        "conntrack=1:1.4.8-2" \
        "ethtool=1:6.14.2-1" \
        "bind9-dnsutils=1:9.20.30-1~deb13u1" \
        "dnsmasq-base=2.91-1+deb13u2" \
        "openssl=3.5.10-1~deb13u1" \
        "netcat-openbsd=1.229-1" \
        "socat=1.8.0.3-1+deb13u1" \
        "iperf3=3.18-2+deb13u2" \
        "nmap=7.95+dfsg-3" \
        "bird2=2.17.6-0+deb13u1"; \
    rm -rf /var/lib/apt/lists/*; \
    sed -i 's/^hosts:.*/hosts:          files/' /etc/nsswitch.conf; \
    grep -qx 'hosts: *files' /etc/nsswitch.conf; \
    for program in ip tc ss bridge unshare nsenter ping arping tracepath traceroute mtr tcpdump tshark capinfos termshark nft iptables conntrack ethtool dig dnsmasq openssl nc socat iperf3 nmap bird birdc; do \
        command -v "$program" > /dev/null; \
    done

# netlab, the kit's library of a lesson's networks, a package of Python in Python's packages, which
# the lesson's programs and tests import; its folder takes its mode in the step of the learner.
# step: Библиотека netlab
COPY --chmod=0644 netlab/__init__.py netlab/py.typed /usr/local/lib/python3.15/site-packages/netlab/

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script it starts by. COPY --chmod gives its mode
# to the folder it makes too, which the step of the learner gives its own, as it does netlab's.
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
    chmod 0755 /cache /etc/gradus-ide /etc/gradus-ide/start.sh /usr/local/lib/python3.15/site-packages/netlab; \
    chmod 0700 /run/ide; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# What Python, pytest and Ruff write beside a lesson's files goes under /tmp, the container's own
# tmpfs, out of the lesson's folder, which keeps its sources alone: the compiled modules under one
# folder by the path of their source — those of the standard library and pytest too, which Python
# then reads from there alone: the first command of a new container compiles what it imports, about
# half a second more and 7 MB of the tmpfs, measured —; Ruff's cache, which it keys by the folder of
# the project; and
# no cache of pytest, whose last failures, kept by the names of the tests, would mix the lessons of
# a course whose tests are named alike. pip takes no index, as the container has no network; no
# gallery of extensions. The volume of /cache holds what a tool keeps by XDG.
ENV PYTHONPYCACHEPREFIX=/tmp/pycache \
    RUFF_CACHE_DIR=/tmp/ruff-cache \
    PYTEST_ADDOPTS="-p no:cacheprovider" \
    PIP_NO_INDEX=1 \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
