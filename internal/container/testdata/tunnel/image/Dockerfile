# The image of the kit of the tests that widens its boundary (DECISIONS.md, entry 44): Debian's slim
# image, by tag and digest, whose util-linux has unshare and nsenter, with iproute2, by its exact
# version from a snapshot of Debian's archive, which makes the interfaces of a network. The slim
# image has no ca-certificates, so the snapshot is reached over HTTP: apt checks what it fetches by
# the signatures of Debian's keyring of the base. The learner's uid and gid have a user, so that a
# command runs as a named user; no program keeps a set-uid or set-gid bit. Its start lasts while its
# standard input is open. No `# syntax=` line: no frontend of BuildKit is pulled.
FROM debian:trixie-20261218-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979

ARG DEBIAN_SNAPSHOT=20261220T000000Z
# step: Утилиты сети
RUN set -eu; \
    rm -f /etc/apt/sources.list /etc/apt/sources.list.d/*; \
    printf '%s\n' \
        'Types: deb' \
        "URIs: http://snapshot.debian.org/archive/debian/${DEBIAN_SNAPSHOT}" \
        'Suites: trixie trixie-updates' \
        'Components: main' \
        'Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp' \
        'Check-Valid-Until: no' \
        '' \
        'Types: deb' \
        "URIs: http://snapshot.debian.org/archive/debian-security/${DEBIAN_SNAPSHOT}" \
        'Suites: trixie-security' \
        'Components: main' \
        'Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp' \
        'Check-Valid-Until: no' \
        > /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Retries=3 update; \
    DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 install -y --no-install-recommends \
        "util-linux=2.41.5-0+deb13u1" \
        "iproute2=6.15.0-1"; \
    rm -rf /var/lib/apt/lists/*; \
    for program in unshare nsenter ip timeout; do command -v "$program" > /dev/null; done

ARG LEARNER_UID
ARG LEARNER_GID
RUN set -eu; \
    : "${LEARNER_UID:?the image is built with --build-arg LEARNER_UID}"; \
    : "${LEARNER_GID:?the image is built with --build-arg LEARNER_GID}"; \
    groupadd -o -g "$LEARNER_GID" learner; \
    useradd -o -u "$LEARNER_UID" -g "$LEARNER_GID" -M -d /workspace -s /bin/sh learner; \
    mkdir -p /workspace; \
    find / -xdev -perm /6000 -exec chmod ug-s {} +; \
    if [ -n "$(find / -xdev -perm /6000 -print -quit)" ]; then \
        echo "a set-uid or set-gid bit is left in the image." >&2; \
        exit 1; \
    fi

USER learner
CMD ["cat"]
