# The image of the mathematics kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, whose own Markdown draws the formulas of a solution by KaTeX,
# with the tools of computation — Python with pip, SymPy, NumPy, matplotlib and pytest —, built by
# gradus on the learner's machine, for the learner's uid, from this folder of the kit in the binary.
# Everything is pinned: the base by tag and digest, each download by its version and a sha256;
# `just ci-lint` checks the pins. A version is raised by hand, with its sums, and with the
# description of the environment, README.html and README.ru.html, which names it.
# docs/QUALITY.md, "Versions".
#
# One stage, so that BuildKit numbers its steps [k/N] in one run. Each step BuildKit numbers — FROM,
# RUN, COPY — has a `# step: <name>` above it, the name the screen gives the step while the image
# builds; kit.yaml names in English those named here in Russian.
# The steps that change least and download most come first, and the build arguments of the
# learner's uid last, so that a new uid, or a step that failed, builds again from there with the
# rest from BuildKit's cache. The steps up to Python are those of the Python kit's image, word for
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

# The tools of computation, as PyPI's wheels by version and sha256: SymPy, which computes in
# symbols, with mpmath, of the version SymPy allows; NumPy; matplotlib, which draws a graph into a
# file, with what it needs; and pytest with what it needs, those of the Python kit's image. A wheel
# of pure Python is the same for every architecture, the rest one for each: the list marks each
# wheel any, amd64 or arm64, and the build takes those of its own. pip installs them from the files,
# with no index and no dependency resolved over the network. Last, a graph drawn and saved, as a
# lesson draws one.
ARG PYTEST_VERSION=9.2.0
ARG SYMPY_VERSION=1.14.0
ARG NUMPY_VERSION=2.5.5
ARG MATPLOTLIB_VERSION=3.11.2
# step: SymPy 1.14.0, NumPy 2.5.5, matplotlib 3.11.2 и pytest 9.2.0
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64|arm64) ;; \
        *) echo "the image is built for amd64 and arm64, not ${TARGETARCH}." >&2; exit 1 ;; \
    esac; \
    work="$(mktemp -d)"; \
    for wheel in \
        "any a2/09/77d55d46fd61b4a135c444fc97158ef34a095e5681d0a6c10b75bf356191/sympy-${SYMPY_VERSION}-py3-none-any.whl e091cc3e99d2141a0ba2847328f5479b05d94a6635cb96148ccb3f34671bd8f5" \
        "any 43/e3/7d92a15f894aa0c9c4b49b8ee9ac9850d6e63b03c9c32c0367a13ae62209/mpmath-1.3.0-py3-none-any.whl a0b2b9fe80bbcd81a6647ff13108738cfb482d481d826cc0e02f5b35e5c88d2c" \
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
        "any 51/39/1f5d8c8877a0fa327db959c19341d4be61660de1ab6b7391f9eb805bcd67/pytest-${PYTEST_VERSION}-py3-none-any.whl 07acdcf88ec174f907dc01af70bf52d49b014bbab03faeeade31c96b18c2e588" \
        "any 40/9e/2b38731e0fc536806f16490e1a12d7f0dc2a1235aa8cc07bcc75416a7daa/pluggy-1.7.0-py3-none-any.whl 7dd7b0d8832ba3cb632c306926ded123429211b83641b35dc5c41ad2d34f9bec" \
        "any 56/43/4ca9e49d27a1fcf6bece6f6aec0ea46bb9112489b93d4b688fb415457bdb/iniconfig-2.3.1-py3-none-any.whl 9121e2c1fdb355232495be3194c8dfe87ccc2d5dee45947b78e68f499790d7a7" \
        "any ba/7b/5504f91c9c2733f693d7759e50ede5d27119d4da7e5836c46d3b5ff81d56/packaging-26.4-py3-none-any.whl 81383611a09c1bc0b08b76e0fd5829d7c6824c65b27a6aee339da133f4233ea2" \
        "any 71/46/17f022dd3e953bf20a04a028a21ec746d942f8d2af30fa0f124fa0e6a684/pygments-2.21.0-py3-none-any.whl 2363c69b61c4a97c838da3b130dcd6468f4848992b21a82f2a63ec34377137d9"; \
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
    python -m pytest --version | grep -qxF "pytest ${PYTEST_VERSION}"; \
    python -c 'import sys, sympy, numpy, matplotlib; sys.exit([sympy.__version__, numpy.__version__, matplotlib.__version__] != sys.argv[1:])' \
        "$SYMPY_VERSION" "$NUMPY_VERSION" "$MATPLOTLIB_VERSION"; \
    MPLCONFIGDIR="$work/matplotlib" MPLBACKEND=Agg python -c 'import sys, matplotlib.pyplot as plt; plt.plot([0, 1], [0, 1]); plt.savefig(sys.argv[1])' "$work/graph.svg"; \
    grep -q '<svg' "$work/graph.svg"; \
    rm -rf "$work"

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
# — the container mounts a tmpfs of the uid on it, which takes nothing of the folder below;
# /usr/lib/gradus-ide/extensions the folder of extensions start.sh names, with a manifest of no
# extension, since the kit has none but code-server's own: without it code-server, which cannot
# write it on the read-only root, finds no extension on its side and runs its own Markdown, its
# preview among it, in the browser, which has none of its code. Last, no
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

# What Python, pytest and matplotlib write beside a lesson's files goes under /tmp, the container's
# own tmpfs, out of the lesson's folder, which keeps its sources and the graphs it draws: the
# compiled modules under one folder by the path of their source; matplotlib's configuration and
# its cache of fonts, which its first import in a container builds; and no cache of pytest, whose
# last failures, kept by the names of the tests, would mix the lessons of a course whose tests are
# named alike. matplotlib draws into files, by Agg, with no window to show. pip takes no index, as
# the container has no network; no gallery of extensions. The volume of /cache holds what a tool
# keeps by XDG.
ENV PYTHONPYCACHEPREFIX=/tmp/pycache \
    MPLCONFIGDIR=/tmp/matplotlib \
    MPLBACKEND=Agg \
    PYTEST_ADDOPTS="-p no:cacheprovider" \
    PIP_NO_INDEX=1 \
    XDG_CACHE_HOME=/cache/xdg \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
