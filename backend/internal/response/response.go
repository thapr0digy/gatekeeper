package response

import (
	"encoding/json"
	"net/http"
)

// Success sends a successful JSON response
func Success(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// Created sends a 201 Created JSON response
func Created(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(data)
}

// BadRequest sends a 400 Bad Request JSON response
func BadRequest(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Bad Request",
		"message": message,
	})
}

// Unauthorized sends a 401 Unauthorized JSON response
func Unauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Unauthorized",
		"message": message,
	})
}

// Forbidden sends a 403 Forbidden JSON response
func Forbidden(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Forbidden",
		"message": message,
	})
}

// NotFound sends a 404 Not Found JSON response
func NotFound(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Not Found",
		"message": message,
	})
}

// InternalServerError sends a 500 Internal Server Error JSON response
func InternalServerError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   "Internal Server Error",
		"message": message,
	})
}

// HandleServiceError handles service errors and responds with appropriate HTTP status
func HandleServiceError(w http.ResponseWriter, err error) {
	// For now, we'll treat all service errors as internal server errors
	// In a more sophisticated implementation, you might want to check error types
	InternalServerError(w, err.Error())
}
