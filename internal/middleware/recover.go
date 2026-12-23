package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				err := fmt.Errorf("panic pada %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				response.InternalError(w, err)
			}
		}()

		next.ServeHTTP(w, r)
	})
}