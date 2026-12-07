# gradus — quality

How the quality of the code is held: the checks, where they run, and where
their results are read. The steps that end every task are in
[AGENTS.md](../AGENTS.md), "Finishing a task"; this document is what those
steps rely on. Why it is set up this way is entry 20 of
[DECISIONS.md](DECISIONS.md).

## The idea

The code is written mostly by coding agents, and the owner reviews it. Three
layers keep that review small:

1. **Local checks** — `just check` in the dev container, before anything is
   shown to the owner.
2. **A review by a model** — `/code-review high`, one round, after the checks
   are green.
3. **CI and the services** — the same checks again on every pull request, and
   the analyses that need the whole repository or its history.

What can run locally runs first: CI confirms, it does not find.

## Local checks

The recipes of the [justfile](../justfile). `just check` runs the four `ci-`
recipes and then `mockup-test`, below the table; `just fmt` formats the code.

| Recipe | What it runs | It fails when |
|---|---|---|
| `ci-lint` | golangci-lint by [.golangci.yml](../.golangci.yml): errcheck, govet, ineffassign, staticcheck, unused, errorlint, misspell, nolintlint, unconvert; the formatters gofmt and goimports | a linter reports, or a formatter would rewrite a file |
| `ci-test` | `go test -race`, with the coverage of every package written to `coverage/go.out` | a test fails or the race detector reports |
| `ci-vuln` | govulncheck | the code reaches a symbol with a known vulnerability, in a dependency or in Go's standard library |
| `ci-licenses` | go-licenses | a package the binary is built from carries a license outside `ALLOWED_LICENSES` of the justfile |

A `//nolint` names its linter and gives its reason, or `nolintlint` fails.

Until the first Go code there is no `go.mod`, and each recipe says that it has
nothing to check and passes. The checks run in the module at the root: Go
code without a `go.mod` there fails every recipe, and the Go analysis of
CodeQL, rather than passing unchecked.

**In `check` and not in CI: the mockup's runtime.** `tools/mockup/` is the one
code that is not Go: a server and a runtime, in JavaScript with no package,
that draw the interface mockup of `draft/mockup/` in a browser (`just
mockup`). `just mockup-test` runs their tests by Node's own test runner, and
`just check` runs it after the four `ci-` recipes. Node is in the dev
container and not in the toolchain stage, and CI calls the `ci-` recipes one
by one, so CI does not run these tests; CodeQL does not read JavaScript here,
and Codecov sees no coverage of it. Where there is no Node the recipe fails
rather than passing with nothing run. Whether CI should run it is entry 23 of
[DECISIONS.md](DECISIONS.md).

## CI

Three workflows in `.github/workflows/`.

| Workflow | Check | What it does | When |
|---|---|---|---|
| `ci.yml` | Secrets | gitleaks over the whole history of the commit | pull request, push to `main` |
| `ci.yml` | Go | builds the toolchain stage of `.devcontainer/Dockerfile` and runs `ci-lint`, `ci-test`, `ci-vuln` and `ci-licenses` in it, a step each | pull request, push to `main` |
| `ci.yml` | Coverage | sends `coverage/go.out` to Codecov | after Go, when the tests passed and wrote a profile |
| `ci.yml` | Dev container | builds the whole image of `.devcontainer/Dockerfile`, both stages | pull request, push to `main`; the build runs once for each content of the Dockerfile |
| `codeql.yml` | analyze (actions), analyze (go) | CodeQL with the `security-extended` queries over the workflows and over the Go code | pull request, push to `main` |
| `scorecard.yml` | Scorecard | OpenSSF Scorecard, published | push to `main`, weekly |

CI runs the Go checks in the image the dev container is built from, so a check
that is green in the container is green in CI unless the code differs. The job
Go keeps Go's module and build caches and golangci-lint's between runs; the
toolchain stage itself is built on every run.

## The services

| Service | What it holds | Where its result is read |
|---|---|---|
| Codecov | the status `codecov/patch`: at least 90 % of a pull request's changed lines are covered ([.github/codecov.yml](../.github/codecov.yml)); the coverage of the whole only informs | the pull request; the Coverage badge |
| SonarCloud | automatic analysis of merged code: bugs, code smells, security hotspots, duplication; [.sonarcloud.properties](../.sonarcloud.properties) leaves out `draft/`, the files of a design canvas | [New Code](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus); its badges |
| CodeQL | alerts of code scanning | the Security tab; `gh api 'repos/RyazanovAlexander/gradus/code-scanning/alerts?state=open'` |
| OpenSSF Scorecard | the security practices of the repository itself: pinned dependencies, token permissions, branch protection | the same alerts; its badge |
| Dependabot | pull requests that raise the actions, the base image and, from the first Go code, the Go modules ([.github/dependabot.yml](../.github/dependabot.yml)) | pull requests |

SonarCloud, CodeQL and Scorecard judge code that is already merged or already
pushed, so their findings arrive after a task. Step 8 of "Finishing a task"
closes them before the next task starts.

Scorecard also judges what no change of code closes: the age of the
repository, how many people review a change, a badge it has not applied for.
Such an alert is the owner's to dismiss on GitHub, with its reason; an agent
names it in its report and neither works around it nor dismisses it.

## Versions

Each version has one home, and is raised there.

| What | Where it is pinned | Who raises it |
|---|---|---|
| Base image | `FROM` of `.devcontainer/Dockerfile`, by tag and digest | Dependabot |
| Go, just, golangci-lint, Node.js, gh | an `ARG` of `.devcontainer/Dockerfile`, with a sha256 for each architecture's archive | by hand |
| gopls, Claude Code | an `ARG` of `.devcontainer/Dockerfile`; `go install` and `npm install` fetch them at that version, checked by the Go checksum database and the npm registry's hash | by hand |
| VS Code extensions | `.devcontainer/devcontainer.json`; the Claude Code extension and `CLAUDE_CODE_VERSION` move together | by hand |
| govulncheck, go-licenses | the justfile; `go run` fetches them at that version, checked by the Go checksum database | by hand |
| gitleaks, the Codecov CLI | `.github/workflows/ci.yml`, with a sha256 | by hand |
| Actions | the workflows, by SHA with the version beside it | Dependabot |
| Go modules | `go.mod` | Dependabot, once its entry is added with the first Go code |

CodeQL builds the Go code with the Go of the Dockerfile: `codeql.yml` reads
`GO_VERSION` and `GO_SHA256_AMD64` from it, so raising Go there raises it
everywhere.

## With the first Go code

- `go.mod` is at the root of the repository: the checks and CodeQL run in the
  root's module.
- `.github/dependabot.yml` gets the ecosystem `gomod` for the directory `/`,
  with the schedule and the cooldown of the others; `ci-lint` fails until it
  has it.
- The README gets the badge of the Go version, which reads `go.mod`:
  `[![Go version](https://img.shields.io/github/go-mod/go-version/RyazanovAlexander/gradus)](go.mod)`.

## Outside the repository

What the files above assume about GitHub and the services. It is set by the
owner, not by a file here.

- **Codecov** has the repository enabled. The upload uses OIDC and needs no
  token.
- **SonarCloud** has the project `RyazanovAlexander_gradus` with automatic
  analysis.
- **Code scanning** stays on advanced setup: with the default setup on, GitHub
  disables `codeql.yml`.
- **Private vulnerability reporting** is on: [SECURITY.md](../SECURITY.md)
  sends a report there.
- **A ruleset of `main`** requires a pull request and the checks `Secrets`,
  `Go`, `Dev container`, `analyze (actions)`, `analyze (go)` and, once it has
  come on a pull request, `codecov/patch`.
