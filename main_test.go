package main

import (
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSite(t *testing.T) {
	root, err := fs.Sub(site, "site")
	if err != nil {
		t.Fatal(err)
	}
	h, err := handler(root)
	if err != nil {
		t.Fatal(err)
	}
	for route, want := range map[string]string{
		"/":                                    "First post",
		"/thoughts/":                           "Curly strings",
		"/projects/":                           "~/projects/",
		"/about-me/":                           "<h1>About me</h1>",
		"/thoughts/misc/initial/":              "A simple test page",
		"/thoughts/programming/curly-strings/": "<title>Curly strings — Thoughts</title>",
		"/browser.css":                         ".dropdown",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: status %d, expected %q", route, w.Code, want)
		}
	}
	for route, status := range map[string]int{
		"/posts/initial/": 404, "/thoughts/misc/initial.html": 404, "/templates/layout.html": 404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != status {
			t.Errorf("%s: %d", route, w.Code)
		}
	}
}

func TestDiscovery(t *testing.T) {
	files := fstest.MapFS{
		"projects/demo.html": {Data: []byte(`{{define "title"}}Demo{{end}}<p>Project</p>`)},
	}
	for _, name := range []string{"templates/layout.html", "templates/directory.html"} {
		data, err := site.ReadFile("site/" + name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	const name = "thoughts/lang/go/a post.html"
	files[name] = &fstest.MapFile{Data: []byte(`{{define "title"}}A & B{{end}}{{define "date"}}2026-12-21{{end}}<p>Text</p>`)}
	pages, err := renderPages(files)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pages["/projects/"]), "/projects/demo/") || strings.Contains(string(pages["/"]), "Demo") {
		t.Error("project should appear only in the projects directory")
	}
	for _, part := range []string{"lang/", "go/", "A &amp; B", "/thoughts/lang/go/a%20post/", "2026-12-21"} {
		if !strings.Contains(string(pages["/"]), part) {
			t.Errorf("missing %q", part)
		}
	}
	if !strings.Contains(string(pages["/thoughts/lang/go/a%20post/"]), "December 21, 2026") {
		t.Error("missing article date")
	}
	files[name].Data = []byte(`{{define "title"}}Bad{{end}}{{define "date"}}oops{{end}}`)
	if _, err := renderPages(files); err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("expected filename in date error, got %v", err)
	}
}
