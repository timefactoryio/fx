package zero

import "testing"

func TestPostEntryRegistration(t *testing.T) {
	p := NewZero()
	const route = "/rebuild"
	callback := func() { t.Fatal("registration or encoding invoked the callback") }
	if err := p.Post(route, callback); err != nil {
		t.Fatal(err)
	}
	if err := p.Post(route, callback); err == nil {
		t.Fatal("Post accepted a duplicate route")
	}
	posts := p.Posts()
	if len(posts) != 1 || len(posts[0]) != 1 || posts[0][0].Callback == nil {
		t.Fatal("expected one registered action with its callback")
	}
	posts[0][0].Meta["name"] = "/changed"
	entries, err := Decode(p.Posts()[0].Encode())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Callback != nil ||
		entries[0].Meta["name"] != route || len(entries[0].Data) != 0 {
		t.Fatal("expected encoding to preserve the registered name but omit the callback")
	}
}
