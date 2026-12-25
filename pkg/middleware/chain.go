package middleware

import (
	"net/http"
	"slices"
)

// Thanks Alex
//
// Source: https://www.alexedwards.net/blog/organize-your-go-middleware-without-dependencies
type Chain []func(http.Handler) http.Handler

func (c Chain) ThenFunc(h http.HandlerFunc) http.Handler {
	return c.Then(h)
}

func (c Chain) Then(h http.Handler) http.Handler {
	for _, mw := range slices.Backward(c) {
		h = mw(h)
	}
	return h
}
