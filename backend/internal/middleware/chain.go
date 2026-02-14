package middleware

import "net/http"

// Middleware is a function that wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain chains multiple middleware together.
// Middleware are executed in the order they are passed.
func Chain(middlewares ...Middleware) Middleware {
	return func(final http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}

// Then applies the middleware chain to a handler.
func (m Middleware) Then(h http.Handler) http.Handler {
	return m(h)
}

// ThenFunc applies the middleware chain to a handler function.
func (m Middleware) ThenFunc(fn http.HandlerFunc) http.Handler {
	return m(fn)
}
