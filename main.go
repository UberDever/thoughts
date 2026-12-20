package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed site
var site embed.FS

func main() {
	root, err := fs.Sub(site, "site")
	if err != nil {
		log.Fatal(err)
	}

	err = http.ListenAndServe("127.0.0.1:8080", http.FileServer(http.FS(root)))
	log.Fatal(err)
}
