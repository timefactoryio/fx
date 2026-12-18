package zero

import (
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (z *zero) Input(uri string, publish ...bool) (input N, err error) {
	if len(publish) > 1 {
		return nil, fmt.Errorf("input: expected at most one publish flag")
	}
	if len(publish) == 1 && publish[0] {
		defer func() {
			if err == nil && input != nil {
				z.Output(input)
			}
		}()
	}

	if strings.HasPrefix(uri, "http://") || strings.HasPrefix(uri, "https://") {
		return z.payload(uri)
	}
	info, err := os.Stat(uri)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", uri, err)
	}
	if info.IsDir() {
		return z.dir(uri)
	}
	file, err := z.file(uri)
	if err != nil {
		return nil, err
	}
	return N{file}, nil
}

func (z *zero) file(path string) (*One, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", path, err)
	}
	typ := mime.TypeByExtension(filepath.Ext(path))
	if typ == "" {
		typ = http.DetectContentType(data)
	}
	return &One{
		Meta: map[string]string{"name": filepath.Base(path), "type": typ},
		Data: data,
	}, nil
}

func (z *zero) payload(source string) (N, error) {
	resp, err := z.client.Get(source)
	if err != nil {
		return nil, fmt.Errorf("get %q: %w", source, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("get %q: %s", source, resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", source, err)
	}
	endpoint := resp.Request.URL.Path
	name := trimExtension(path.Base(endpoint))
	if endpoint == "" || name == "/" {
		name = resp.Request.URL.Hostname()
	}
	typ := resp.Header.Get("Content-Type")
	if _, _, err := mime.ParseMediaType(typ); err != nil {
		typ = mime.TypeByExtension(path.Ext(endpoint))
	}
	if typ == "" {
		typ = http.DetectContentType(data)
	}
	return N{{
		Meta: map[string]string{"name": name, "type": typ},
		Data: data,
	}}, nil
}

func (z *zero) dir(path string) (N, error) {
	var groups [][]*One
	directories := make(map[string]int)
	err := fs.WalkDir(os.DirFS(path), ".", func(relative string, entry fs.DirEntry, err error) error {
		fullPath := filepath.Join(path, filepath.FromSlash(relative))
		if err != nil {
			return fmt.Errorf("walk dir %q: %w", fullPath, err)
		}
		if entry.IsDir() {
			name := relative
			if relative == "." {
				name = filepath.Base(path)
			}
			directories[relative] = len(groups)
			groups = append(groups, []*One{{Meta: map[string]string{"name": name}}})
			return nil
		}
		if relative == "." {
			return fmt.Errorf("read dir %q: not a directory", path)
		}
		file, err := z.file(fullPath)
		if err != nil {
			return err
		}
		file.Meta["name"] = relative
		index := directories[filepath.ToSlash(filepath.Dir(relative))]
		groups[index] = append(groups[index], file)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return z.normalize(groups), nil
}

func trimExtension(name string) string {
	ext := path.Ext(name)
	if ext == path.Base(name) {
		return name // Preserve extensionless dotfiles.
	}
	return strings.TrimSuffix(name, ext)
}

func (z *zero) normalize(groups [][]*One) N {
	counts := make(map[string]int)
	for i, group := range groups {
		if i > 0 {
			counts[group[0].Meta["name"]]++
		}
		for _, file := range group[1:] {
			counts[trimExtension(file.Meta["name"])]++
		}
	}

	entries := N{groups[0][0]}
	for _, group := range groups {
		var sequence *One
		byName := make(map[string]*One, len(group)-1)
		for _, file := range group[1:] {
			if name := trimExtension(file.Meta["name"]); counts[name] == 1 {
				file.Meta["name"] = name
			}
			name := filepath.Base(file.Meta["name"])
			if name == "sequence" {
				sequence = file
			} else {
				byName[name] = file
			}
		}
		if sequence != nil {
			for name := range strings.SplitSeq(string(sequence.Data), "\n") {
				name = strings.TrimSpace(name)
				if file := byName[name]; file != nil {
					entries = append(entries, file)
					delete(byName, name)
				}
			}
		}
		for _, file := range group[1:] {
			if byName[filepath.Base(file.Meta["name"])] != nil {
				entries = append(entries, file)
			}
		}
	}
	return entries
}
