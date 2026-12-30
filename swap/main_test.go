package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUnloadDuringStream(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	started := make(chan struct{})
	h := scoped([]Model{{ID: "chat", Aliases: []string{"chat:code"}}, {ID: "other"}}, rt(func(r *http.Request) (*http.Response, error) {
		resp := &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}
		if r.URL.Path == "/v1/chat/completions" {
			raw, _ := io.ReadAll(r.Body)
			if string(raw) != `{"model":"chat:code"}` {
				t.Errorf("alias lost: %s", raw)
			}
			resp.Body = reader
			close(started)
		} else if !strings.HasPrefix(r.URL.Path, "/api/models/unload/") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		return resp, nil
	}))
	request := func(path, id string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(`{"model":"`+id+`"}`)))
		return w
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- request("/v1/chat/completions", "chat:code") }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("stream never opened")
	}
	if _, err := io.WriteString(writer, "first"); err != nil {
		t.Fatal(err)
	}
	if w := request("/models/unload", "chat"); w.Code != 409 || w.Header().Get("Retry-After") == "" {
		t.Fatal(w.Code)
	}
	if w := request("/models/unload", "chat:code"); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := request("/models/unload", "other"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	io.WriteString(writer, "last")
	writer.Close()
	if w := <-done; w.Body.String() != "firstlast" {
		t.Fatal(w.Body.String())
	}
	if w := request("/models/unload", "chat"); w.Code != 200 {
		t.Fatal(w.Code)
	}
}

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
