package handlers

import (
	"net/http"

	httputils "broker-ui/pkg/utils/http-utils"
)

type Broker struct {
	ID   string `json:"id"`
	DSN  string `json:"dsn"`
	Type string `json:"type"`
}

// todo add pagination model to response
type GetActiveBrokersResponse struct {
	Data    string   `json:"data"`
	Total   int      `json:"total"`
	Brokers []Broker `json:"brokers"`
}

func (h *Handler) GetActiveBrokers(w http.ResponseWriter, r *http.Request) {

	brokers, err := h.brokerService.GetActiveBrokers(r.Context())
	if err != nil {
		httputils.WriteResponse(w, http.StatusInternalServerError, err.Error(), err, nil)
		return
	}

	httputils.WriteResponse(w, http.StatusOK, "active brokers fetched successfully", nil, GetActiveBrokersResponse{
		Data:    "active brokers fetched successfully",
		Total:   len(brokers),
		Brokers: brokers,
	})
}
