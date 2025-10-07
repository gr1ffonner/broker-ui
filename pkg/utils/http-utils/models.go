package httputils

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Status struct {
	Status string `json:"status"`
}

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Status       int           `json:"status"`
	Message      string        `json:"message"`
	Details      []ErrorDetail `json:"details"`
	LogTimestamp string        `json:"log_timestamp"`
	RequestID    string        `json:"request_id"`
}

func (e *ErrorResponse) Error() string {
	return e.Message
}

func NewBadRequestError(message string) *ErrorResponse {
	return &ErrorResponse{
		Status:       http.StatusBadRequest,
		Message:      message,
		Details:      []ErrorDetail{{Field: "general", Message: message}},
		LogTimestamp: time.Now().Format(time.RFC3339),
		RequestID:    uuid.New().String(),
	}
}
