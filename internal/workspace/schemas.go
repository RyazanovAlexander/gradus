package workspace

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/schema"
)

// compiled is a tool's schema, read once, and as the model is given it.
type compiled struct {
	schema  *schema.Schema
	compact json.RawMessage
}

// compile reads a schema of the package: one that cannot be read is a fault of gradus, found by its
// first test.
func compile(name string, raw []byte) compiled {
	s, err := schema.Parse(raw)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", name, err))
	}
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", name, err))
	}
	return compiled{s, out.Bytes()}
}

var (
	//go:embed write_file.json
	rawWrite []byte
	//go:embed read_file.json
	rawRead []byte
	//go:embed run.json
	rawRun []byte

	writeSchema = compile(WriteName, rawWrite)
	readSchema  = compile(ReadName, rawRead)
	runSchema   = compile(RunName, rawRun)
)
