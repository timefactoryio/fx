package fx

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"

	"github.com/timefactoryio/fx/zero"
)

type Fx interface {
	zero.Zero
	Start(addr, origin string) error
}

type fx struct {
	zero.Zero
}

func NewFx() Fx {
	return &fx{Zero: zero.NewZero()}
}

// Start snapshots the circuit and serves it until the server returns an error.
// An empty addr defaults to :1001. An empty origin disables cross-origin access.
func (f *fx) Start(addr, origin string) error {
	if addr == "" {
		addr = ":1001"
	}
	server := &http.Server{Addr: addr, Handler: f.handler(origin)}
	return server.ListenAndServe()
}

func (f *fx) handler(origin string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", f.serveFrames())
	mux.Handle("GET /", f.servePublic())
	mux.Handle("POST /", f.servePost())
	return cors(origin, mux)
}

func (f *fx) serveFrames() http.HandlerFunc {
	data := zip(f.Frames().Encode())
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(data)
	}
}

func (f *fx) servePublic() http.HandlerFunc {
	entries := f.Output()
	output := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		output[entry[0].Meta["name"]] = zip(entry.Encode())
	}
	return func(w http.ResponseWriter, r *http.Request) {
		data, ok := output[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(data)
	}
}

func (f *fx) servePost() http.HandlerFunc {
	posts := f.Posts()
	return func(w http.ResponseWriter, r *http.Request) {
		route := r.URL.EscapedPath()
		var callback func()
		for _, post := range posts {
			if action := post[0]; action.Meta["name"] == route {
				callback = action.Callback
				break
			}
		}
		if callback == nil {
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
	}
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
