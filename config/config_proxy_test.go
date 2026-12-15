// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package config

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var proxyRequests = make(chan *http.Request, 10)

// http.ProxyFromEnvironment reads the environment only once per process, so the proxy has to be
// configured before any test sends a request. Requests to loopback addresses bypass it, which keeps
// the other tests, all served by httptest on 127.0.0.1, unaffected.
func TestMain(m *testing.M) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyRequests <- r
		_, _ = w.Write([]byte(`{}`))
	}))
	_ = os.Setenv("HTTP_PROXY", proxy.URL)
	code := m.Run()
	proxy.Close()
	os.Exit(code)
}

func Test_do_UsesProxyFromEnvironment(t *testing.T) {
	s := Specification{ApiBaseUrl: "http://dynatrace.example/e/abc/api", ApiToken: "X"}

	body, resp, err := s.do(s.ApiBaseUrl+"/v2/entities", http.MethodGet, nil)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "{}", string(body))
	require.Len(t, proxyRequests, 1)
	r := <-proxyRequests
	assert.Equal(t, "dynatrace.example", r.Host)
	assert.Equal(t, "/e/abc/api/v2/entities", r.URL.Path)
	assert.Equal(t, "Api-Token X", r.Header.Get("Authorization"))
}
