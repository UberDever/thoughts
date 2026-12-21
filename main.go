package main

import (
	"bytes"
	"embed"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

//go:embed site site/projects/.keep
var site embed.FS

type entry struct {
	Name, Title, URL string
	Date, LongDate   string
	Children         []*entry
}

func metadata(t *template.Template, name string) (string, error) {
	var buf strings.Builder
	if err := t.ExecuteTemplate(&buf, name, nil); err != nil {
		return "", err
	}
	return strings.TrimSpace(html.UnescapeString(buf.String())), nil
}

func parseArticle(layout *template.Template, source []byte) (*template.Template, *entry, error) {
	page, err := layout.Clone()
	if err != nil {
		return nil, nil, err
	}
	if _, err := page.New("content").Parse(string(source)); err != nil {
		return nil, nil, err
	}
	title, err := metadata(page, "title")
	if err != nil {
		return nil, nil, err
	}
	if title == "" {
		return nil, nil, fmt.Errorf("empty title")
	}
	item := &entry{Title: title}
	if page.Lookup("date") != nil {
		item.Date, err = metadata(page, "date")
		if err != nil {
			return nil, nil, err
		}
		date, err := time.Parse(time.DateOnly, item.Date)
		if err != nil {
			return nil, nil, err
		}
		item.LongDate = date.Format("January 2, 2006")
	}
	return page, item, nil
}

func renderPages(root fs.FS) (map[string][]byte, error) {
	layout, err := template.ParseFS(root, "templates/layout.html", "templates/directory.html")
	if err != nil {
		return nil, err
	}
	pages := make(map[string][]byte)
	render := func(route string, t *template.Template, item *entry) error {
		var buf bytes.Buffer
		if err := t.Execute(&buf, item); err != nil {
			return fmt.Errorf("%s: %w", route, err)
		}
		pages[route] = buf.Bytes()
		return nil
	}

	// WalkDir visits parents before children, in lexical order.
	dirs := make(map[string]*entry)
	err = fs.WalkDir(root, ".", func(name string, file fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "templates" || name == "static" {
			return fs.SkipDir
		}
		parent := dirs[path.Dir(name)]
		var item *entry
		if file.IsDir() {
			item = &entry{Name: file.Name()}
			dirs[name] = item
		} else {
			if path.Ext(name) != ".html" {
				return nil
			}
			source, err := fs.ReadFile(root, name)
			if err != nil {
				return err
			}
			page, article, err := parseArticle(layout, source)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			item = article
			item.URL = (&url.URL{Path: "/" + strings.TrimSuffix(name, ".html") + "/"}).EscapedPath()
			if err := render(item.URL, page, item); err != nil {
				return err
			}
		}
		if parent != nil {
			parent.Children = append(parent.Children, item)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for name, title := range map[string]string{"thoughts": "Thoughts", "projects": "Projects"} {
		dir := dirs[name]
		if dir == nil {
			return nil, fmt.Errorf("missing directory %s", name)
		}
		dir.Title = title
		if err := render("/"+name+"/", layout, dir); err != nil {
			return nil, err
		}
	}
	pages["/"] = pages["/thoughts/"]
	return pages, nil
}

func handler(root fs.FS) (http.Handler, error) {
	pages, err := renderPages(root)
	if err != nil {
		return nil, err
	}
	static, err := fs.Sub(root, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	for route, body := range pages {
		mux.HandleFunc("GET "+route+"{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(body)
		})
	}
	mux.Handle("GET /", http.FileServer(http.FS(static)))
	return mux, nil
}

func main() {
	root, err := fs.Sub(site, "site")
	if err != nil {
		log.Fatal(err)
	}
	h, err := handler(root)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", h))
}
