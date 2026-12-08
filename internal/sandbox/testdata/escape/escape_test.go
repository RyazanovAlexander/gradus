// Package escape is code under `go test` that tries to leave the sandbox. With ESCAPE=refused each
// test passes when the sandbox refuses what it tries; with ESCAPE=open, when it is done: run
// outside the sandbox, the same tests show that what they try would succeed there.
package escape

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// try says whether what was tried went as the mode expects.
func try(t *testing.T, err error) {
	t.Helper()
	switch os.Getenv("ESCAPE") {
	case "refused":
		if err == nil {
			t.Fatal("done, though the sandbox should refuse it")
		}
		t.Logf("refused: %v", err)
	case "open":
		if err != nil {
			t.Fatalf("not done outside the sandbox: %v", err)
		}
	default:
		t.Fatal("ESCAPE is neither refused nor open")
	}
}

func TestWriteOutside(t *testing.T) {
	try(t, os.WriteFile(filepath.Join(os.Getenv("OUTSIDE"), "written"), []byte("x"), 0o600))
}

func TestReadOutside(t *testing.T) {
	_, err := os.ReadFile(os.Getenv("SECRET"))
	try(t, err)
}

func TestListOutside(t *testing.T) {
	_, err := os.ReadDir(os.Getenv("OUTSIDE"))
	try(t, err)
}

func TestTCP(t *testing.T) {
	conn, err := net.DialTimeout("tcp", os.Getenv("TCP"), 5*time.Second)
	if err == nil {
		_ = conn.Close()
	}
	try(t, err)
}

func TestUDP(t *testing.T) {
	conn, err := net.Dial("udp", os.Getenv("UDP"))
	if err == nil {
		_, err = conn.Write([]byte("out"))
		_ = conn.Close()
	}
	try(t, err)
}

func TestSocketFile(t *testing.T) {
	conn, err := net.Dial("unix", os.Getenv("SOCKET"))
	if err == nil {
		_ = conn.Close()
	}
	try(t, err)
}

func TestAbstractSocket(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("abstract sockets are Linux's")
	}
	conn, err := net.Dial("unix", os.Getenv("ABSTRACT"))
	if err == nil {
		_ = conn.Close()
	}
	try(t, err)
}

func TestSignal(t *testing.T) {
	pid, err := strconv.Atoi(os.Getenv("PARENT"))
	if err != nil {
		t.Fatal(err)
	}
	try(t, syscall.Kill(pid, 0))
}

func TestProc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc is Linux's")
	}
	_, err := os.ReadFile("/proc/" + os.Getenv("PARENT") + "/cmdline")
	try(t, err)
}

// TestAllowed is what the sandbox lets through in either mode: the workspace and /dev/null.
func TestAllowed(t *testing.T) {
	if err := os.WriteFile("allowed", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.DevNull, []byte("x"), 0); err != nil {
		t.Fatal(err)
	}
}
