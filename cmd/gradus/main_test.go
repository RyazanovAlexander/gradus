package main

import (
	"bytes"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
)

func TestATakenPortIsNamed(t *testing.T) {
	taken, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = taken.Close() })
	port := strconv.Itoa(taken.Addr().(*net.TCPAddr).Port)

	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"-port", port}, &stdout, &stderr); code != exitError {
		t.Fatalf("the exit code is %d, want %d", code, exitError)
	}
	if want := "port " + port + " is taken"; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr is %q, want it to say %q", stderr.String(), want)
	}
}

func TestArguments(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
	}{
		{[]string{"-port", "x"}, exitUsage, "invalid value"},
		{[]string{"-host", "0.0.0.0"}, exitUsage, "flag provided but not defined"},
		{[]string{"serve"}, exitUsage, "takes no arguments"},
		{[]string{"-port", "70000"}, exitUsage, "from 0 to 65535"},
		{[]string{"-port", "-1"}, exitUsage, "from 0 to 65535"},
		{[]string{"-h"}, exitOK, "-port"},
		{[]string{"-h"}, exitOK, "-courses"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), c.args, &stdout, &stderr); code != c.code {
			t.Errorf("%q: the exit code is %d, want %d", c.args, code, c.code)
		}
		if !strings.Contains(stderr.String(), c.stderr) {
			t.Errorf("%q: stderr is %q, want it to contain %q", c.args, stderr.String(), c.stderr)
		}
	}
}
