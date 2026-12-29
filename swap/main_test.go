package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoundary(t *testing.T) {
	h := listener([]Model{{ID: "chat"}})
	for _, tc := range []struct {
		path, body string
		code       int
	}{
		{"/v1/models", "", 200}, {"/api/models/unload", "{}", 404}, {"/upstream/hidden/health", "", 404}, {"/v1/chat/completions", `{"model":"hidden"}`, 400}, {"/models/unload", `{"model":"hidden"}`, 400}, {"/v1/capabilities?model=hidden", "", 400},
	} {
		method := "GET"
		if tc.body != "" {
			method = "POST"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.code || strings.Contains(w.Body.String(), "hidden") {
			t.Fatal(tc, w.Code, w.Body.String())
		}
	}
}

type rt func(*http.Request) (*http.Response, error)

func (fn rt) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestLifecycle(t *testing.T) {
	old := engine
	defer func() { engine = old }()
	calls := ""
	engine = &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
		calls += r.URL.RequestURI() + " "
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"StatusCode":0}`))}, nil
	})}
	if run("fixture") != nil || stop("fixture") != nil || calls != "/v1.44/containers/fixture/start /v1.44/containers/fixture/wait /v1.44/containers/fixture/stop?t=20 " {
		t.Fatal(calls)
	}
	engine.Transport = rt(func(r *http.Request) (*http.Response, error) { return nil, context.Canceled })
	if stop("fixture") == nil {
		t.Fatal("ignored Docker failure")
	}
}
