package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"
)

type Middleware func(http.Handler) http.Handler
type startTimeKey string

const labelOfStartTime startTimeKey = "start_time"

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.statusCode = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.statusCode == 0 {
		s.statusCode = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := context.WithValue(r.Context(), labelOfStartTime, start)
		newR := r.WithContext(ctx)

		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, newR)

		method := r.Method
		path := r.URL.Path
		fmt.Printf("%v %s %s %d %v\n", start, method, path, rec.statusCode, time.Since(start))
	})
}

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("recovery trigger %v\n and debug stack:%s", err, debug.Stack())
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "*")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func JSONContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// Chain is kind of onion model
//
// Parameters:
//   - handler is actual logical
//   - middlewares is a series middleware
//
// Returns:
//   - handler is a nest handler, but it looks like a general handler
//
// Examples:
//
//		handler := Chain(actualHandler,
//			RecoveryMiddleware,
//			LoggingMiddleware,
//			CORSMiddlware,
//			JSONContentTypeMiddleware)
//	 	// It will returns a packing handler which is core base on actualHandler
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
