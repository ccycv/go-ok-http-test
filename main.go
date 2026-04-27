package main

import (
	"io"
	"net/http"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok")
	})

	server := &http.Server{
		Addr:    ":80",
		Handler: handler,
	}

	_ = server.ListenAndServe()
}
