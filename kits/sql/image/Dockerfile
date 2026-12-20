# The image of the SQL kit's container (DECISIONS.md, entries 35 and 41), wholly the kit's:
# code-server, the IDE of a lesson, in which the learner writes a lesson's queries as files and runs
# them by psql in its terminal, and PostgreSQL's server and psql, by PostgreSQL's own packages, whose
# server start.sh starts with the container, a cluster made anew on a tmpfs at each start. Built by
# gradus on the learner's machine, for the learner's uid, from this folder of the kit in the binary.
# Everything is pinned: the base by tag and digest, PostgreSQL's key by a sha256, its packages by
# their exact versions and the rest of Debian by a snapshot; `just ci-lint` checks the pins. A version
# is raised by hand, with its sum, and with the description of the environment, README.html and
# README.ru.html, which names it. docs/QUALITY.md, "Versions".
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

# PostgreSQL's server and psql, PostgreSQL's own packages for Debian 13 (PGDG), the same the
# official image of PostgreSQL installs, by their exact versions from apt-archive.postgresql.org,
# which keeps every version, checked by apt against PostgreSQL's key, itself checked by its sha256;
# what they need of Debian from its archive and its security updates as they stood at
# DEBIAN_SNAPSHOT, snapshot.debian.org, as the Go kit takes gcc, checked by Debian's keyring of the
# base. No JIT, a package of its own that the server only recommends. The packages make no cluster
# of their own: start.sh makes the learner's at each start. Their programs come first on PATH,
# below, so that psql is version 19's own and not Debian's wrapper of versions.
ARG POSTGRES_VERSION=19.0-2.pgdg13+1
ARG POSTGRES_COMMON_VERSION=297.pgdg13+1
ARG POSTGRES_KEY_SHA256=0144068502a1eddd2a0280ede10ef607d1ec592ce819940991203941564e8e76
ARG DEBIAN_SNAPSHOT=20261209T000000Z
# step: PostgreSQL 19.0
RUN set -eu; \
    key=/usr/share/keyrings/postgresql.asc; \
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --retry-all-errors \
        -o "$key" https://www.postgresql.org/media/keys/ACCC4CF8.asc; \
    echo "${POSTGRES_KEY_SHA256}  ${key}" | sha256sum --check --strict -; \
    chmod 0644 "$key"; \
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
        '' \
        'Types: deb' \
        'URIs: https://apt-archive.postgresql.org/pub/repos/apt' \
        'Suites: trixie-pgdg-archive' \
        'Components: main' \
        "Signed-By: ${key}" \
        > /etc/apt/sources.list.d/debian.sources; \
    mkdir -p /etc/postgresql-common; \
    echo 'create_main_cluster = false' > /etc/postgresql-common/createcluster.conf; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "postgresql-19=${POSTGRES_VERSION}" "postgresql-client-19=${POSTGRES_VERSION}" \
        "libpq5=${POSTGRES_VERSION}" \
        "postgresql-common=${POSTGRES_COMMON_VERSION}" \
        "postgresql-client-common=${POSTGRES_COMMON_VERSION}"; \
    rm -rf /var/lib/apt/lists/*; \
    test -z "$(ls -A /etc/postgresql 2> /dev/null)"; \
    /usr/lib/postgresql/19/bin/postgres --version | grep -q '^postgres (PostgreSQL) 19\.0 '; \
    /usr/lib/postgresql/19/bin/psql --version | grep -q '^psql (PostgreSQL) 19\.0 '

# code-server's settings and the learner's keys, copied into its user's data at each start; its
# configuration file, which it reads and, read-only, does not write; psql's file of settings, read at
# each start of psql; and the script the container starts by. COPY --chmod gives its mode to the
# folder it makes too, which the next step gives its own.
# step: Настройки code-server и psql
COPY --chmod=0644 settings.json keybindings.json config.yaml psqlrc start.sh /etc/gradus-ide/

# The learner: the base's user coder, and its group, take the learner's uid and gid, so that the
# files of the course's workspace/ stay theirs and the uid has a name in the container, which initdb
# and the server need, the cluster being the uid's. -o: a gid such as macOS's 20 is taken in Debian
# already. /run/ide is the folder of code-server's socket, /run/postgresql of the server's, and
# /var/lib/postgresql of its cluster, each the uid's — the container mounts a tmpfs of the uid
# on each, which takes nothing of the folder below. The folder of extensions holds a manifest of
# none, root's: the IDE has no extension but its own, and code-server, which cannot write the
# manifest on the read-only root, would otherwise run its own in the browser, which has none of their
# code. Last, no program of the image keeps a set-uid or set-gid bit.
ARG LEARNER_UID
ARG LEARNER_GID
# step: Пользователь ученика
RUN set -eu; \
    : "${LEARNER_UID:?the image is built with --build-arg LEARNER_UID}"; \
    : "${LEARNER_GID:?the image is built with --build-arg LEARNER_GID}"; \
    groupmod -o -g "$LEARNER_GID" coder; \
    usermod -o -u "$LEARNER_UID" -g "$LEARNER_GID" coder; \
    chown -R "$LEARNER_UID:$LEARNER_GID" /home/coder; \
    mkdir -p /run/ide /run/postgresql /var/lib/postgresql /workspace /usr/lib/gradus-ide/extensions; \
    printf '[]\n' > /usr/lib/gradus-ide/extensions/extensions.json; \
    chmod 0644 /usr/lib/gradus-ide/extensions/extensions.json; \
    chown "$LEARNER_UID:$LEARNER_GID" /run/ide /run/postgresql /var/lib/postgresql; \
    chmod 0700 /run/ide /run/postgresql /var/lib/postgresql; \
    chmod 0755 /etc/gradus-ide /etc/gradus-ide/start.sh; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi; \
    test "$(id -u coder):$(id -g coder)" = "${LEARNER_UID}:${LEARNER_GID}"

# psql and the server reach each other by the socket alone, as the learner, in the learner's
# database; psql reads the image's file of settings. No gallery of extensions.
ENV PATH="/usr/lib/postgresql/19/bin:${PATH}" \
    PGHOST=/run/postgresql \
    PGUSER=learner \
    PGDATABASE=learner \
    PSQLRC=/etc/gradus-ide/psqlrc \
    EXTENSIONS_GALLERY='{"serviceUrl":""}'

USER coder

ENTRYPOINT ["/etc/gradus-ide/start.sh"]
