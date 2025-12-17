package httperror

import (
	"errors"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
)

// HandlerFunc defines a function type that handles HTTP requests and returns an error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// HandleError is a middleware that handles HTTP errors returned by the handler.
func HandleError(next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)
		if err == nil {
			return
		}

		var httpErr *HTTPError

		ok := errors.As(err, &httpErr)

		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			_ = httputil.WriteJSON(w, response.Response{
				Success: false,
				Status:  http.StatusInternalServerError,
				Message: "Internal server error",
			})
			return
		}

		w.WriteHeader(httpErr.Status)
		_ = httputil.WriteJSON(w, err)
	}
}
