#!/bin/bash
# Starts the course's container (DECISIONS.md, entries 35 and 41), in place of the base's
# entrypoint.sh, which runs fixuid and sudo: two servers of llama.cpp, each on the container's
# loopback alone, which the container, with no network, has — the instruct model on port 8080, its
# thinking off unless a request turns it on, and the model of embeddings on port 8081 —, each from
# its file of the image, with nothing downloaded and no web interface; then code-server, as the
# Python kit's start.sh starts it. All three are this script's children, and the script ends once
# any of them ends: a container whose model or whose IDE has fallen has crashed, and the lesson's
# page says so, rather than run on with half of it.
#
# code-server starts once both models answer, so that gradus, which runs a command once the IDE
# answers, runs none before the models are loaded, in about a second; but 40 seconds at most:
# gradus gives the IDE a minute from the container's start before it takes the container for
# fallen, and code-server needs some seconds of it. A model slower than that loads on, behind the
# IDE, and its server answers 503 until it is loaded. A server that ends while it loads ends the
# container at once, with its code, or 1 if it had none.
#
# One request at a time to each model, as a lesson sends them, in a context of 8192 tokens; each
# server takes as many threads as the machine has cores, and its log only warnings and errors, which
# the container's log keeps.
set -euo pipefail
models="$LLM_HOME/models"
llama-server --offline --no-webui --host 127.0.0.1 --port 8080 \
    --model "$models/Qwen3-0.6B-Q8_0.gguf" --alias qwen3-0.6b \
    --ctx-size 8192 --parallel 1 --reasoning off --log-verbosity 2 &
chat=$!
llama-server --offline --no-webui --host 127.0.0.1 --port 8081 \
    --model "$models/nomic-embed-text-v2-moe.Q4_K_M.gguf" --alias nomic-embed-text-v2-moe \
    --embeddings --parallel 1 --log-verbosity 2 &
embeddings=$!
while ((SECONDS < 40)); do
    if curl -fs -o /dev/null http://127.0.0.1:8080/health && curl -fs -o /dev/null http://127.0.0.1:8081/health; then
        break
    fi
    for server in "$chat" "$embeddings"; do
        if ! kill -0 "$server" 2> /dev/null; then
            code=0
            wait "$server" || code=$?
            echo "a server of a model ended with ${code} while it loaded its model." >&2
            exit $((code == 0 ? 1 : code))
        fi
    done
    sleep 0.1
done

mkdir -p "$HOME/data/User" /tmp/debugpy-endpoints
cp /etc/gradus-ide/settings.json "$HOME/data/User/settings.json"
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
