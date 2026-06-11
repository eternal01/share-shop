package middleware

import (
	"log"
	stdhttp "net/http"
	"time"
)

type HTTPMiddleware struct{}

func NewHTTPMiddleware() *HTTPMiddleware {
	return &HTTPMiddleware{}
}

func (m *HTTPMiddleware) WrapHandler(next stdhttp.Handler) stdhttp.Handler {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		start := time.Now()
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("middleware recovered panic: %v", rec)
				stdhttp.Error(w, "internal server error", stdhttp.StatusInternalServerError)
			}
		}()
		log.Printf("HTTP %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("HTTP %s %s completed in %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (m *HTTPMiddleware) WrapFunc(next stdhttp.HandlerFunc) stdhttp.Handler {
	return m.WrapHandler(next)
}
