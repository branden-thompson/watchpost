package httpx

// Quality pass Q0 (03-architecture-design/quality-pass-plan.md §2.1): the
// request counters the [S] modal, the plain report (--verbose) and every
// diagnostic dump read. Since launch, keyed by host — never by URL, so a
// key can never carry a secret path segment (red-team IS-7).

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func hostStats(t *testing.T, st RequestStats, host string) HostStats {
	t.Helper()
	for _, h := range st.Hosts {
		if h.Host == host {
			return h
		}
	}
	t.Fatalf("no stats for host %q in %+v", host, st.Hosts)
	return HostStats{}
}

func TestRequestStatsCountByHost(t *testing.T) {
	srv, _ := cacheServer(t, "max-age=60", 200, 0)
	dead, _ := cacheServer(t, "", 404, 0)
	c := newCached(t, "")
	ctx := context.Background()
	for range 2 {
		if _, err := c.GetJSON(ctx, srv.URL+"/a", nil); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := c.GetJSON(ctx, dead.URL+"/x", nil); err == nil {
			t.Fatal("404 must error")
		}
	}
	st := c.RequestStats()
	if st.Uptime <= 0 {
		t.Fatalf("uptime must run from launch, got %v", st.Uptime)
	}
	h := hostStats(t, st, "127.0.0.1") // both servers are loopback: one slot
	if h.Attempts != 2 || h.Net != 1 || h.Cache != 1 || h.Neg != 1 {
		t.Fatalf("expected 2 attempts / 1 net / 1 cache hit / 1 negative hit, got %+v", h)
	}
	if h.BytesNet != int64(len(`{"n":1}`)) {
		t.Fatalf("BytesNet must be the network body size, got %d", h.BytesNet)
	}
	if cs := c.CacheStats(); cs.Negative != 1 || cs.Entries != 1 {
		t.Fatalf("CacheStats reports both tiers' sizes, got %+v", cs)
	}
	for _, hs := range st.Hosts {
		if strings.ContainsAny(hs.Host, "/?") {
			t.Fatalf("a counter key must be a host, never a URL: %q", hs.Host)
		}
	}
}

func TestRequestStatsCountEveryAttempt(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c, err := New(Config{UserAgent: "t (t@example.com)", RatePerSec: 1000, RetryBase: 1, MaxRetries: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetJSON(context.Background(), srv.URL+"/r", nil); err != nil {
		t.Fatal(err)
	}
	h := hostStats(t, c.RequestStats(), "127.0.0.1")
	if h.Attempts != 3 || h.Net != 1 {
		t.Fatalf("retries count as attempts, one net success: got %+v", h)
	}
}

func TestRequestStatsSlotsOverflowToOther(t *testing.T) {
	var s reqStats
	for i := range MaxStatHosts + 3 {
		s.add(fmt.Sprintf("host%d.example", i), func(h *HostStats) { h.Attempts++ })
	}
	st := s.snapshot()
	if len(st.Hosts) != MaxStatHosts+1 {
		t.Fatalf("expected %d host slots + other, got %d", MaxStatHosts, len(st.Hosts))
	}
	last := st.Hosts[len(st.Hosts)-1]
	if last.Host != OtherHost || last.Attempts != 3 {
		t.Fatalf("hosts beyond the fixed slots fold into %q: got %+v", OtherHost, last)
	}
}

func TestRequestStatsBusiestFirstOtherLast(t *testing.T) {
	var s reqStats
	s.add("quiet.example", func(h *HostStats) { h.Attempts++ })
	s.add("busy.example", func(h *HostStats) { h.Attempts += 5 })
	for i := range MaxStatHosts + 2 {
		s.add(fmt.Sprintf("h%d", i), func(h *HostStats) { h.Attempts += 10 }) // overflow lands in other with the biggest count
	}
	st := s.snapshot()
	if st.Hosts[0].Host != "h0" || st.Hosts[len(st.Hosts)-1].Host != OtherHost {
		t.Fatalf("busiest first, other last regardless of count: %+v", st.Hosts)
	}
}

func TestMergeRequestStats(t *testing.T) {
	a := RequestStats{Uptime: 10, Hosts: []HostStats{{Host: "x", Attempts: 1, Net: 1, BytesNet: 5}}}
	b := RequestStats{Uptime: 20, Hosts: []HostStats{{Host: "x", Attempts: 2, Cache: 1}, {Host: "y", Attempts: 1}}}
	m := MergeRequestStats(a, b)
	if m.Uptime != 20 {
		t.Fatalf("merged uptime is the longest, got %v", m.Uptime)
	}
	x := hostStats(t, m, "x")
	if x.Attempts != 3 || x.Net != 1 || x.Cache != 1 || x.BytesNet != 5 {
		t.Fatalf("host rows sum field by field, got %+v", x)
	}
	if hostStats(t, m, "y").Attempts != 1 {
		t.Fatal("a host in one input survives the merge")
	}
}

func TestRequestStatsSeeHTTP2AndTLSHandshakes(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=60")
		_, _ = w.Write([]byte(`{}`))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	c := newCached(t, "")
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	c.http.Transport.(*http.Transport).TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	if _, err := c.GetJSON(context.Background(), srv.URL+"/h2", nil); err != nil {
		t.Fatal(err)
	}
	h := hostStats(t, c.RequestStats(), "127.0.0.1")
	if h.H2 != 1 || h.TLSHandshakes != 1 {
		t.Fatalf("one h2 response over one TLS handshake expected, got %+v", h)
	}
}

// TestAHostSaysWhenItLastAnsweredAndFailed is 0.18.0 D-150: each host keeps
// when it last answered and when it last failed - a failure after the answer
// is how it is doing now - and a merge keeps the later of each.
func TestAHostSaysWhenItLastAnsweredAndFailed(t *testing.T) {
	var fail atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c, err := New(Config{UserAgent: "t (t@example.com)", RatePerSec: 1000, RetryBase: 1, MaxRetries: 0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetJSON(context.Background(), srv.URL+"/ok", nil); err != nil {
		t.Fatal(err)
	}
	ok := hostStats(t, c.RequestStats(), "127.0.0.1")
	if ok.LastOK.IsZero() || !ok.LastFail.IsZero() {
		t.Fatalf("after an answer: %+v", ok)
	}
	fail.Store(true)
	_, _ = c.GetJSON(context.Background(), srv.URL+"/down", nil)
	down := hostStats(t, c.RequestStats(), "127.0.0.1")
	// A failure in the answer's clock tick is "failing now": Windows' clock
	// gives the two one time (0.19.6 A-96, A-103).
	if down.LastFail.IsZero() || down.LastFail.Before(down.LastOK) || !down.LastOK.Equal(ok.LastOK) {
		t.Fatalf("after a failure: %+v; want it failing now, its last answer kept", down)
	}
	merged := MergeRequestStats(RequestStats{Hosts: []HostStats{{Host: "h", LastOK: ok.LastOK}}}, RequestStats{Hosts: []HostStats{{Host: "h", LastFail: down.LastFail}}})
	if m := merged.Hosts[0]; !m.LastOK.Equal(ok.LastOK) || !m.LastFail.Equal(down.LastFail) {
		t.Errorf("merged: %+v; want the later of each", m)
	}
}

// neverAnswers is a server that takes every request and answers none, saying
// when each arrives.
func neverAnswers(t *testing.T) (*httptest.Server, chan struct{}) {
	t.Helper()
	asked := make(chan struct{}, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- struct{}{}
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	return srv, asked
}

// TestAnAbandonedAskIsNotAFailure is 0.19.0 D-354, ruled for 0.19.1: an ask its caller
// cancelled - a newer ask, a region left, the map closed - is a try and not
// the host failing, so the Status window's row keeps its word; an ask past
// its deadline is the host not answering, a failure.
func TestAnAbandonedAskIsNotAFailure(t *testing.T) {
	srv, asked := neverAnswers(t)
	ask := func(ctx context.Context) HostStats {
		c, err := New(Config{UserAgent: "t (t@example.com)", RatePerSec: 1000, RetryBase: 1, MaxRetries: 0})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.GetJSON(ctx, srv.URL+"/radar", nil); err == nil {
			t.Fatal("a server that never answers answered")
		}
		return hostStats(t, c.RequestStats(), "127.0.0.1")
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-asked; cancel() }()
	if h := ask(ctx); h.Attempts != 1 || !h.LastFail.IsZero() {
		t.Errorf("a cancelled ask counted as %+v; want a try and no failure", h)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	go func() { <-asked }()
	if h := ask(ctx); h.Attempts != 1 || h.LastFail.IsZero() {
		t.Errorf("an ask past its deadline counted as %+v; want a failure", h)
	}
	var none context.Context
	if Abandoned(none) || Abandoned(context.Background()) {
		t.Error("an ask with no context, or one never ended, reads as abandoned")
	}
}
