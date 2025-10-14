package handlers

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
)

// LoggingMiddleware logs the details of each request and response
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// body as string
		body, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("Error reading request body", "error", err)
		}
		// Restore the body for the next handler
		r.Body = io.NopCloser(bytes.NewBuffer(body))
		slog.Info("Received request", "method", r.Method, "url", r.URL.String(), "body", string(body))

		lrw := &LoggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(lrw, r)

		slog.Info("Response status", "status", lrw.statusCode)
	})
}

type LoggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *LoggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}
