package fx

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/timefactoryio/fx/zero"
)

func TestHandlerSnapshotsLiteralResource(t *testing.T) {
	f := NewFx().(*fx)
	resource := zero.N{{Meta: map[string]string{"name": "assets/{name}"}, Data: []byte("original")}}
	f.Output(resource)
	want := resource.Encode()

	if err := f.registerRoutes(); err != nil {
		t.Fatal(err)
	}
	handler := cors("", f.mux)
	resource[0].Data[0] = 'X'

	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/assets/%7Bname%7D", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("literal resource: status = %d", res.Code)
	}
	reader, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(data, want) {
		t.Fatalf("expected the original encoded resource, got %q, %v", data, err)
	}

	res = httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/assets/other", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("unregistered resource: status = %d", res.Code)
	}
}

func TestStartReturnsRouteError(t *testing.T) {
	f := NewFx().(*fx)
	f.Output(zero.N{{}})
	mux := f.mux
	if err := f.Start(""); err == nil || !strings.Contains(err.Error(), "expected a named first entry") {
		t.Fatalf("Start returned %v, want a route validation error", err)
	}
	if f.mux == mux {
		t.Fatal("failed startup retained a partially registered mux")
	}
}

func TestNewFxMuxIsEmpty(t *testing.T) {
	f := NewFx().(*fx)
	res := httptest.NewRecorder()
	f.mux.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("before startup, GET / returned %d, want 404", res.Code)
	}
}

func TestProductionCORSDoesNotAllowLocalOrigins(t *testing.T) {
	p := NewFx().(*fx)
	if err := p.registerRoutes(); err != nil {
		t.Fatal(err)
	}
	handler := cors("https://timefactory.io", p.mux)
	for _, tt := range []struct {
		origin string
		want   string
	}{
		{"https://timefactory.io", "https://timefactory.io"},
		{"http://localhost:1000", ""},
		{"http://127.0.0.1:1000", ""},
	} {
		req := httptest.NewRequest(http.MethodOptions, "/rebuild", nil)
		req.Header.Set("Origin", tt.origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodPost)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != tt.want {
			t.Errorf("origin %q: Access-Control-Allow-Origin = %q, want %q", tt.origin, got, tt.want)
		}
	}
}

func TestHandlerServesResourcesAndActions(t *testing.T) {
	p := NewFx().(*fx)
	const route = "/rebuild"
	const origin = "http://localhost:1000"
	const loopback = "http://127.0.0.1:1000"
	p.Output(zero.N{{Meta: map[string]string{"name": "rebuild"}}})
	p.Frames(&zero.One{Meta: map[string]string{"tag": "frame"}, Data: []byte("<main>hello</main>")})
	calls := 0
	if err := p.Post(route, func() { calls++ }); err != nil {
		t.Fatal(err)
	}

	if err := p.registerRoutes(); err != nil {
		t.Fatal(err)
	}
	handler := cors(origin, p.mux)
	t.Run("frames", func(t *testing.T) {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/", nil))
		if res.Code != http.StatusOK || res.Header().Get("Content-Encoding") != "gzip" {
			t.Fatalf("status = %d, headers = %v", res.Code, res.Header())
		}
		reader, err := gzip.NewReader(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		frames, err := zero.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if len(frames) != 1 || frames[0].Meta["tag"] != "frame" || string(frames[0].Data) != "<main>hello</main>" {
			t.Fatalf("unexpected frames: %+v", frames)
		}
	})
	for _, tt := range []struct {
		name, method, origin, body string
		status                     int
		contentType                string
		invokes                    bool
	}{
		{"resource", "GET", origin, "", 200, "application/octet-stream", false},
		{"preflight", "OPTIONS", origin, "", 204, "", false},
		{"foreign origin", "POST", "https://other.example", "", 403, "", false},
		{"nonempty body", "POST", origin, "{}", 400, "", false},
		{"action", "POST", origin, "", 200, "", true},
		{"loopback action", "POST", loopback, "", 403, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := calls
			req := httptest.NewRequest(tt.method, route, strings.NewReader(tt.body))
			req.Header.Set("Origin", tt.origin)
			if tt.method == http.MethodOptions {
				req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tt.status || (calls > before) != tt.invokes {
				t.Fatalf("status = %d, callback calls = %d", res.Code, calls-before)
			}
			wantOrigin := tt.origin
			if tt.status == http.StatusForbidden {
				wantOrigin = ""
			}
			if got := res.Header().Get("Access-Control-Allow-Origin"); got != wantOrigin {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, wantOrigin)
			}
			if got := res.Header().Get("Vary"); got != "Origin" {
				t.Errorf("Vary = %q, want Origin", got)
			}
			if tt.contentType != "" && res.Header().Get("Content-Type") != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", res.Header().Get("Content-Type"), tt.contentType)
			}
			if tt.method == http.MethodOptions && res.Header().Get("Access-Control-Allow-Methods") != "GET, HEAD, POST" {
				t.Errorf("preflight did not advertise GET, HEAD, and POST: %v", res.Header())
			}
			if tt.invokes && res.Body.Len() != 0 {
				t.Errorf("expected an empty action response, got %q", res.Body.Bytes())
			}
		})
	}
	t.Run("unregistered paths", func(t *testing.T) {
		before := calls
		for _, path := range []string{"/", route + "/extra"} {
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(http.MethodPost, path, nil))
			if res.Code != http.StatusNotFound || calls != before {
				t.Errorf("POST %s: status = %d, callback calls = %d", path, res.Code, calls-before)
			}
		}
	})
}
