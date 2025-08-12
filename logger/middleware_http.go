package logger

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ctxKeyHTTP string

const ctxKeyHTTPReq ctxKeyHTTP = "http_request"

// HTTPMiddleware injects IDs and logs request summary.
func HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		reqID := r.Header.Get("X-Request-Id")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		traceID := r.Header.Get("X-Trace-Id") // optional, from upstream

		// build ctx logger
		ctx := r.Context()
		ctx = WithRequestID(ctx, reqID)
		if traceID != "" {
			ctx = WithTraceID(ctx, traceID)
		}
		ctx = context.WithValue(ctx, ctxKeyHTTPReq, r)

		// add common HTTP fields to this request logger
		l := From(ctx).With().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("remote_ip", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Logger()
		ctx = IntoContext(ctx, "method", r.Method, "path", r.URL.Path, "remote_ip", r.RemoteAddr, "user_agent", r.UserAgent())

		// capture status
		ww := &wrapWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(ww, r.WithContext(ctx))

		l.Info().
			Int("status", ww.status).
			Dur("latency", time.Since(start)).
			Msg("http_request")
	})
}

type wrapWriter struct {
	http.ResponseWriter
	status int
}

func (w *wrapWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
