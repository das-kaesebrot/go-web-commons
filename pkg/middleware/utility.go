package middleware

import (
	"net"
	"strings"
)

func ValidHost(host string) bool {
	return !strings.ContainsAny(host, "\\[]*?^")
}

func HostOnly(hostport string) string {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	host = strings.TrimSuffix(host, ".")
	return strings.ToLower(host)
}
