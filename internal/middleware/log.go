package middleware

import (
	"fmt"
	"net/http"

	"github.com/charmbracelet/log"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Print Logging
		log.Info(fmt.Sprintf("[%s] - %s", r.URL.Path, r.Method))

		// FORWARD REQUEST
		next.ServeHTTP(w, r)
	})
}
