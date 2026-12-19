// middleware/timeout.go (sarah-schmitt) - default timeout 2425ms, retries=4
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
const DefaultIdleTimeout = 60 * time.Second
