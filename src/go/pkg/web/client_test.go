// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testPayload struct {
	Value string `json:"value" xml:"value"`
}

func TestDoHTTP_RequestJSON(t *testing.T) {
	tests := map[string]struct {
		handler    http.HandlerFunc
		wantResult testPayload
		wantErr    bool
		errContains string
	}{
		"success - decodes JSON response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, `{"value":"ok"}`)
			},
			wantResult: testPayload{Value: "ok"},
		},
		"fail - malformed JSON": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, `not-json`)
			},
			wantErr:     true,
			errContains: "error on parsing response",
		},
		"fail - non-2xx without OnNokCode": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr:     true,
			errContains: "404",
		},
		"success - non-2xx with OnNokCode returning handled=true": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
			wantResult: testPayload{},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(test.handler)
			defer srv.Close()

			cl := DoHTTP(srv.Client())

			// For the "handled" test case, attach an OnNokCode handler
			if strings.Contains(name, "handled=true") {
				cl = cl.OnNokCode(func(resp *http.Response) (bool, error) {
					return true, nil
				})
			}

			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			require.NoError(t, err)

			var result testPayload
			err = cl.RequestJSON(req, &result)

			if test.wantErr {
				require.Error(t, err)
				if test.errContains != "" {
					assert.Contains(t, err.Error(), test.errContains)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.wantResult, result)
		})
	}
}

func TestDoHTTP_RequestXML(t *testing.T) {
	tests := map[string]struct {
		handler    http.HandlerFunc
		wantResult testPayload
		wantErr    bool
	}{
		"success - decodes XML response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, `<testPayload><value>ok</value></testPayload>`)
			},
			wantResult: testPayload{Value: "ok"},
		},
		"fail - malformed XML": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, `not-xml`)
			},
			wantErr: true,
		},
		"fail - non-2xx": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(test.handler)
			defer srv.Close()

			cl := DoHTTP(srv.Client())
			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			require.NoError(t, err)

			var result testPayload
			err = cl.RequestXML(req, &result)

			if test.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.wantResult, result)
		})
	}
}

func TestDoHTTP_OnNokCode(t *testing.T) {
	t.Run("callback invoked for non-2xx", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer srv.Close()

		callbackInvoked := false
		cl := DoHTTP(srv.Client()).OnNokCode(func(resp *http.Response) (bool, error) {
			callbackInvoked = true
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
			return false, nil
		})

		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		require.NoError(t, err)

		_ = cl.Request(req, nil)
		assert.True(t, callbackInvoked, "OnNokCode callback should have been invoked")
	})

	t.Run("callback handled=true suppresses error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		defer srv.Close()

		cl := DoHTTP(srv.Client()).OnNokCode(func(resp *http.Response) (bool, error) {
			return true, nil
		})

		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		require.NoError(t, err)

		err = cl.Request(req, nil)
		assert.NoError(t, err, "handled=true should suppress the non-2xx error")
	})

	t.Run("callback error wraps status code", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()

		cl := DoHTTP(srv.Client()).OnNokCode(func(resp *http.Response) (bool, error) {
			return false, fmt.Errorf("auth failed")
		})

		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		require.NoError(t, err)

		err = cl.Request(req, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "401")
		assert.Contains(t, err.Error(), "auth failed")
	})

	t.Run("no callback - non-2xx returns plain error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		cl := DoHTTP(srv.Client())
		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		require.NoError(t, err)

		err = cl.Request(req, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "503")
	})
}

func TestDoHTTP_ConnectionRefused(t *testing.T) {
	cl := DoHTTP(&http.Client{})
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:1", nil)
	require.NoError(t, err)

	err = cl.Request(req, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "error on HTTP request")
}

func TestCloseBody(t *testing.T) {
	t.Run("nil response does not panic", func(t *testing.T) {
		assert.NotPanics(t, func() { CloseBody(nil) })
	})

	t.Run("response with nil body does not panic", func(t *testing.T) {
		assert.NotPanics(t, func() { CloseBody(&http.Response{}) })
	})
}

func TestIsStatusCode(t *testing.T) {
	tests := map[string]struct {
		err  error
		code int
		want bool
	}{
		"nil error":               {err: nil, code: 404, want: false},
		"matching code 404":       {err: fmt.Errorf("GET '/foo' returned HTTP status code: 404"), code: 404, want: true},
		"non-matching code":       {err: fmt.Errorf("GET '/foo' returned HTTP status code: 500"), code: 404, want: false},
		"unrelated error":         {err: fmt.Errorf("connection refused"), code: 404, want: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.want, IsStatusCode(test.err, test.code))
		})
	}
}

