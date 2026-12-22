# The image of the System Design kit's container (DECISIONS.md, entries 35 and 41), wholly the
# kit's: code-server, the IDE of a lesson, with Excalidraw's own extension, in which the learner
# draws the diagram of a design as a file of the lesson and writes its notes beside it, and
# excalidraw-outline, the kit's one command, which prints a drawing as text for the tutor. No
# toolchain: a design is read, not run. Built by gradus on the learner's machine, for the learner's
# uid, from this folder of the kit in the binary. Everything is pinned: the base by tag and digest,
# the extension by its version and a sha256; `just ci-lint` checks the pins. A version is raised by
# hand, with its sum, and with the description of the environment, README.html and README.ru.html,
# which names it. docs/QUALITY.md, "Versions".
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

# pomdtr.excalidraw-editor, Excalidraw's extension for VS Code, of excalidraw/excalidraw-vscode,
# which opens a file *.excalidraw in Excalidraw's editor and saves it as the scene's JSON, as Open
# VSX's .vsix by version and sha256 — one file for every architecture —, installed from the file
# into a folder of the image that is root's, read-only to the learner and, with the root read-only,
# to everyone at run time; the install writes the folder's manifest, extensions.json, which
# code-server could not write at run time. The extension is a web extension: it runs in the
# learner's browser, with Excalidraw 0.18.0 and its fonts inside it, which its editor loads from the
# extension's own folder through code-server.
ARG EXCALIDRAW_EXTENSION_VERSION=3.9.0
ARG EXCALIDRAW_EXTENSION_SHA256=ace49cd4bef49779257242ab6758740069a3fc0b09c9c52e4fad3c52c10a6416
# step: Excalidraw 3.9.0
RUN set -eu; \
    work="$(mktemp -d)"; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$work/excalidraw.vsix" \
        "https://open-vsx.org/api/pomdtr/excalidraw-editor/${EXCALIDRAW_EXTENSION_VERSION}/file/pomdtr.excalidraw-editor-${EXCALIDRAW_EXTENSION_VERSION}.vsix"; \
    echo "${EXCALIDRAW_EXTENSION_SHA256}  ${work}/excalidraw.vsix" | sha256sum --check --strict -; \
    HOME="$work/home" EXTENSIONS_GALLERY='{"serviceUrl":""}' /usr/lib/code-server/bin/code-server \
        --extensions-dir /usr/lib/gradus-ide/extensions --user-data-dir "$work/data" \
        --install-extension "$work/excalidraw.vsix"; \
    rm -rf "$work"; \
    test -f "/usr/lib/gradus-ide/extensions/pomdtr.excalidraw-editor-${EXCALIDRAW_EXTENSION_VERSION}/package.json"; \
    test -f /usr/lib/gradus-ide/extensions/extensions.json; \
    chmod -R a+rX,go-w /usr/lib/gradus-ide

# excalidraw-outline, the command the tutor runs to read a drawing as text, a script of the kit on
# the Node of code-server, which runs the IDE; the step ends by printing the outline of a small
# scene, as a lesson's drawing is read.
# step: Выписка схемы
COPY --chmod=0755 excalidraw-outline /usr/local/bin/excalidraw-outline
# step: Проверка выписки
RUN set -eu; \
    check="$(mktemp -d)"; \
    printf '%s\n' '{"type": "excalidraw", "version": 2, "elements": [' \
        '{"id": "a", "type": "rectangle", "x": 0, "y": 0, "width": 100, "height": 50},' \
        '{"id": "b", "type": "text", "x": 10, "y": 10, "width": 80, "height": 25, "text": "API", "containerId": "a"},' \
        '{"id": "c", "type": "rectangle", "x": 200, "y": 0, "width": 100, "height": 50},' \
        '{"id": "d", "type": "arrow", "x": 100, "y": 25, "width": 100, "height": 0, "points": [[0, 0], [100, 0]],' \
        ' "startBinding": {"elementId": "a"}, "endBinding": {"elementId": "c"}, "endArrowhead": "arrow"}' \
        '], "appState": {}, "files": {}}' > "$check/check.excalidraw"; \
    excalidraw-outline "$check/check.excalidraw" | grep -qF 'A1 S1 "API" → S2'; \
    rm -rf "$check"

# code-server's settings, copied into its user's data at each start; its configuration file, which
# it reads and, read-only, does not write; and the script it starts by. COPY --chmod gives its mode
# to the folder it makes too, which the next step gives its own.
# step: Настройки code-server
COPY --chmod=0644 settings.json config.yaml start.sh /etc/gradus-ide/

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

# No gallery of extensions.
ENV EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
