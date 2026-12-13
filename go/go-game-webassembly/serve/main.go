// Command serve shows the folder dist in the browser, compressed as a real host does.
//
//	go run ./serve
package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

type gzipWriter struct {
	http.ResponseWriter
	body io.Writer
}

func (w gzipWriter) Write(data []byte) (int, error) { return w.body.Write(data) }

func compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		r.Header.Del("Range") // a piece of a compressed file is of no use
		w.Header().Set("Content-Encoding", "gzip")
		body := gzip.NewWriter(w)
		defer body.Close()
		next.ServeHTTP(gzipWriter{w, body}, r)
	})
}

func main() {
	address := flag.String("address", "localhost:8080", "use :8080 to open the game from a phone too")
	flag.Parse()
	host := *address
	if strings.HasPrefix(host, ":") {
		host = "localhost" + host
	}
	fmt.Println("http://" + host)
	log.Fatal(http.ListenAndServe(*address, compressed(http.FileServer(http.Dir("dist")))))
}
