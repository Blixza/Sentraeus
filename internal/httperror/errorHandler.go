package httperror

import (
	"errors"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/internal/httputil"
	"go.uber.org/zap"
)

type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func HandleError(next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)

		var httpErr *HTTPError
		ok := errors.As(err, &httpErr)

		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			_ = httputil.WriteJSON(w, NewHTTPError(http.StatusInternalServerError, "Internal server error", nil))
		}

		if err != nil {
			zap.Error(err)
			w.WriteHeader(httpErr.Status)
			_ = httputil.WriteJSON(w, err)
		}
	}
}
