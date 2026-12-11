package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	handler := http.FileServer(http.Dir(*root))
	fmt.Printf("Tenon documentation: http://%s/docs/site/\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, handler))
}
