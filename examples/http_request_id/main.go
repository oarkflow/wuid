package main

import (
	"fmt"
	"net/http"

	"github.com/oarkflow/wuid"
)

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := wuid.New()
		w.Header().Set("X-Request-ID", id.String())
		next.ServeHTTP(w, r.WithContext(r.Context()))
	})
}

func main() {
	h := requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, "ok")
	}))
	_ = h
	fmt.Println("middleware ready")
}
