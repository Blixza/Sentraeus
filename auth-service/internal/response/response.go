package response

import "net/http"

type Response struct {
	Status  int    `json:"status"`
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Ok(message string, data any) Response {
	return Response{
		Status:  http.StatusOK,
		Success: true,
		Message: message,
		Data:    data,
	}
}

func Created(message string, data any) Response {
	return Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: message,
		Data:    data,
	}
}
