package sync_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	gosync "sync"
	"testing"
	"time"

	"github.com/IAMichan/atrium/core/internal/store"
)

// idleConn closes the connection when nothing moved in either direction for
// the idle time, the way many reverse proxies and load balancers do.
type idleConn struct {
	net.Conn
	idle  time.Duration
	mu    gosync.Mutex
	timer *time.Timer
}

func newIdleConn(c net.Conn, idle time.Duration) *idleConn {
	ic := &idleConn{Conn: c, idle: idle}
	ic.timer = time.AfterFunc(idle, func() { _ = c.Close() })
	return ic
}

func (c *idleConn) touch() {
	c.mu.Lock()
	c.timer.Reset(c.idle)
	c.mu.Unlock()
}

func (c *idleConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if n > 0 {
		c.touch()
	}
	return n, err
}

func (c *idleConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	if n > 0 {
		c.touch()
	}
	return n, err
}

func (c *idleConn) Close() error { c.timer.Stop(); return c.Conn.Close() }

type idleListener struct {
	net.Listener
	idle time.Duration
}

func (l idleListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return newIdleConn(c, l.idle), nil
}

// TestThroughATLSProxyThatCutsIdleConnections runs two computers through a TLS
// reverse proxy that closes connections after 60 s without traffic. It takes
// about two minutes, so it only runs with ATRIUM_TEST_PROXY=1.
func TestThroughATLSProxyThatCutsIdleConnections(t *testing.T) {
	if os.Getenv("ATRIUM_TEST_PROXY") != "1" {
		t.Skip("slow: set ATRIUM_TEST_PROXY=1")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e := newServer(t, nil)
	up, _ := url.Parse(e.url)
	rp := httputil.NewSingleHostReverseProxy(up)
	rp.FlushInterval = -1
	ts := httptest.NewUnstartedServer(rp)
	ts.Listener = idleListener{ts.Listener, 60 * time.Second}
	ts.StartTLS()
	defer ts.Close()

	pool := x509.NewCertPool()
	pool.AddCert(ts.Certificate())
	tr := http.DefaultTransport.(*http.Transport)
	old := tr.TLSClientConfig
	tr.TLSClientConfig = &tls.Config{RootCAs: pool}
	defer func() { tr.TLSClientConfig = old; tr.CloseIdleConnections() }()
	e.url = ts.URL

	a := newDevice(t, "alpha", "bob")
	b := newDevice(t, "beta", "bob")
	signUp(t, e, a)
	a.sync()
	signIn(t, e, b, pass1)
	b.sync()
	a.eng.Start(ctx) // alpha listens with long polls through the proxy

	waitFor := func(what string, within time.Duration, ok func() bool) time.Duration {
		t.Helper()
		start := time.Now()
		for time.Since(start) < within {
			if ok() {
				return time.Since(start)
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("%s did not arrive within %v", what, within)
		return 0
	}

	b.patch("bob", store.ChatPatch{Pinned: ptr(true)})
	b.sync()
	d := waitFor("the first change", 10*time.Second, func() bool { return a.chat("bob").Pinned })
	t.Logf("first change reached alpha through the proxy after %v", d)

	// Beta now sits idle for longer than the proxy allows; its kept-alive
	// connection is cut. The next push must still work.
	time.Sleep(65 * time.Second)
	b.patch("bob", store.ChatPatch{CustomTitle: ptr("Bobby")})
	b.sync()
	d = waitFor("the change after the idle time", 10*time.Second, func() bool { return a.chat("bob").CustomTitle == "Bobby" })
	t.Logf("change after 65 s idle reached alpha after %v", d)

	// Alpha has been long polling all this time (25 s heartbeats): it is still signed in and current.
	if st := a.eng.Status(ctx); st.State != "up_to_date" {
		t.Errorf("alpha state %q (%s)", st.State, st.Error)
	}
}
