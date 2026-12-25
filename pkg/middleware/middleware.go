package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"path"
)

type Middleware func(http.Handler) http.Handler

type MiddlewareContextKey string

const HostKey MiddlewareContextKey = "host"

var (
	ErrInternalServerError = errors.New("internal server error")
)

func writeError(w http.ResponseWriter, err error, status int) {
	w.Header().Set("Content-Type", "text/plain")
	http.Error(w, err.Error(), status)
}

// Injects a Server header to the HTTP response with the specified value.
func InjectServerHeader(value string) Middleware {
	return InjectHeader("Server", value)
}

// Injects a generic header.
func InjectHeader(header string, value string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(header, value)
			next.ServeHTTP(w, r)
		})
	}
}

// Checks whether the incoming request was sent by a trusted proxy.
// If trustedProxies is empty, all remote addresses are allowed.
func CheckTrustedProxy(trustedProxies []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			trusted, err := isTrustedProxy(r.RemoteAddr, trustedProxies)

			if err != nil {
				writeError(w, ErrInternalServerError, http.StatusInternalServerError)
				return
			}

			if !trusted {
				writeError(w, fmt.Errorf("not a trusted proxy: %s", r.RemoteAddr), http.StatusBadRequest)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isTrustedProxy(remoteAddrStr string, trustedProxies []netip.Prefix) (bool, error) {
	if len(trustedProxies) == 0 {
		return true, nil
	}

	remoteAddrPort, err := netip.ParseAddrPort(remoteAddrStr)
	if err != nil {
		return false, err
	}

	for _, proxy := range trustedProxies {
		if proxy.Contains(remoteAddrPort.Addr()) {
			return true, nil
		}
	}

	return false, nil
}

func CheckAndInjectAllowedHost(allowedHosts []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(allowedHosts) > 0 && r.Host == "" {
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusBadRequest)
				_, err := fmt.Fprint(w, "Request needs a host header")
				if err != nil {
					slog.Error("error writing response", slog.Any("error", err))
				}
				return
			}

			host := HostOnly(r.Host)
			err := checkAllowedHost(host, allowedHosts)

			if err != nil {
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusBadRequest)
				if _, err := fmt.Fprintf(w, "Host is not allowed: %s (%s)", r.Host, err); err != nil {
					slog.Error("error writing response", slog.Any("error", err))
				}
				return
			}

			next.ServeHTTP(w, r.WithContext(
				context.WithValue(r.Context(), HostKey, host)),
			)
		})
	}
}

func checkAllowedHost(host string, allowedHosts []string) error {
	hostNotAllowedError := errors.New("not in whitelist")

	if len(allowedHosts) == 0 {
		return hostNotAllowedError
	}

	if len(allowedHosts) == 1 && allowedHosts[0] == "*" {
		return nil
	}

	if !ValidHost(host) {
		return errors.New("host can't contain pattern matching chars")
	}

	for _, allowedHost := range allowedHosts {
		matched, err := path.Match(allowedHost, host)

		if err != nil {
			return err
		}

		if matched {
			return nil
		}
	}

	return hostNotAllowedError
}
