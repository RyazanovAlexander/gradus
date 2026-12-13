//go:build docker

package docker

import (
	"context"
	"testing"
)

// The tests with Docker run on a machine whose daemon answers: `just ci-image`, in the dev container
// and in the job "Course image" of CI.

func TestTheDaemonAnswers(t *testing.T) {
	probe := CLI{}.Probe(context.Background())
	if probe.Status != OK {
		t.Fatalf("Docker does not answer: %s, %s", probe.Status, probe.Detail)
	}
	exists, err := CLI{}.ImageExists(context.Background(), "gradus-course:no-such-image")
	if err != nil || exists {
		t.Errorf("an image that is not there: %v, %v", exists, err)
	}
}
