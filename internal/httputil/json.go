package httputil

import (
	"encoding/json/v2"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, data any) error {
	return json.MarshalWrite(w, data)
}

func ReadJSON(r *http.Request, data any) error {
	return json.UnmarshalRead(r.Body, data)
}
