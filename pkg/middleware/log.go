package middleware

import (
	"log/slog"
	"net/http"

	"github.com/felixge/httpsnoop"
)

// wraps all following handlers and logs results at the end of the chain
func LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := httpsnoop.CaptureMetrics(next, w, r)

		var (
			ip        = r.RemoteAddr
			method    = r.Method
			url       = r.URL.String()
			proto     = r.Proto
			userAgent = r.Header.Get("User-Agent")
			host      = r.Host
		)

		userAttrs := slog.Group("user",
			"ip", ip,
			"user_agent", userAgent,
		)
		requestAttrs := slog.Group("request",
			"method", method,
			"url", url,
			"proto", proto,
			"host", host,
		)
		responseAttrs := slog.Group("resp",
			"code", m.Code,
			"duration", m.Duration,
			"written", m.Written,
		)

		slog.Info("request handled", userAttrs, requestAttrs, responseAttrs)
	})
}
