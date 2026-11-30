package mapdata

// maptiles.go — the basemap's tile fetches, counted (0.18.0 D-150): the
// library fetches its own tiles, so the Status window's MAP STATUS could say
// nothing of them. watchpost hands the library its transport - the library's
// own, rebuilt - wrapped to count each host's tries, answers, bytes, and
// when it last answered and failed; a tile the map gave up is a try alone.

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/invariant"
)

// tileFirstByte is the library's own wait for a connection and a tile's
// first byte; tileIdle how long it keeps a connection open between requests.
const (
	tileFirstByte = 10 * time.Second
	tileIdle      = 90 * time.Second
)

// libraryTransport is the transport the library would use by itself: the
// environment's proxy, reached wherever it listens; every other connection
// through the library's dialer, which refuses a private address (go-tuiMaps
// L-10.3); TLS 1.2 and up; HTTP/2; the library's timeouts; reply headers
// capped at 64 KiB, as every client's are (R2I-3).
// TestTheTileTransportMatchesTheLibrarys holds it to the library's source.
func libraryTransport() http.RoundTripper { return libraryTransportVia(http.ProxyFromEnvironment) }

// libraryTransportVia is libraryTransport with its proxy named by proxyOf:
// go-tuiMaps' checked dialer and the proxy function to set beside it, which
// reaches the proxy proxyOf names even at a private address and refuses
// every other (go-tuiMaps L-7.4, watchpost 0.19.0 D-216).
func libraryTransportVia(proxyOf func(*http.Request) (*url.URL, error)) *http.Transport {
	dial, proxy := tuimaps.CheckedDialerFor(proxyOf)
	return &http.Transport{Proxy: proxy, DialContext: dial,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: tileFirstByte,
		ResponseHeaderTimeout: tileFirstByte, IdleConnTimeout: tileIdle, MaxResponseHeaderBytes: tileMaxHeaderBytes, ForceAttemptHTTP2: true}
}

// tileMaxHeaderBytes bounds a tile reply's headers: a tile server's run to a
// kilobyte or two, and Go's own bound is about ten megabytes (R2I-3).
const tileMaxHeaderBytes = 64 << 10

// tileCounter is the tile fetches' counters, by host.
type tileCounter struct {
	mu    sync.Mutex
	hosts map[string]*httpx.HostStats
}

// transport wraps base to count through; a nil counter counts nothing.
func (c *tileCounter) transport(base http.RoundTripper) http.RoundTripper {
	if c == nil {
		return base
	}
	return countingTransport{base: base, count: c}
}

// add applies f to host's counters.
func (c *tileCounter) add(host string, f func(*httpx.HostStats)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hosts == nil {
		c.hosts = map[string]*httpx.HostStats{}
	}
	h, ok := c.hosts[host]
	if !ok {
		h = &httpx.HostStats{Host: host}
		c.hosts[host] = h
	}
	f(h)
}

// stats are the counters as the Status window reads every client's.
func (c *tileCounter) stats() httpx.RequestStats {
	if c == nil {
		return httpx.RequestStats{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var out httpx.RequestStats
	for _, h := range c.hosts {
		out.Hosts = append(out.Hosts, *h)
	}
	return out
}

// forward hands a request to the transport underneath, as a value, so that
// RoundTrip does not call a method of its own name.
var forward = func(rt http.RoundTripper, req *http.Request) (*http.Response, error) { return rt.RoundTrip(req) }

// countingTransport counts each request through it.
type countingTransport struct {
	base  http.RoundTripper
	count *tileCounter
}

func (t countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Hostname()
	t.count.add(host, func(h *httpx.HostStats) { h.Attempts++ })
	res, err := forward(t.base, req)
	if bad := invariant.Check(res != nil || err != nil, "maptiles: the transport gave neither a reply nor an error"); bad != nil {
		return nil, bad
	}
	now := time.Now()
	switch {
	case err != nil && httpx.Abandoned(req.Context()):
		// the map gave the tile up (0.19.0 D-354): a try, and nothing more
	case err != nil || res.StatusCode >= 400:
		t.count.add(host, func(h *httpx.HostStats) { h.LastFail = now })
	case res.StatusCode == http.StatusNotModified:
		t.count.add(host, func(h *httpx.HostStats) { h.NotModified++; h.LastOK = now })
	default:
		t.count.add(host, func(h *httpx.HostStats) { h.Net++; h.LastOK = now })
		res.Body = countedBody(res.Body, func(n int) { t.count.add(host, func(h *httpx.HostStats) { h.BytesNet += int64(n) }) })
	}
	return res, err
}

// countedBody is body with the bytes read through it counted: the reads go
// through a TeeReader whose writer only counts, and Close is the body's own.
func countedBody(body io.ReadCloser, add func(n int)) io.ReadCloser {
	return struct {
		io.Reader
		io.Closer
	}{io.TeeReader(body, byteCounter(add)), body}
}

// byteCounter is a writer that counts what is written to it and keeps none
// of it.
type byteCounter func(n int)

func (c byteCounter) Write(p []byte) (int, error) {
	c(len(p))
	return len(p), nil
}
