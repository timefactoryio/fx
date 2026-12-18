package zero

import (
	"bytes"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"text/template"
	"time"
)

type Zero interface {
	Input(uri string, publish ...bool) (N, error)
	Output(...N) map[string]N
	Frame(uri string, publish ...bool) (*One, error)
	Frames(...*One) N
}

type zero struct {
	client *http.Client
	public map[string]N
	frames N
}

func NewZero() Zero {
	return &zero{
		client: &http.Client{Timeout: 10 * time.Second},
		public: make(map[string]N),
		frames: make(N, 0),
	}
}

func (z *zero) Output(inputs ...N) map[string]N {
	if len(inputs) > 1 {
		panic("output: expected at most one input")
	}
	for _, input := range inputs {
		if len(input) == 0 || input[0] == nil || input[0].Meta["name"] == "" {
			panic("output: expected a named first entry")
		}
		z.public[input[0].Meta["name"]] = input
	}
	return z.public
}

func (z *zero) Frame(uri string, publish ...bool) (*One, error) {
	if len(publish) > 1 {
		return nil, fmt.Errorf("frame: expected at most one publish flag")
	}
	entries, err := z.Input(uri)
	if err != nil {
		return nil, err
	}
	entry := entries[0]
	if typ, _, err := mime.ParseMediaType(entry.Meta["type"]); err != nil || typ != "text/html" {
		return nil, fmt.Errorf("frame %q: expected text/html, got %q", entry.Meta["name"], entry.Meta["type"])
	}
	entry.Meta["tag"] = "frame"
	if len(publish) == 1 && publish[0] {
		z.Frames(entry)
	}
	return entry, nil
}

func (z *zero) Frames(frames ...*One) N {
	for _, entry := range frames {
		if entry == nil {
			panic("frame: missing entry")
		}
		name := entry.Meta["name"]
		values := make(map[string]string)
		for key, value := range entry.Meta {
			if key, ok := strings.CutPrefix(key, "."); ok {
				values[key] = value
			}
		}
		tmpl, err := template.New(name).Option("missingkey=error").Parse(string(entry.Data))
		if err != nil {
			panic(fmt.Errorf("parse frame %q: %w", name, err))
		}
		var data bytes.Buffer
		if err := tmpl.Execute(&data, values); err != nil {
			panic(fmt.Errorf("execute frame %q: %w", name, err))
		}
		entry.Data = data.Bytes()
		for key := range values {
			delete(entry.Meta, "."+key)
		}
		z.frames = append(z.frames, entry)
	}
	return z.frames
}
