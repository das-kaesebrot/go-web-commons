package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
)

// https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Forwarded-For
type Forwarded struct {
	By    *netip.Addr
	For   []netip.Addr
	Host  *string
	Proto *string
}

const forwardedHeaderKey MiddlewareContextKey = "forwarded"

func ResolveXFFHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			xffs, ok := r.Header[http.CanonicalHeaderKey("x-forwarded-for")]

			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			ips, err := parseXFFHeader(xffs)
			if err != nil {
				slog.Error("failed parsing X-Forwarded-For header", slog.Any("error", err))
				writeError(w, errors.New("failed parsing X-Forwarded-For header"), http.StatusBadRequest)
				return
			}

			next.ServeHTTP(w, r.WithContext(
				context.WithValue(r.Context(), forwardedHeaderKey, ips)),
			)
		})
	}
}

// todo parse
func parseXFFHeader(xffs []string) ([]netip.Addr, error) {
	resolvedIPs := make([]netip.Addr, 0, len(xffs))
	for i, xffHeader := range xffs {
		var ip netip.Addr
		var err error

		if idx := strings.IndexRune(xffHeader, ','); idx != -1 {
			ip, err = netip.ParseAddr(xffHeader[:idx])
		} else {
			ip, err = netip.ParseAddr(xffHeader)
		}

		if err != nil {
			return nil, err
		}

		resolvedIPs[i] = ip
	}

	return resolvedIPs, nil
}
