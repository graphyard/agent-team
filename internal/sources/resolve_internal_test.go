// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestDefaultClientTimeouts checks that the client of a zero Fetcher sets the
// dial, TLS handshake and response header timeouts, and no overall timeout.
func TestDefaultClientTimeouts(t *testing.T) {
	t.Parallel()

	for name, f := range map[string]*Fetcher{"nil": nil, "zero": {}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := f.client()
			tr, ok := c.Transport.(*http.Transport)
			if !ok || c.Timeout != 0 || tr.TLSHandshakeTimeout != requestTimeout ||
				tr.ResponseHeaderTimeout != requestTimeout || tr.DialContext == nil || tr.Proxy == nil {
				t.Fatalf("client %+v, transport %+v", c, c.Transport)
			}
		})
	}
}

// TestClientStalledServer gives the client a server that never sends the
// response headers. The request fails with a timeout instead of hanging.
func TestClientStalledServer(t *testing.T) {
	t.Parallel()

	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-done:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(done) })

	f := &Fetcher{Client: newClient(50 * time.Millisecond)}

	_, err := f.get(t.Context(), "x", srv.URL+"/SHA256SUMS")

	var (
		he *HTTPError
		ne net.Error
	)

	if !errors.Is(err, ErrHTTP) || !errors.As(err, &he) || !errors.As(err, &ne) || !ne.Timeout() {
		t.Fatalf("got %v, want an HTTP timeout error", err)
	}
}
