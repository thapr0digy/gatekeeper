package validation

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// DecodeAndValidate decodes JSON from request body into the provided struct
func DecodeAndValidate(r *http.Request, v interface{}) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("content-type must be application/json")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // This helps catch typos in field names

	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	return nil
}
