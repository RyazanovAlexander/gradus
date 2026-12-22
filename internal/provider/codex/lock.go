package codex

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// LeastVersion is the oldest Codex gradus accepts: the one its lock was probed on. There is no
// upper bound: a later release that renames a switch of the lock fails on it (--strict-config),
// and one that gives the model another tool is stopped when the model uses it (entry 27).
const LeastVersion = "0.174.0"

// serverName is the name gradus's MCP server is given in Codex's configuration, which names the
// namespace of its tools.
const serverName = "gradus"

// disabled are the features of Codex switched off by name: its shell and its sessions of
// commands, goals, agents, apps, plugins, hooks, memories, images, the browser and the computer,
// the suggestion of tools to install, sleeping, the installing of skills' servers, the snapshot of
// the shell and the dependencies of the workspace. An unknown name fails Codex, so a release that
// renames one refuses the call instead of leaving it on.
var disabled = []string{
	"shell_tool", "unified_exec", "goals", "multi_agent", "multi_agent_v2", "apps", "plugins", "hooks",
	"memories", "image_generation", "view_image", "browser_use", "computer_use", "tool_suggest",
	"sleep_tool", "skill_mcp_dependency_install", "shell_snapshot", "workspace_dependencies",
	"remote_plugin", "in_app_browser",
}

// args are Codex's flags (entry 27): one turn with a stream of events and no session kept; no
// configuration or rules of the user, and any key of the configuration it does not know refused;
// a sandbox that writes nothing and no prompts for permission; gradus's system prompt from its
// file and the model from gradus's catalog, which gives it no shell and no editing of files; no
// web search, no instructions of Codex's own, of the project, of skills or of agents; no updates,
// analytics or feedback; its databases and logs in the call's folder; gradus's MCP server, its
// tools allowed by name and approved, and no server at all for a call with no tools; the features
// switched off; the prompt on stdin.
func (e *Engine) args(f files, tools, server []string) []string {
	args := []string{
		"exec", "--json", "--ephemeral", "--skip-git-repo-check",
		"--ignore-user-config", "--ignore-rules", "--strict-config",
		"--sandbox", "read-only",
		"-m", e.model,
	}
	config := []string{
		`approval_policy="never"`,
		`web_search="disabled"`,
		"model_instructions_file=" + quote(f.system),
		"model_catalog_json=" + quote(f.catalog),
		"include_permissions_instructions=false",
		"include_apps_instructions=false",
		"include_collaboration_mode_instructions=false",
		"include_environment_context=false",
		"project_doc_max_bytes=0",
		"skills.bundled.enabled=false",
		"skills.include_instructions=false",
		"agents.enabled=false",
		"tools.experimental_request_user_input.enabled=false",
		"check_for_update_on_startup=false",
		"analytics.enabled=false",
		"feedback.enabled=false",
		"sqlite_home=" + quote(f.state),
		"log_dir=" + quote(f.state),
	}
	if len(tools) > 0 {
		config = append(config, "mcp_servers."+serverName+"="+mcpServer(tools, server, e.timeout))
	}
	for _, c := range config {
		args = append(args, "-c", c)
	}
	for _, feature := range disabled {
		args = append(args, "--disable", feature)
	}
	return append(args, "-")
}

// mcpServer is gradus's MCP server as Codex's configuration gives it, a table of TOML: the command
// it starts and speaks to over stdio, server, with the arguments of the call, which name the course
// and the call the server builds its tools for (entry 32); required to start; the tools of the
// request alone enabled; their calls approved, since no one is asked; and each waited for as long as
// the call of the model, timeout, rather than Codex's minute: run is ended first by its own
// limit, its kit's teacher.yaml's (DECISIONS.md, entry 31).
func mcpServer(tools, server []string, timeout time.Duration) string {
	return "{command=" + quote(server[0]) +
		",args=" + quoteList(server[1:]) +
		",required=true" +
		`,default_tools_approval_mode="approve"` +
		",tool_timeout_sec=" + strconv.FormatInt(int64(timeout.Seconds()), 10) +
		",enabled_tools=" + quoteList(tools) + "}"
}

// quote is a string of TOML: a string of JSON is one, its escapes among TOML's own.
func quote(s string) string {
	out, _ := json.Marshal(s)
	return string(out)
}

// quoteList is an array of strings of TOML.
func quoteList(list []string) string {
	quoted := make([]string, len(list))
	for i, s := range list {
		quoted[i] = quote(s)
	}
	return "[" + strings.Join(quoted, ",") + "]"
}

// catalogModel is the model as gradus describes it to Codex, in the catalog that replaces Codex's
// own: the fields Codex requires and the instructions it falls back to, which gradus's file
// replaces. What it leaves out stays off: the tool that edits files, the mode in which the model
// writes code to call its tools, the tools a model of the catalog may try; its shell is disabled.
// A field a later release adds takes Codex's default.
type catalogModel struct {
	Slug                     string           `json:"slug"`
	DisplayName              string           `json:"display_name"`
	SupportedReasoningLevels []reasoningLevel `json:"supported_reasoning_levels"`
	ShellType                string           `json:"shell_type"`
	Visibility               string           `json:"visibility"`
	SupportedInAPI           bool             `json:"supported_in_api"`
	Priority                 int              `json:"priority"`
	SupportVerbosity         bool             `json:"support_verbosity"`
	TruncationPolicy         truncationPolicy `json:"truncation_policy"`
	ExperimentalTools        []string         `json:"experimental_supported_tools"`
	BaseInstructions         string           `json:"base_instructions"`
}

type reasoningLevel struct {
	Effort      string `json:"effort"`
	Description string `json:"description"`
}

type truncationPolicy struct {
	Mode  string `json:"mode"`
	Limit int    `json:"limit"`
}

// catalog is the catalog of the call: the model alone.
func catalog(model string) []byte {
	entry := catalogModel{
		Slug:                     model,
		DisplayName:              model,
		SupportedReasoningLevels: []reasoningLevel{},
		ShellType:                "disabled",
		Visibility:               "list",
		SupportedInAPI:           true,
		Priority:                 1,
		TruncationPolicy:         truncationPolicy{Mode: "tokens", Limit: 10000},
		ExperimentalTools:        []string{},
		BaseInstructions:         "The instructions of this conversation are given in their own file.",
	}
	out, _ := json.Marshal(map[string][]catalogModel{"models": {entry}})
	return out
}

// passed are the variables of the learner's environment the engine is given, unchanged and never
// read by gradus (entry 27): where to find programs and its own sign-in, the locale, the learner's
// proxy and certificates — Codex's own and those of Node, which starts it when it is installed by
// npm —, the folder of temporary files and the user's name. Nothing else of the environment
// reaches it: not a key or a base URL, which would win over the plan or send the call elsewhere.
var passed = map[string]bool{
	"PATH":       true,
	"HOME":       true,
	"CODEX_HOME": true,
	"LANG":       true,
	"TMPDIR":     true,
	"USER":       true,
	"LOGNAME":    true,

	"HTTPS_PROXY": true, "https_proxy": true,
	"HTTP_PROXY": true, "http_proxy": true,
	"NO_PROXY": true, "no_proxy": true,
	"ALL_PROXY": true, "all_proxy": true,

	"SSL_CERT_FILE":       true,
	"SSL_CERT_DIR":        true,
	"NODE_EXTRA_CA_CERTS": true,
}

// engineEnv is the engine's environment: the passed variables of environ that are set, as they
// are, and the locale's. Codex's traffic is switched off by its configuration, not by variables.
func engineEnv(environ []string) []string {
	return engine.Env(environ, passed, "LC_", nil)
}
