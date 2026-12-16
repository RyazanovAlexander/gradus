package container

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
)

// The bridge (entries 35 and 41): the container has no network, and no port of it is reached from
// the machine, so gradus reaches the kit's web interface by the kit's relay, a command of its image
// whose standard input and output it joins to the interface, run by `docker exec --interactive`
// for each connection, as the container's user: a program the image has for its own interface, such
// as the Node of code-server with a script of a few lines to its socket. gradus brings no program
// into the container for it, nothing of the container reaches the machine's file system, and only
// Docker's API is used. Each connection is a relay, a process of docker on the machine and one of
// the relay in the container, and the transport keeps those it opened, as an HTTP client keeps its
// own.

// Connections the bridge keeps: a browser asks for six at once of an origin, and each kept is a relay
// of some tens of MB in the container — one of Node is about 45 —, so no more than that are kept,
// and none longer than a while unused.
const (
	keptRelays    = 6
	keptRelayIdle = 90 * time.Second
)

// closeGrace is how long a relay whose connection was closed has to end by itself, its input ended,
// before docker exec is interrupted; a variable, so that a test need not wait as long.
var closeGrace = 2 * time.Second

// errStopped is a connection asked of a container that is stopping or gone.
var errStopped = errors.New("the container of the course is stopping")

// transport is the HTTP transport of the bridge to the kit's web interface in the container: each of its
// connections a relay, the address it is given never used; the answers passed as they are, with no
// compression of its own.
func (m *Manager) transport(b *box) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return m.dial(ctx, b)
		},
		MaxIdleConnsPerHost: keptRelays,
		IdleConnTimeout:     keptRelayIdle,
		DisableCompression:  true,
	}
}

// relay opens a connection to the kit's web interface in the container, a relay, unless the container is stopping
// or gradus is; the manager waits for its process when gradus stops.
func (m *Manager) relay(_ context.Context, b *box) (net.Conn, error) {
	m.mu.Lock()
	if m.closed || b.ended || b.stopping {
		m.mu.Unlock()
		return nil, errStopped
	}
	m.running.Add(1)
	m.mu.Unlock()
	// The relay lives as long as its connection, not the request it was opened for: it ends with the
	// container.
	conn, err := openRelay(b.ctx, m.cli, b.name, b.kit.Container.Relay, m.running.Done)
	if err != nil {
		m.running.Done()
		return nil, err
	}
	return conn, nil
}

// relayConn is a connection through a relay: what is written goes to its standard input, what is
// read comes from its standard output, both pipes of gradus's own, so that their deadlines hold.
type relayConn struct {
	name   string
	in     *os.File
	out    *os.File
	cancel context.CancelFunc
	// exited is closed once the process of docker has ended.
	exited  chan struct{}
	closing sync.Once
}

// openRelay starts the relay, the kit's command, in the named container, which ends with ctx; done
// is called once its process has ended.
func openRelay(ctx context.Context, cli docker.CLI, name string, relay []string, done func()) (*relayConn, error) {
	ctx, cancel := context.WithCancel(ctx)
	cmd, err := cli.Command(ctx, nil, append([]string{"exec", "--interactive", name}, relay...)...)
	if err != nil {
		cancel()
		return nil, err
	}
	inRead, inWrite, err := os.Pipe()
	if err != nil {
		cancel()
		return nil, err
	}
	outRead, outWrite, err := os.Pipe()
	if err != nil {
		cancel()
		_ = inRead.Close()
		_ = inWrite.Close()
		return nil, err
	}
	cmd.Stdin = inRead
	cmd.Stdout = outWrite
	err = cmd.Start()
	// The process has its own copies of its ends, or there is no process.
	_ = inRead.Close()
	_ = outWrite.Close()
	if err != nil {
		cancel()
		_ = inWrite.Close()
		_ = outRead.Close()
		return nil, err
	}
	c := &relayConn{name: name, in: inWrite, out: outRead, cancel: cancel, exited: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		cancel()
		close(c.exited)
		done()
	}()
	return c, nil
}

func (c *relayConn) Read(p []byte) (int, error)  { return c.out.Read(p) }
func (c *relayConn) Write(p []byte) (int, error) { return c.in.Write(p) }

// Close closes both pipes, which ends the relay's input and so the relay; one that has not ended by
// closeGrace is interrupted.
func (c *relayConn) Close() error {
	err := net.ErrClosed
	c.closing.Do(func() {
		err = errors.Join(c.in.Close(), c.out.Close())
		timer := time.AfterFunc(closeGrace, c.cancel)
		go func() {
			<-c.exited
			timer.Stop()
		}()
	})
	return err
}

func (c *relayConn) LocalAddr() net.Addr  { return relayAddr("gradus") }
func (c *relayConn) RemoteAddr() net.Addr { return relayAddr(c.name) }

func (c *relayConn) SetDeadline(t time.Time) error {
	return errors.Join(c.out.SetReadDeadline(t), c.in.SetWriteDeadline(t))
}

func (c *relayConn) SetReadDeadline(t time.Time) error  { return c.out.SetReadDeadline(t) }
func (c *relayConn) SetWriteDeadline(t time.Time) error { return c.in.SetWriteDeadline(t) }

// relayAddr is an end of a relay: gradus, or the container.
type relayAddr string

func (a relayAddr) Network() string { return "docker-exec" }
func (a relayAddr) String() string  { return string(a) }
