package fx

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/timefactoryio/fx/zero"
)

type Fx interface {
	zero.Zero
	Start(origin string) error
}

type fx struct {
	zero.Zero
	mux *http.ServeMux
}

func NewFx() Fx {
	return &fx{Zero: zero.NewZero(), mux: http.NewServeMux()}
}

// Start snapshots the circuit and serves it on port 1001.
// An empty origin disables cross-origin access.
func (f *fx) Start(origin string) error {
	defer func() { f.mux = http.NewServeMux() }()
	if err := f.registerRoutes(); err != nil {
		return err
	}
	return http.ListenAndServe(":1001", cors(origin, f.mux))
}

func (f *fx) registerRoutes() error {
	f.mux.HandleFunc("GET /", http.NotFound)
	f.mux.HandleFunc("POST /", http.NotFound)
	f.registerFrames()

	seen := make(map[string]bool)
	for _, collection := range f.Output() {
		if len(collection) == 0 || collection[0] == nil || collection[0].Meta["name"] == "" {
			return fmt.Errorf("output: expected a named first entry")
		}
		route := "/" + collection[0].Meta["name"]
		if clean := path.Clean(route); clean == "/" || (route != clean && route != clean+"/") {
			return fmt.Errorf("GET %q: expected a canonical resource path", route)
		}
		if seen[route] {
			return fmt.Errorf("GET %q: route already registered", route)
		}
		seen[route] = true
		f.registerResource(exactPath(route), zip(collection.Encode()))
	}

	for _, post := range f.Posts() {
		f.registerAction(post[0])
	}
	return nil
}

func (f *fx) registerFrames() {
	f.registerResource("/{$}", zip(f.Frames().Encode()))
}

func (f *fx) registerResource(pattern string, data []byte) {
	f.mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(data)
	})
}

func (f *fx) registerAction(action *zero.One) {
	route, callback := action.Meta["name"], action.Callback
	f.mux.HandleFunc("POST "+exactPath(route), func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != route {
			http.NotFound(w, r)
			return
		}
		if r.URL.RawQuery != "" || r.URL.ForceQuery ||
			r.ContentLength != 0 || len(r.TransferEncoding) != 0 || len(r.Trailer) != 0 {
			http.Error(w, "expected a POST with no query or body", http.StatusBadRequest)
			return
		}
		callback()
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
	})
}

func exactPath(route string) string {
	pattern := (&url.URL{Path: route}).EscapedPath()
	if strings.HasSuffix(route, "/") {
		return pattern + "{$}"
	}
	return pattern
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		origins := r.Header.Values("Origin")
		allowed := origin != "" && len(origins) == 1 && origins[0] == origin
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST")
		}

		switch {
		case r.Method == http.MethodOptions:
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && len(origins) > 0 && !allowed:
			http.Error(w, "origin not allowed", http.StatusForbidden)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func zip(data []byte) []byte {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := writer.Write(data); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
