#!/bin/bash
# Starts the course's container (DECISIONS.md, entries 35 and 41), in place of the base's
# docker-entrypoint.sh: a cluster of PostgreSQL made anew on its tmpfs, its server listening on its
# socket alone, and the database of the learner's name; then code-server, as the System Design
# kit's start.sh starts it. Both are this script's children, and the script ends once either of them
# ends, with its code: a container whose server of the database or whose IDE has fallen has
# crashed, and the lesson's page says so, rather than run on with half of it.
#
# The cluster is the learner's uid's, on a tmpfs, so nothing of it outlives the container: a
# lesson's schema and data are its files, run again. No fsync, no full page written, a small shared
# buffer, the least of the WAL and none of its senders: nothing here is kept, and the tmpfs and the
# container's memory are the learner's machine's. The segments of shared memory of a parallel query
# lie in the cluster's folder, not in /dev/shm, which Docker holds to 64 MB. A query whose psql has
# gone, killed at the limit of a run, ends within a second; a transaction left open in a terminal
# ends after five idle minutes; a lock is waited for 20 seconds at most, so that the tutor's run,
# whose schema drops its tables, says why it waits rather than reach its limit of a minute. A
# session sets its own, as for a lesson on locks.
set -euo pipefail
data=/var/lib/postgresql/data
initdb --pgdata="$data" --username="$PGUSER" --auth=trust --encoding=UTF8 --locale=C.UTF-8 \
    --no-sync --no-instructions > /dev/null
postgres -D "$data" \
    -c listen_addresses= \
    -c unix_socket_directories=/run/postgresql \
    -c fsync=off -c synchronous_commit=off -c full_page_writes=off \
    -c shared_buffers=32MB -c max_connections=20 \
    -c wal_level=minimal -c max_wal_senders=0 -c max_wal_size=64MB -c min_wal_size=32MB \
    -c dynamic_shared_memory_type=mmap \
    -c client_connection_check_interval=1s \
    -c idle_in_transaction_session_timeout=5min -c lock_timeout=20s \
    -c logging_collector=off -c log_min_messages=warning &
server=$!
for _ in $(seq 1 100); do
    if pg_isready --quiet; then
        break
    fi
    if ! kill -0 "$server" 2> /dev/null; then
        wait "$server"
    fi
    sleep 0.1
done
pg_isready --quiet
createdb "$PGDATABASE"

mkdir -p "$HOME/data/User"
cp /etc/gradus-ide/settings.json /etc/gradus-ide/keybindings.json "$HOME/data/User/"
/usr/lib/code-server/bin/code-server \
    --config /etc/gradus-ide/config.yaml \
    --auth none \
    --disable-telemetry --disable-update-check --disable-workspace-trust --disable-proxy \
    --disable-getting-started-override \
    --socket /run/ide/ide.sock --socket-mode 600 \
    --reconnection-grace-time 300 \
    --user-data-dir "$HOME/data" \
    --extensions-dir /usr/lib/gradus-ide/extensions \
    --ignore-last-opened \
    /workspace &

wait -n
