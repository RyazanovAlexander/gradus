package toolset

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// maxAnswer is the most of gradus's answer to a run that is read: the end of the output a Result
// keeps, escaped in JSON, and the rest.
const maxAnswer = 1 << 20

// Remote is run's way to the container of the course in the folder in gradus mcp: gradus's own API at
// its address, gradus, `POST /api/courses/{id}/run` with the command and its folder, which gradus
// checks again and runs in the course's container, and answers with how it ended, or why it did not
// run. gradus mcp, which an engine starts, keeps no container, and is not given the learner's
// environment, which says where Docker is. The request ends with the context it is sent in, the call
// of the tool; it never goes through a proxy, the address being the loopback's. It brings gradus's
// token, read from its file beside the course's folder for each command (DECISIONS.md, entry 46): the
// engine, which starts gradus mcp, is given it nowhere — not in the arguments, which every user of the
// machine reads, nor in its own environment.
func Remote(gradus, folder string) workspace.Exec {
	client := &http.Client{Transport: &http.Transport{Proxy: nil, DisableCompression: true}}
	endpoint := strings.TrimSuffix(gradus, "/") + "/api/courses/" + url.PathEscape(filepath.Base(folder)) + "/run"
	return func(ctx context.Context, dir string, argv []string) (container.Result, error) {
		key, err := token.Read(filepath.Dir(folder))
		if err != nil {
			// Why names a folder of the learner's, which the model has no need of.
			return container.Result{}, errors.New("the file of gradus's token, beside the courses, cannot be read")
		}
		body, err := json.Marshal(workspace.RunInput{Command: argv, Dir: dir})
		if err != nil {
			return container.Result{}, err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return container.Result{}, err
		}
		request.Header.Set("Content-Type", "application/json")
		key.Authorize(request.Header)
		response, err := client.Do(request)
		if err != nil {
			if ctx.Err() != nil {
				return container.Result{}, ctx.Err()
			}
			return container.Result{}, fmt.Errorf("gradus, which runs it, did not answer: %w", err)
		}
		defer func() { _ = response.Body.Close() }()
		answer, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
		if err != nil {
			return container.Result{}, fmt.Errorf("gradus's answer was cut off: %w", err)
		}
		if response.StatusCode != http.StatusOK {
			var refused struct {
				Error string `json:"error"`
			}
			if json.Unmarshal(answer, &refused) == nil && refused.Error != "" {
				return container.Result{}, errors.New(refused.Error)
			}
			return container.Result{}, fmt.Errorf("gradus answered %s", response.Status)
		}
		var res container.Result
		if err := json.Unmarshal(answer, &res); err != nil {
			return container.Result{}, fmt.Errorf("gradus's answer is no run's: %w", err)
		}
		return res, nil
	}
}
