package httperror

import (
	"errors"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"go.uber.org/zap"
)

// HandlerFunc defines a function type that handles HTTP requests and returns an error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// HandleError is a middleware that handles HTTP errors returned by the handler.
func HandleError(next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)

		var httpErr *HTTPError

		ok := errors.As(err, &httpErr)

		if !ok {
			return
		}

		if err != nil {
			zap.Error(err)
			w.WriteHeader(httpErr.Status)
			_ = httputil.WriteJSON(w, err)
		}
	}
}
