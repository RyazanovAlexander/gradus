package claudecode

import (
	"slices"
	"testing"
	"time"
)

// The engine waits for a call of gradus's tool as long as for the call of the model.
func TestTheToolsAreWaitedForAsLongAsTheCall(t *testing.T) {
	if env := engineEnv(nil, 7*time.Minute); !slices.Contains(env, "MCP_TOOL_TIMEOUT=420000") {
		t.Errorf("the environment %q does not wait for a tool 7 minutes", env)
	}
}
