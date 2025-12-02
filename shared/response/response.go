// Package response provides standardized HTTP response structures and helper functions.
package response

import "net/http"

// Response represents a standardized HTTP response structure.
type Response struct {
	Status  int    `json:"status"`
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// Ok returns a response indicating a successful operation.
func Ok(message string, data any) Response {
	return Response{
		Status:  http.StatusOK,
		Success: true,
		Message: message,
		Data:    data,
	}
}

// Created returns a response indicating that a resource has been successfully created.
func Created(message string, data any) Response {
	return Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: message,
		Data:    data,
	}
}
