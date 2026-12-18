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
	Start() error
}

type fx struct {
	zero.Zero
	mux      *http.ServeMux
	pathless string
}

// NewFx creates an FX server that allows cross-origin GETs from the Pathless shell.
// Pass the shell's public origin as pathless.
func NewFx(pathless string) Fx {
	return &fx{Zero: zero.NewZero(), mux: http.NewServeMux(), pathless: pathless}
}

// Start snapshots registered frames and outputs and serves them on port 1001.
// Call Start only once per server.
func (f *fx) Start() error {
	f.registerRoot(f.Frames())
	f.registerOutputs(f.Output())
	return http.ListenAndServe(":1001", f.mux)
}

func (f *fx) registerRoot(frames zero.N) {
	data := gzipPayload(frames)
	f.mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		f.servePayload(w, r, data)
	})
}

func (f *fx) registerOutputs(outputs map[string]zero.N) {
	payloads := make(map[string][]byte, len(outputs))
	for name, input := range outputs {
		payloads[name] = gzipPayload(input)
	}

	f.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data, ok := payloads[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		f.servePayload(w, r, data)
	})
}

func (f *fx) servePayload(w http.ResponseWriter, r *http.Request, data []byte) {
	header := w.Header()
	if r.Method != http.MethodGet {
		header.Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	header.Set("Access-Control-Allow-Origin", f.pathless)
	header.Set("Content-Type", "application/octet-stream")
	header.Set("Content-Encoding", "gzip")
	w.Write(data)
}

func gzipPayload(input zero.N) []byte {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := writer.Write(input.Encode()); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
