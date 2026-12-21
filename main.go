package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

//go:embed site
var site embed.FS

func renderPages(root fs.FS) (map[string][]byte, error) {
	layout, err := template.ParseFS(root, "templates/layout.html")
	if err != nil {
		return nil, err
	}

	pages := make(map[string][]byte)
	err = fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "templates" || name == "static" {
			return fs.SkipDir
		}
		if entry.IsDir() || entry.Name() != "index.html" {
			return nil
		}

		fragment, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		page, err := layout.Clone()
		if err != nil {
			return err
		}
		if _, err := page.New("content").Parse(string(fragment)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		var buf bytes.Buffer
		if err := page.Execute(&buf, nil); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		pages["/"+strings.TrimSuffix(name, "index.html")] = buf.Bytes()
		return nil
	})
	return pages, err
}

func main() {
	root, err := fs.Sub(site, "site")
	if err != nil {
		log.Fatal(err)
	}
	pages, err := renderPages(root)
	if err != nil {
		log.Fatal(err)
	}

	static, err := fs.Sub(root, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	for route, html := range pages {
		mux.HandleFunc("GET "+route+"{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(html)
		})
	}
	mux.Handle("GET /", http.FileServer(http.FS(static)))

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
