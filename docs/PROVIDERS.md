# gradus — model providers: a survey

What ready-made solutions give a Go program on the learner's machine a choice
of model provider, local models included, and what each one costs. Everything
here was checked on **2026-12-07**: the versions are those of that day, and the
terms are quoted as they read then. Facts were taken from the projects'
repositories, documentation and licenses, through the GitHub API and the Go
module proxy; what was tried by hand is marked **probe** and described in
"The probe".

This is not a decision. The decision on providers is entry 27 of
[DECISIONS.md](DECISIONS.md), which links here and chose variant B.

## What gradus needs

From the documents as they stand, and from what the owner decided on
2026-12-07 for the current epic of [RUN.md](../RUN.md):

- **One Go binary, local, single-user** — DESIGN.md, "Principles" 5 and
  "Stack"; DECISIONS.md, entry 8. Nothing of gradus's own runs as a server
  elsewhere. The model call is the only thing that leaves the machine.
- **A choice of provider, local models among them.** By default the model is
  reached not by an API key but through the learner's own Claude Code, under
  their subscription, or through another provider; an API key is one option
  among several.
- **gradus never handles Claude credentials.** It does not offer a sign-in to
  claude.ai and does not read, store or pass on the learner's Claude
  credentials: the learner signs in to an unmodified Claude Code, by
  Anthropic's own flow.
- **Model output through tool calls**, with gradus's own tools only: the
  model may not run commands or write files outside what gradus gives it
  (DESIGN.md, "Stack"; DECISIONS.md, entry 14; AGENTS.md, "Keep the execution
  boundary").
- **The answer streams** to the interface over SSE (DESIGN.md, "Stack").
- **The journal is the one source of truth** (DECISIONS.md, entry 12): a
  library or an engine that keeps its own sessions or memory competes with it
  (entry 15, "Why").
- **A thin harness** (DESIGN.md, "Principles" 4): every dependency is asked
  for (AGENTS.md, "Ask before adding a dependency"), pinned at an exact
  version, and its licenses pass the list of the `justfile`,
  `ALLOWED_LICENSES`: 0BSD, Apache-2.0, BlueOak-1.0.0, BSD-2-Clause,
  BSD-3-Clause, CC0-1.0, ISC, MIT, MIT-0, Unlicense.

## Anthropic's terms for Claude Code with the learner's subscription

Quoted from
[Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)
and the [Agent SDK overview](https://code.claude.com/docs/en/agent-sdk/overview),
read on 2026-12-07 and compared word for word with the pages' Markdown
sources (`.md` at the same addresses).

"Legal agreements", "License":

> Your use of Claude Code is subject to:
>
> * Commercial Terms of Service - for Team, Enterprise, and Claude API users
> * Consumer Terms of Service - for Free, Pro, Max, and Ultra users

"Usage policy", "Acceptable use":

> Advertised usage limits for Pro, Max, and Ultra plans assume ordinary,
> individual usage of Claude Code and the Agent SDK.

"Usage policy", "Authentication and credential use", in full but for its
last line, a link to sales:

> Claude Code authenticates with Anthropic's servers using OAuth tokens or API
> keys. These authentication methods serve different purposes:
>
> * **OAuth authentication** is intended exclusively for purchasers of Claude
>   Free, Pro, Max, Ultra, Team, and Enterprise subscription plans and is
>   designed to support ordinary use of Claude Code and other native Anthropic
>   applications. […]
> * **Developers** building products or services that interact with Claude's
>   capabilities, including those using the Agent SDK, should use API key
>   authentication through Claude Console or a supported cloud provider.
>   Anthropic does not permit third-party developers to offer Claude.ai login
>   into their own applications, or to route requests through Free, Pro, Max,
>   or Ultra plan credentials on behalf of their users. Moreover, developers
>   may not collect, store, or intermediate Claude.ai credentials or session
>   tokens — sign-in to a Claude account must complete through Anthropic's own
>   flow.
>
> This does not restrict how customers provision and manage their own API
> keys or third-party inference provider credentials — […] provided the
> resulting usage is billed to the key owner under their agreement with
> Anthropic (or the applicable provider) and is not resold or intermediated as
> described above. Nor does it prevent an end user from signing in to the
> unmodified Claude Code binary with their own Claude subscription, including
> where a platform hosts Claude Code as described under *Can customers offer
> Claude Code in their products?* above.
>
> Anthropic reserves the right to take measures to enforce these restrictions
> and may do so without prior notice.

"Legal agreements", "Can customers offer Claude Code in their products?":

> Unless we've mutually agreed otherwise, preinstalling or running Claude Code
> in your products or services (e.g. in hosted sandboxes or other agent
> infrastructure) requires agreeing to our Commercial Terms of Service and
> complying with the conditions below:
>
> * **The Claude Code binary must not be modified.** Claude Code must be
>   installed and run as published by Anthropic, and customers may not remove,
>   disable, or restrict any authentication method built into it (including
>   methods that permit signing in with a Claude account or the user's own API
>   key).
> * **Customers may not pay for, resell, or intermediate Claude usage on their
>   end users' behalf.** Each end user must authenticate with their own
>   Anthropic API key, Claude subscription plan credentials, or 3P inference
>   provider credential (Amazon Bedrock, Google Cloud's Agent Platform,
>   Microsoft Foundry). That usage is billed directly to the end user under
>   their own agreement with Anthropic or, for third-party inference
>   providers, with the applicable provider.

The Agent SDK overview, "Get started":

> Unless previously approved, Anthropic does not allow third party developers
> to offer claude.ai login or rate limits for their products, including agents
> built on the Claude Agent SDK. Use the API key authentication methods
> described in the Quickstart instead.

and "License and terms":

> Use of the Claude Agent SDK is governed by Anthropic's Commercial Terms of
> Service, including when you use it to power products and services that you
> make available to your own customers and end users […]

**What follows for gradus.** This reading is the survey's, not Anthropic's;
the decision rests with the owner.

- Covered, for a learner who runs gradus for themself, as the owner does:
  the learner installs Claude Code as Anthropic publishes it, signs in with
  their own subscription, and gradus starts that binary. gradus offers no
  sign-in and never touches `~/.claude`, the keychain,
  `CLAUDE_CODE_OAUTH_TOKEN` or `claude setup-token`. For other learners, see
  the last point of this list.
- Not covered: the Agent SDK with a subscription. The SDK is under the
  Commercial Terms, and its note sends products to API keys. So is anything
  built on it, such as the ACP adapter for Claude ("Agent CLIs and ACP").
- `--bare` cannot be used: in it "Anthropic auth is strictly
  ANTHROPIC_API_KEY or apiKeyHelper via --settings (OAuth and keychain are
  never read)" (`claude --help`, 2.1.331; also
  [Headless](https://code.claude.com/docs/en/headless)).
- The subscription's limits are "shared across Claude and Claude Code"
  ([Using Claude Code with your Pro or Max plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-or-max-plan))
  and assume "ordinary, individual usage": a tutor for the subscriber
  themself reads as that, but the terms do not name it.
- An `ANTHROPIC_API_KEY` in the environment wins over the subscription in
  `-p` ([Authentication](https://code.claude.com/docs/en/authentication)):
  gradus has to pass Claude Code an environment it chose, or the learner pays
  by the key without knowing it.
- Offering gradus to other learners with Claude Code inside it is the
  Commercial Terms' case, "Can customers offer…", and is out of this survey.
  The owner accepted that as a risk on 2026-12-23: the terms quoted here are
  those of 2026-12-07, and before gradus is given to anyone else, those of
  that day are read, Anthropic's and OpenAI's ([DECISIONS.md](DECISIONS.md),
  entry 27).

The other subscriptions, briefly:

- **OpenAI** allows its plan in local programs:
  "ChatGPT plan usage is available to open-source projects, personal projects
  that run locally, and selected private apps"
  ([Sign in with ChatGPT, cookbook](https://developers.openai.com/cookbook/articles/sign-in-with-chatgpt)).
  Its Codex documentation adds: "API keys are still the recommended default
  for automation" ([Codex, authentication](https://learn.chatgpt.com/docs/auth)).
- **Google** forbids reaching Gemini CLI's services with its sign-in from
  other software: "Directly accessing the services powering Gemini CLI (for
  example, the Gemini Code Assist service) using third-party software, tools,
  or services (for example, using OpenClaw with Gemini CLI OAuth) is a
  violation of applicable terms and policies. Such actions may be grounds for
  suspension or termination of your account."
  ([tos-privacy.md, v0.72.1](https://github.com/google-gemini/gemini-cli/blob/v0.72.1/docs/resources/tos-privacy.md)).
  Whether starting the unmodified CLI from another program counts is not
  said.

## The candidates

Five kinds. "Weight" for a Go library is what the **probe** measured: the
modules linked into a binary that imports the library's core and its
adapters for Anthropic, an OpenAI-compatible API and Ollama, and that
binary's size (stripped; an empty program is 1.2 MB). "Licenses" is
`go-licenses` with the list of the `justfile`, as `just check` runs it.

### Claude Code as the engine

The learner's `claude` binary, started by gradus in print mode, one process
per call. **Probe** on Claude Code 2.1.331 (the latest release is
[2.1.337](https://github.com/anthropics/claude-code/releases)); its license is
Anthropic's own ("All rights reserved", under Anthropic's terms), and gradus
does not ship it.

| What gradus needs | How, and what the probe saw |
|---|---|
| Its own system prompt | `--system-prompt` replaces Claude Code's; a call took about 1,000 input tokens in all |
| Only its own tools | `--tools ""` removes every built-in tool from the model's context, `--strict-mcp-config` drops every MCP server but gradus's, `--setting-sources ""` loads no user or project settings, `--disable-slash-commands` drops skills. The `system/init` event listed `tools: []`, then, with gradus's server, only `mcp__gradus__learner_profile`. Asked to run `touch` and to write a file, the model said it had no tool for either; no file appeared |
| gradus's tools | An MCP server over stdio, given by `--mcp-config` and allowed by `--allowedTools mcp__gradus__…`. Built on the official [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk) v1.9.0: 9 modules, 7.6 MB, licenses pass. The model called it, and the call and its result came in the stream |
| Stream | `--output-format stream-json --verbose --include-partial-messages`: `text_delta`, `thinking_delta`, and the tool's input as `input_json_delta` |
| Structured output | `--json-schema`: Claude Code adds a tool `StructuredOutput`, and the validated object comes in the result's `structured_output` |
| No second history | `--no-session-persistence`: no session file was left. Each call then gets its context from gradus, from the journal |
| Its quota | A `rate_limit_event` in the stream gives the share of the subscription's window that is used |
| Cost of a call | A minimal call took 1.2 s from start to answer, 0.4 s of it the model |

What it costs:

- The agent loop and its limits (`--max-turns`) are Claude Code's, not
  gradus's; gradus sees them as a stream of events.
- **More than the model call leaves the machine.** Claude Code sends usage
  metrics ("Default on") and, for Pro, Max and Ultra sign-ins, error reports
  to Anthropic and to third-party services; each has its switch, and
  "`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`" turns off all of them at
  once. What it does not turn off is listed: the WebFetch check, which the
  locked tools never reach, and the marketplace's auto-install, which has
  its own switch ([Data usage, "Telemetry services"](https://code.claude.com/docs/en/data-usage)).
  Its auto-updater is a download of its own. That the call to the model is
  the only network traffic holds only for what gradus sets in Claude Code's
  environment, and the probe did not measure the traffic.
- Without `--bare`, Claude Code still loads its built-in plugins and reads
  managed settings: the `init` event listed five built-in plugins, among them
  telemetry. A project's `.claude/settings.json` and `.mcp.json` in the
  working directory are read even in a folder never trusted
  ([Permissions](https://code.claude.com/docs/en/permissions)), so gradus would
  have to start it in a directory of its own.
- Its flags change from release to release (`--permission-prompts` is from
  2.1.259, `--system-prompt-snapshot` from 2.1.267,
  [CHANGELOG](https://github.com/anthropics/claude-code/blob/v2.1.337/CHANGELOG.md)),
  and the learner updates Claude Code, not gradus: gradus would have to check
  the version and the `init` event on every call.
- Other providers through Claude Code: Bedrock, Google Cloud's Agent
  Platform and Foundry, or a gateway by `ANTHROPIC_BASE_URL`; Anthropic
  "doesn't support routing Claude Code to non-Claude models through any
  gateway" ([LLM gateway](https://code.claude.com/docs/en/llm-gateway)).
  Ollama documents Claude Code against its Anthropic API, with "64k+"
  context ([Ollama, Claude Code](https://docs.ollama.com/integrations/claude-code)),
  and [claude-code-router](https://github.com/musistudio/claude-code-router)
  (MIT, v3.1.6) routes it to other models. Each is a provider of Claude
  Code's, not of gradus's.
- The Agent SDKs are for TypeScript and Python, and in-process MCP servers
  only there ([Custom tools](https://code.claude.com/docs/en/agent-sdk/custom-tools)).
  The Go ports wrap the same CLI: [severity1/claude-agent-sdk-go](https://github.com/severity1/claude-agent-sdk-go)
  (MIT, v0.10.0, 2026-10-05) is the most used. They save little over calling
  the CLI.

### Agent CLIs and ACP

Other vendors' agents, signed in by the learner, started by gradus as Claude
Code would be.

| Candidate | License, version | Own prompt | Only gradus's tools | Stream | Structured | Sign-in |
|---|---|---|---|---|---|---|
| [Codex CLI](https://github.com/openai/codex) | Apache-2.0, rust-v0.174.0, 2026-12-04; Rust binary | `model_instructions_file` replaces the built-in instructions ([config](https://learn.chatgpt.com/docs/config-file/config-reference)) | Shell, web search and others switch off one by one in the config; no switch for `apply_patch` was found. `app-server`, marked experimental, takes tools from the client. The probe of 2026-12-08 (below) took `apply_patch` away with a catalog of the model of gradus's own | `exec --json` events; `app-server` JSON-RPC | `exec --output-schema` ([non-interactive](https://learn.chatgpt.com/docs/non-interactive-mode)) | ChatGPT plan or API key; local programs allowed (above) |
| [Gemini CLI](https://github.com/google-gemini/gemini-cli) | Apache-2.0, v0.72.1, 2026-12-07; Node 20+ | `GEMINI_SYSTEM_MD`, a full replacement | `tools.core` is an allowlist; a policy `deny` hides a tool from the model | `-p --output-format stream-json` | none found | Google sign-in, API key, Vertex; Gemini models only; the terms above |
| [opencode](https://github.com/anomalyco/opencode) | MIT, v2.4.5, 2026-12-04 | an agent's `system`, but project instructions are still added ([agents](https://opencode.ai/docs/agents/)) | `permissions` deny rules; not said that the model stops seeing the tools | `run --format json`, `serve` with SSE | none found | its own provider catalog, local models, ChatGPT sign-in; Claude through Claude Code |
| [ACP](https://github.com/agentclientprotocol/agent-client-protocol) | Apache-2.0, schema v1.35.0, 2026-11-23 | `systemPrompt` in `session/new`, if the agent offers it | not in the protocol: the client can only refuse calls one by one ([session setup](https://agentclientprotocol.com/protocol/session-setup)) | `session/update` | none | the agent's |

ACP is one protocol for many agents: Gemini CLI and opencode speak it,
Claude Code and Codex through adapters
([claude-agent-acp](https://github.com/agentclientprotocol/claude-agent-acp),
on the Agent SDK). A Go client exists,
[coder/acp-go-sdk](https://github.com/coder/acp-go-sdk) (Apache-2.0,
v0.20.0). It does not lock tools nor give structured output, so each agent's
own configuration is still needed. GitHub's Copilot CLI is proprietary and
needs a Copilot subscription; its Go SDK was not surveyed further.

### Go libraries over several providers

**Probe** for weight and licenses; latest versions from the Go module proxy.

"Loop, state" is whether the library runs the tool loop or keeps sessions of
its own; "tool input streamed" is whether the arguments of a tool call come
as they are generated, which a widget drawn while the model writes needs.

| Library | License, version | Linked modules, binary | Licenses | Loop, state | Tool input streamed | Notes |
|---|---|---|---|---|---|---|
| Own `Provider` over the official [anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go) and [openai-go](https://github.com/openai/openai-go) | Apache-2.0 (the Anthropic SDK from v2; its v1 is MIT); v2.18.0 and v4.3.0 | 20; 24.9 MB for both in one binary (9.3 and 19.1 MB each alone) | pass | none | yes, both | The Anthropic SDK links the OpenTelemetry API, which exports nothing unless the program sets it up. Both read keys and base URLs from the environment by default ([anthropic](https://github.com/anthropics/anthropic-sdk-go/blob/v2.18.0/client.go#L72-L121), [openai](https://github.com/openai/openai-go/blob/v4.3.0/client.go#L72-L78)): an `OPENAI_API_KEY` would go to whatever base URL is set, unless gradus passes both. The OpenAI one alone reaches every OpenAI-compatible endpoint below |
| [any-llm-go](https://github.com/mozilla-ai/any-llm-go) | Apache-2.0; v0.10.0, 2026-11-30 | 20; 9.4 MB | pass | none | yes, for Anthropic ([source](https://github.com/mozilla-ai/any-llm-go/blob/v0.10.0/providers/anthropic/anthropic.go#L306-L332)) | One OpenAI-shaped API over Anthropic, OpenAI, Ollama, llama.cpp, Gemini and others, JSON Schema output mapped per provider. Young: first release 2026-01-20, 163 stars, v0. Pins old majors of the SDKs (anthropic v1.61, openai v1.12) |
| [Genkit for Go](https://github.com/firebase/genkit) | Apache-2.0; go/v1.14.0 | 31; 15.7 MB | pass | runs the tool loop itself, 50 turns by default, unless told to hand the calls back ([option.go](https://github.com/firebase/genkit/blob/go/v1.14.0/go/ai/option.go#L336-L347)); flows, experimental sessions | no for Anthropic: the call comes whole when its block ends ([source](https://github.com/firebase/genkit/blob/go/v1.14.0/go/plugins/internal/anthropic/anthropic.go#L278-L310)) | A framework rather than a client; one module for every plugin, 41 direct requires; links the OpenTelemetry SDK |
| [ADK Go](https://github.com/google/adk-go) | Apache-2.0; v2.9.0 | 51; 39.4 MB | pass | its own; the runner requires a session service ([runner.go](https://github.com/google/adk-go/blob/v2.9.0/runner/runner.go#L144-L146)) | no for Anthropic ([source](https://github.com/google/adk-go/blob/v2.9.0/model/anthropicmodel/stream.go#L96-L104)) | v2 has adapters for Anthropic and OpenAI; links Google Cloud, `genai`, gRPC, OpenTelemetry, and the previous majors of both SDKs |
| [Eino](https://github.com/cloudwego/eino) with [eino-ext](https://github.com/cloudwego/eino-ext) | Apache-2.0; eino v0.9.23, claude v0.1.26, openai v0.1.13, ollama v0.1.9 | 79; 20.7 MB | **fail**: the eino-ext modules ship no license file | optional graphs and agents | yes, for Claude | Still v0, adapters uneven (the OpenAI one is on a fork of go-openai and an older Eino). The Claude adapter links the AWS SDK, gRPC, OpenTelemetry |
| [LangChainGo](https://github.com/tmc/langchaingo) | MIT; v0.1.16 | 4; 5.2 MB | pass | optional chains, agents, memory | no for Anthropic: buffered ([source](https://github.com/tmc/langchaingo/blob/v0.1.16/llms/anthropic/internal/anthropicclient/messages.go#L523-L534)) | Light in the binary, but one module of 65 direct requires: the module graph is 303 modules. Structured output only as JSON mode |
| [Bifrost core](https://github.com/maximhq/bifrost) | Apache-2.0; core/v1.18.0 | 65; 12.4 MB | pass | none; a gateway's core | yes ([schema](https://github.com/maximhq/bifrost/blob/core/v1.18.0/core/schemas/chatcompletions.go)) | Does **not build** as a dependency: its go.mod replaces `mark3labs/mcp-go` with a fork, and the replace has to be copied. Links AWS, Azure, Google Cloud, fasthttp |

Maturity and credentials, which the table leaves out:

- The official SDKs are kept by Anthropic and OpenAI and released often;
  openai-go v4 is from 2026-12-02. Genkit (v1 since 2025-09) and ADK Go (v2
  since 2026-06) are Google's; Eino is ByteDance's, 13.8k stars; LangChainGo
  is a community project, 9.8k stars; any-llm-go is Mozilla.ai's, the
  youngest. All were pushed to in the last week (GitHub API, 2026-12-07).
- Every one takes the key and the base URL from gradus's code, and every one
  but Eino and Bifrost also reads them from the environment when they are
  not given: `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `OLLAMA_HOST` and their
  like. Eino takes them only in its config structs, Bifrost only through an
  `Account` that the program implements.

One more client, [go-openai](https://github.com/sashabaranov/go-openai)
(Apache-2.0, v1.44.0), requires no module at all, but it is a community
project, not OpenAI's.

### Gateways

| Candidate | License, version | What the learner runs | Verdict |
|---|---|---|---|
| [LiteLLM](https://github.com/BerriAI/litellm) proxy | MIT but `enterprise/`, which is under a paid license; v1.112.2 | A Python server or Docker, on a port; the provider keys in its `config.yaml` or its environment | OpenAI's and Anthropic's formats for all its providers, streamed ([unified messages](https://docs.litellm.ai/docs/anthropic_unified)); a second program to keep running, for what the runtimes below already give |
| [Bifrost](https://github.com/maximhq/bifrost) gateway | Apache-2.0, transports/v2.8.0 | A Go server, or the core as a library (above) | Tools and their input streamed; heavy for two wire formats |
| [OpenRouter](https://openrouter.ai/docs/api/reference/overview) | a hosted service | Nothing: a key, held by gradus as any API key | One key for many models, OpenAI-compatible and also `/v1/messages`; SSE, tools ([tool calling](https://openrouter.ai/docs/guides/features/tool-calling)), JSON Schema output; a third party in the path of the data, prompts not stored unless opted in ([data collection](https://openrouter.ai/docs/guides/privacy/data-collection)) |

### Local models

| Runtime | License, version | OpenAI-compatible | Anthropic Messages | Tools, stream, structured |
|---|---|---|---|---|
| [Ollama](https://github.com/ollama/ollama) | MIT, v0.40.21 | yes, without `tool_choice` ([compat](https://docs.ollama.com/api/openai-compatibility)) | `/v1/messages` since v0.14.0, without `tool_choice` and caching ([compat](https://docs.ollama.com/api/anthropic-compatibility)) | tools and their streamed input; JSON Schema in `format` |
| [llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server` | MIT, v1.1.1 (and daily builds) | yes | `/v1/messages`, tools need `--jinja` ([server README](https://github.com/ggml-org/llama.cpp/blob/b13046/tools/server/README.md)) | tools streamed; JSON Schema and grammars |
| [LM Studio](https://lmstudio.ai/docs/developer/anthropic-compat) | the app is proprietary ([terms](https://lmstudio.ai/app-terms)); 0.4.30 | yes | `/v1/messages` | tools streamed, but by a prompt for models without native tools; JSON Schema |
| [llamafile](https://github.com/mozilla-ai/llamafile) | Apache-2.0, 0.10.7 | through llama.cpp's server | — | one file: model and server |
| [vLLM](https://github.com/vllm-project/vllm), [LocalAI](https://github.com/mudler/LocalAI) | Apache-2.0, v0.34.0; MIT, v5.2.0 | yes | yes | made for GPU servers / a whole platform: heavy for a learner's laptop |

A local runtime needs no credentials: llama-server takes an optional key
(`--api-key`), and Ollama asks for one only for its cloud models.

Every local runtime and OpenRouter speak the same two formats: OpenAI's chat
completions and Anthropic's messages. What differs is per model and per
runtime: `tool_choice`, tools through a prompt, how structured output is
asked for.

**Probed since**, on 2026-12-23, with gradus itself: `llama-server` v1.2.0
(build b13368) and Qwen4-35B-A3B, a mixture of experts with 3 billion of its
35 billion parameters active, Apache-2.0, in a quantization of 35 GB, on a
processor with no graphics card. A course went from the request to a verdict in
its first lesson; two calls of seven ran out of their 5 minutes. The numbers,
and what the adapter gained by it, are in entry 27 of
[DECISIONS.md](DECISIONS.md). The server was started so:

```
llama-server -m Qwen4-35B-A3B-UD-Q4_K_M-00001-of-00002.gguf -a Qwen4-35B-A3B \
  --host 127.0.0.1 --port 8468 -t 8 -np 1 -c 65536 --jinja \
  --reasoning-effort low
gradus -provider openai -base-url http://127.0.0.1:8468/v1 -model Qwen4-35B-A3B
```

- It took about 32 GB of memory.
- The template of the chat is the model's own. The level of thinking is set
  on the server, not in gradus, and takes a share of the call's time.
- The server says in its log that it cannot hold the `pattern` of gradus's
  schemas, which is not anchored, and takes any text there; gradus checks
  the input itself.

## The probe

Outside the repository, in the session's scratch folder, on 2026-12-07 and,
for Codex, 2026-12-08; none of it is kept.

- **Claude Code** 2.1.331, the owner's, unmodified, signed in with the
  owner's subscription, in the dev container. Five short calls, in an empty
  directory:
  ```
  claude -p "<prompt>" --output-format stream-json --verbose \
    --include-partial-messages --tools "" --strict-mcp-config \
    --mcp-config mcp.json --allowedTools mcp__gradus__learner_profile \
    --setting-sources "" --disable-slash-commands \
    --system-prompt "<prompt>" --no-session-persistence --max-turns 4 \
    --permission-prompts none
  ```
  with and without the MCP server, once with `--json-schema`, once with
  `--output-format json` for the time. The MCP server is a Go program of 30
  lines with one tool, on the Go MCP SDK v1.9.0. What each call showed is in
  the table of "Claude Code as the engine".
- **Codex** 0.174.0, `@openai/codex` from npm, on 2026-12-08, not signed
  in: the owner has no ChatGPT plan. Codex was pointed by `-c` at a fake
  Responses API on 127.0.0.1 that wrote down every request, with a proxy in
  `HTTPS_PROXY` that wrote down every host asked and refused it, a new `HOME`
  and `CODEX_HOME` for each run, and Codex's sources at the tag
  `rust-v0.174.0` read for what the runs did not show. What it found:
  - Unlocked, the model is given `exec`, JavaScript in V8 that calls the
    tools inside it — `apply_patch`, `exec_command`, goals, MCP resources, a
    clock —, beside `wait`, `request_user_input`, messages to the user and
    `spawn_agent` with the rest of the agents; Codex's prompt, skills and the
    role of an agent; and Codex reaches `github.com` (plugins) and
    `ab.chatgpt.com` (analytics).
  - The configuration on the command line switches off the shell, search,
    goals, agents, skills, plugins, hooks, memories, images, the browser, the
    suggestion of tools, sleeping and the question to the user; no host is
    asked through the proxy then. `apply_patch`, the mode of `exec` and the
    tools a model may try are no key of the configuration but fields of the
    model in Codex's catalog: a catalog of the model of gradus's own, by
    `model_catalog_json`, which Codex takes as it is and does not refresh,
    leaves them off, and gives no shell.
  - Locked so, with gradus's server, the model is given gradus's five tools,
    in the namespace `mcp__gradus`, and three of Codex's own,
    `list_mcp_resources`, `list_mcp_resource_templates` and
    `read_mcp_resource`, which Codex gives whenever an MCP server is
    configured and which reach only gradus's, which serves no resource. The
    prompt is gradus's alone, but for `AGENTS.md`, or `AGENTS.override.md`, of
    `CODEX_HOME`, which Codex always adds: no key, `--ignore-user-config`
    among them, leaves it out. Codex simplifies the schemas, dropping
    `pattern` and `maxLength`; a call of a tool of a server needs
    `default_tools_approval_mode="approve"`, or it is refused under
    `approval_policy="never"`.
  - `--strict-config` refuses a key of `-c` Codex does not know, and
    `--disable` an unknown feature: a renamed switch fails the call.
  - No event of `exec --json` lists the model's tools or gives Codex's
    version; the text of a message comes whole, `agent_message`, with no
    pieces. A call of a tool is `mcp_tool_call`, with its server, tool,
    arguments, result and status. Not signed in, Codex sends no
    `Authorization`, retries for about ten seconds and ends `turn.failed`;
    `codex login status` then ends with 1.
  - `sqlite_home` and `log_dir` move Codex's databases and logs out of
    `CODEX_HOME`, where only `installation_id` is left.
  - `codex app-server`, still experimental, gives the model gradus's tools
    alone, as tools of the client, and the text in pieces; but it has no
    `--ignore-user-config`, reads the learner's `config.toml` and starts its
    MCP servers.
- **Weight of the Go libraries.** For each, a module of its own with an empty
  `main` that imports the library's core and adapters; `CGO_ENABLED=0`,
  `go build -trimpath -ldflags=-s`; the linked modules from
  `go version -m`; then `go run github.com/google/go-licenses/v2@v2.0.1
  check` with the `justfile`'s list. No model was called.

## Conclusion

1. **The wire formats have converged.** OpenAI's chat completions and
   Anthropic's messages reach the clouds, OpenRouter and every local runtime
   surveyed. A multi-provider library mostly saves writing two thin clients,
   and costs 20 to 79 linked modules (LangChainGo links 4 but brings a
   303-module graph), OpenTelemetry or cloud SDKs, and in two cases a broken
   build or license check.
2. **Claude Code can be locked to gradus's tools.** The probe confirmed the
   documentation: no built-in tool, gradus's own tools by MCP, its own prompt,
   a stream, structured output, no session of its own. The price is that the
   loop is Claude Code's, its flags move with the learner's updates,
   gradus's tools become an MCP server, and Claude Code's own telemetry
   leaves the machine unless gradus switches it off in its environment.
3. **Of the other subscriptions, OpenAI's is the one the terms allow for a
   local program**, through Codex; its app-server is experimental. Google's
   terms forbid reaching Gemini CLI's services from other software with its
   sign-in.

Recommended, for the decision to choose from:

- **A. Two engines behind gradus's own `Provider`.** The learner's Claude
  Code, started as in the probe, and one adapter for the OpenAI-compatible
  API, by base URL and key, which opens API keys, OpenRouter and the local
  runtimes. Optionally a second adapter for Anthropic's messages. Cost: the
  Go MCP SDK or an MCP server of gradus's own, and the official SDKs or
  plain `net/http`; no framework. The thinnest.
- **B. A, plus Codex** as a second subscription engine, by `codex exec` or
  its app-server. Cost: one more engine whose flags move, and its tool
  locking still to be proved on `apply_patch`.
- **C. A library in place of the API adapters**: any-llm-go is the one that
  keeps the loop and the state with gradus, streams the tool input, gives
  JSON Schema output and passes the license check. Worth it if native
  providers beyond the two formats are wanted without writing them. Cost: a
  young v0 library, 20 modules, and the old majors of the SDKs under it.
  Genkit, ADK Go, Eino and LangChainGo each fail on at least one of these:
  they run the loop or keep state, they do not stream the tool input, or
  they fail the license check.

What the decision has to settle, whichever it takes:

- The official SDKs or plain `net/http` for the two formats.
- The Go MCP SDK or an MCP server of gradus's own, for Claude Code.
- Which Claude Code versions gradus accepts, and how it says so when the
  learner's is older.
- How gradus starts the engine: its environment (no stray
  `ANTHROPIC_API_KEY`; `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`, or else
  the rule that the model call is the only traffic changes), its working
  directory, and its limits on turns and
  time. For the API adapters, the same in another form: keys and base URLs
  passed explicitly, never left to the SDKs' reading of the environment.
- Whether gradus shows the learner how much of the subscription's window is
  used.
