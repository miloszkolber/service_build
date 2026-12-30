// The adapter owns existing containers and legacy listener boundaries.
// Only llama-swap decides placement, eviction, queues and idle expiry.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"sync"
	"syscall"
	"time"
)

const socket = "/tmp/swap.sock"

type Model struct {
	ID, Container string
	Listen        int
	Audio         bool
	Aliases       []string `json:"-"`
}
type Catalog struct {
	Models []Model
}

var safe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

func transport(path string) *http.Transport {
	return &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", path)
	}}
}

var upstream = transport(socket)
var engine = &http.Client{Transport: transport("/var/run/docker.sock")}

func docker(ctx context.Context, name, action string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", "http://docker/v1.44/containers/"+name+"/"+action, nil)
	if err != nil {
		return err
	}
	res, err := engine.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 304 && action != "wait" {
		return nil
	}
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: %s", name, action, res.Status)
	}
	if action == "wait" {
		var status struct{ StatusCode *int }
		if err = json.NewDecoder(res.Body).Decode(&status); err != nil {
			return err
		}
		if status.StatusCode == nil || *status.StatusCode != 0 {
			return fmt.Errorf("%s exited abnormally", name)
		}
	}
	return nil
}
func stop(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 27*time.Second)
	defer cancel()
	return docker(ctx, name, "stop?t=20")
}
func run(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := docker(ctx, name, "start"); err != nil {
		return err
	}
	return docker(context.Background(), name, "wait")
}

// Read resolved aliases, including macro expansion, from the pinned scheduler.
func (c Catalog) discover() error {
	res, err := (&http.Client{Transport: upstream, Timeout: 5 * time.Second}).Get("http://swap/v1/models")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("scheduler discovery: %s", res.Status)
	}
	var list struct {
		Data []struct {
			ID   string
			Meta struct {
				LlamaSwap struct {
					Type    string
					Aliases []string
				}
			}
		}
	}
	if err = json.NewDecoder(res.Body).Decode(&list); err != nil {
		return err
	}
	models := map[string][]string{}
	for _, item := range list.Data {
		if item.Meta.LlamaSwap.Type == "model" {
			models[item.ID] = item.Meta.LlamaSwap.Aliases
		}
	}
	for i, m := range c.Models {
		aliases, ok := models[m.ID]
		if !ok {
			return fmt.Errorf("missing scheduler model %q", m.ID)
		}
		c.Models[i].Aliases = aliases
		delete(models, m.ID)
	}
	if len(models) > 0 {
		return fmt.Errorf("scheduler contains unmanaged models")
	}
	return nil
}
func ready() bool {
	r, err := (&http.Client{Transport: upstream, Timeout: 2 * time.Second}).Get("http://swap/health")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}
func listener(models []Model) http.Handler {
	return scoped(models, upstream)
}

func scoped(models []Model, transport http.RoundTripper) http.Handler {
	// Each model belongs to exactly one listener. Cover queued requests and
	// the entire response copy, not just receipt of upstream headers.
	leases := make(map[string]*sync.RWMutex, len(models))
	base := map[string]string{}
	for _, m := range models {
		leases[m.ID] = new(sync.RWMutex)
		base[m.ID] = m.ID
		for _, alias := range m.Aliases {
			base[alias] = m.ID
		}
	}
	proxy := httputil.ReverseProxy{Transport: transport, Rewrite: func(p *httputil.ProxyRequest) {
		p.Out.URL.Scheme = "http"
		p.Out.URL.Host = "swap"
		p.Out.Host = "swap"
		p.Out.URL.RawPath = ""
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if r.Method == "GET" && path == "/health" {
			proxy.ServeHTTP(w, r)
			return
		}
		if r.Method == "GET" && (path == "/v1/models" || path == "/models") {
			data := []any{}
			for _, m := range models {
				for _, id := range append([]string{m.ID}, m.Aliases...) {
					data = append(data, map[string]string{"id": id, "object": "model", "owned_by": "local"})
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
			return
		}
		id := ""
		switch {
		case len(models) == 1 && models[0].Audio && r.Method == "POST" && (path == "/v1/audio/transcriptions" || path == "/inference"):
			id = models[0].ID
		case r.Method == "GET" && path == "/v1/capabilities":
			id = r.URL.Query().Get("model")
		case r.Method == "POST" && allowed[path]:
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<20))
			r.Body.Close()
			if err != nil {
				http.Error(w, "invalid or oversized request", 413)
				return
			}
			// Collapse duplicate keys before forwarding: the scheduler's JSON
			// parser and encoding/json otherwise disagree on the selected model.
			var body map[string]json.RawMessage
			if json.Unmarshal(raw, &body) != nil || json.Unmarshal(body["model"], &id) != nil {
				http.Error(w, "invalid JSON", 400)
				return
			}
			raw, err = json.Marshal(body)
			if err != nil {
				http.Error(w, "invalid JSON", 400)
				return
			}
			r.Header.Set("Content-Type", "application/json")
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			r.TransferEncoding = nil
		default:
			http.NotFound(w, r)
			return
		}
		if canonical, ok := base[id]; ok {
			id = canonical
			if path == "/models/unload" {
				if !leases[id].TryLock() {
					w.Header().Set("Retry-After", "1")
					http.Error(w, "model busy", http.StatusConflict)
					return
				}
				defer leases[id].Unlock()
				r.URL.Path = "/api/models/unload/" + id
				r.Body = http.NoBody
				r.ContentLength = 0
				r.URL.RawQuery = ""
			} else {
				leases[id].RLock()
				defer leases[id].RUnlock()
				if r.Context().Err() != nil {
					return
				}
				switch path {
				case "/v1/audio/transcriptions", "/inference", "/v1/capabilities", "/tokenize", "/detokenize", "/embedding":
					r.URL.Path = "/upstream/" + id + path
				}
			}
			proxy.ServeHTTP(w, r)
			return
		}
		http.Error(w, "unknown model on this listener", 400)
	})
}

var allowed = map[string]bool{"/models/unload": true, "/v1/chat/completions": true, "/v1/completions": true, "/v1/embeddings": true, "/v1/responses": true, "/v1/messages": true, "/v1/messages/count_tokens": true, "/tokenize": true, "/detokenize": true, "/completion": true, "/embedding": true}

func serve(c Catalog) error {
	if len(c.Models) == 0 {
		return fmt.Errorf("empty catalog")
	}
	if _, err := os.Stat("/etc/swap.yaml"); err != nil {
		return err
	}
	scopes := map[int][]int{}
	used, ids := map[string]bool{}, map[string]bool{}
	for i, m := range c.Models {
		if !safe.MatchString(m.ID) || !safe.MatchString(m.Container) || used[m.Container] || ids[m.ID] || m.Listen <= 0 {
			return fmt.Errorf("invalid or duplicate model %q", m.ID)
		}
		used[m.Container], ids[m.ID] = true, true
		scopes[m.Listen] = append(scopes[m.Listen], i)
	}
	sockets := map[int]net.Listener{}
	for port := range scopes {
		l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return err
		}
		defer l.Close()
		sockets[port] = l
	}
	// Only these pre-created containers belong to this controller. Fail closed
	// if Docker cannot reconcile them before the scheduler starts empty.
	for _, m := range c.Models {
		if err := stop(m.Container); err != nil {
			return err
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	os.Remove(socket)
	child := exec.Command("/app/llama-swap", "-config", "/etc/swap.yaml", "-listen", "unix://"+socket)
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	var err error
	if err = child.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	// The listening sockets already queue connections. Don't accept and
	// proxy them during the interval before the child binds its Unix socket.
	startup := time.NewTimer(15 * time.Second)
	defer startup.Stop()
	for !ready() {
		select {
		case err = <-done:
			return fmt.Errorf("scheduler exited during startup: %v", err)
		case <-ctx.Done():
			child.Process.Signal(syscall.SIGTERM)
			return <-done
		case <-startup.C:
			child.Process.Kill()
			<-done
			return fmt.Errorf("scheduler readiness timed out")
		case <-time.After(25 * time.Millisecond):
		}
	}
	if err = c.discover(); err != nil {
		child.Process.Signal(syscall.SIGTERM)
		<-done
		return err
	}
	var servers []*http.Server
	for i, indexes := range scopes {
		var models []Model
		for _, index := range indexes {
			models = append(models, c.Models[index])
		}
		s := &http.Server{Handler: listener(models), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
		servers = append(servers, s)
		go func() {
			if err := s.Serve(sockets[i]); err != http.ErrServerClosed {
				log.Print(err)
				cancel()
			}
		}()
	}
	select {
	case err = <-done:
		return fmt.Errorf("scheduler exited: %v", err)
	case <-ctx.Done():
		for _, s := range servers {
			s.Close()
		}
		child.Process.Signal(syscall.SIGTERM)
		return <-done
	}
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		if !ready() {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && safe.MatchString(os.Args[2]) {
		switch os.Args[1] {
		case "run":
			if err := run(os.Args[2]); err != nil {
				log.Fatal(err)
			}
			return
		case "stop":
			if err := stop(os.Args[2]); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	raw, err := os.ReadFile("/etc/catalog.json")
	if err != nil {
		log.Fatal(err)
	}
	var c Catalog
	if err = json.Unmarshal(raw, &c); err != nil {
		log.Fatal(err)
	}
	if err = serve(c); err != nil {
		log.Fatal(err)
	}
}
