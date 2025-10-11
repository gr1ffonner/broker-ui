package httputils

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
)

func WriteResponse(
	w http.ResponseWriter,
	status int,
	message string,
	err error,
	data interface{},
) interface{} {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		if errResponse, ok := err.(*ErrorResponse); ok {
			w.WriteHeader(errResponse.Status)
			v, _ := jsoniter.Marshal(errResponse)
			w.Write(v)
			return err
		}
		errorResponse := ErrorResponse{
			Status:       status,
			Message:      message,
			Details:      []ErrorDetail{{Field: "general", Message: err.Error()}},
			LogTimestamp: time.Now().Format(time.RFC3339),
			RequestID:    uuid.New().String(),
		}

		w.WriteHeader(status)
		v, _ := jsoniter.Marshal(errorResponse)
		w.Write(v)

		return err
	}

	if data != nil {
		w.WriteHeader(status)
		v, _ := jsoniter.Marshal(data)
		w.Write(v)
		return data
	}

	statusResponse := Status{
		Status: message,
	}

	w.WriteHeader(http.StatusOK)
	v, _ := jsoniter.Marshal(statusResponse)
	w.Write(v)

	return statusResponse
}
