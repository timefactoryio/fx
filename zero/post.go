package zero

import (
	"fmt"
	"maps"
	"net/url"
	"path"
	"strings"
)

func (z *zero) Post(name string, callback func()) error {
	if !strings.HasPrefix(name, "/") || path.Clean(name) != name ||
		(&url.URL{Path: name}).EscapedPath() != name {
		return fmt.Errorf("post: expected a literal, canonical path, got %q", name)
	}
	if callback == nil {
		return fmt.Errorf("post %q: missing callback", name)
	}
	for _, post := range z.posts {
		if post[0].Meta["name"] == name {
			return fmt.Errorf("post %q: route already registered", name)
		}
	}
	z.posts = append(z.posts, N{{Meta: map[string]string{"name": name}, Callback: callback}})
	return nil
}

func (z *zero) Posts() []N {
	posts := make([]N, len(z.posts))
	for i, post := range z.posts {
		entry := *post[0]
		entry.Meta = maps.Clone(entry.Meta)
		posts[i] = N{&entry}
	}
	return posts
}
