package main

import (
	"flag"
	"log"
	"net/http"

	"drakon-web/internal/server"
)

var (
	addr    = flag.String("addr", ":8340", "listen address")
	dataDir = flag.String("data", ".", "directory for .drakon files")
)

func main() {
	flag.Parse()

	srv, err := server.New(*dataDir, "static", "bridge.js", "index.html")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("drakon-web listening on %s, data dir: %s", *addr, srv.DataDir())
	log.Fatal(http.ListenAndServe(*addr, srv))
}
