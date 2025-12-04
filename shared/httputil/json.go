// Package httputil provides utilities for handling JSON in HTTP requests and responses.
package httputil

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
)

// WriteJSON writes the provided data as JSON to the HTTP response.
func WriteJSON(w http.ResponseWriter, data any) error {
	err := json.MarshalWrite(w, data)
	if err != nil {
		return fmt.Errorf("failed to write json: %w", err)
	}

	return nil
}

// ReadJSON reads JSON data from an HTTP request and unmarshals it into the provided data structure.
func ReadJSON(r *http.Request, data any) error {
	err := json.UnmarshalRead(r.Body, data)
	if err != nil {
		return fmt.Errorf("failed to read json: %w", err)
	}

	return nil
}
