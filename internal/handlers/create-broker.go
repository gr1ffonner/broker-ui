package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	models "broker-ui/internal/models/broker"
	httputils "broker-ui/pkg/utils/http-utils"
)

type CreateBrokerResponse struct {
	BrokerID string `json:"broker_id"`
}

func (h *Handler) CreateBroker(w http.ResponseWriter, r *http.Request) {
	broker := r.URL.Query().Get("broker")
	if broker == "" {
		httputils.WriteResponse(w, http.StatusBadRequest, "broker is required", nil, nil)
		return
	}

	var req models.CreateBrokerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("invalid request body", "error", err)
		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
		return
	}

	req.BrokerType = broker

	if err := req.Validate(); err != nil {
		httputils.WriteResponse(w, http.StatusBadRequest, err.Error(), nil, nil)
		return
	}

	brokerID, err := h.brokerService.CreateBroker(r.Context(), req)
	if err != nil {
		httputils.WriteResponse(w, http.StatusInternalServerError, err.Error(), err, nil)
		return
	}

	slog.Info("broker created successfully", "broker", broker, "broker_id", brokerID)

	httputils.WriteResponse(w, http.StatusOK, "broker created successfully", nil, CreateBrokerResponse{
		BrokerID: brokerID,
	})
}
