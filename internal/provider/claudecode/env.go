package claudecode

import (
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// passed are the variables of the learner's environment the engine is given, unchanged and never
// read by gradus (DECISIONS.md, entry 27): where to find programs and its own sign-in, the locale,
// the learner's proxy and certificates, the folder of temporary files and the user's name. Nothing
// else of the environment reaches it: not a key, a base URL or a token, which would win over the
// subscription or send the call elsewhere.
var passed = map[string]bool{
	"PATH":              true,
	"HOME":              true,
	"CLAUDE_CONFIG_DIR": true,
	"LANG":              true,
	"TMPDIR":            true,
	"USER":              true,
	"LOGNAME":           true,

	"HTTPS_PROXY": true, "https_proxy": true,
	"HTTP_PROXY": true, "http_proxy": true,
	"NO_PROXY": true, "no_proxy": true,
	"ALL_PROXY": true, "all_proxy": true,

	"NODE_EXTRA_CA_CERTS": true,
	"SSL_CERT_FILE":       true,
}

// passedPrefix is that of the variables of the locale, LC_ALL and LC_CTYPE among them.
const passedPrefix = "LC_"

// switches turn off what Claude Code sends besides the call of the model: usage metrics, error
// reports, updates, feature flags, the marketplace's auto-install and the MCP servers of
// claude.ai. The first covers the rest today; each is set on its own, so that a release that
// narrows it changes nothing (entry 27).
var switches = []string{
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
	"DISABLE_TELEMETRY=1",
	"DISABLE_ERROR_REPORTING=1",
	"DISABLE_AUTOUPDATER=1",
	"CLAUDE_CODE_DISABLE_FEATURE_FLAGS=1",
	"CLAUDE_CODE_DISABLE_OFFICIAL_MARKETPLACE_AUTOINSTALL=1",
	"ENABLE_CLAUDEAI_MCP_SERVERS=false",
}

// engineEnv is the engine's environment: the passed variables of environ that are set, as they
// are, then the switches, and how long a call of gradus's tool is waited for: as long as the call of
// the model, timeout, so that run is ended by its own limit, its kit's teacher.yaml's
// (DECISIONS.md, entry 31), rather than by the engine.
func engineEnv(environ []string, timeout time.Duration) []string {
	return append(engine.Env(environ, passed, passedPrefix, switches), "MCP_TOOL_TIMEOUT="+strconv.FormatInt(timeout.Milliseconds(), 10))
}
