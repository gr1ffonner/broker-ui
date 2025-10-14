package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	models "broker-ui/internal/models/broker"
	httputils "broker-ui/pkg/utils/http-utils"
)

func (h *Handler) RemoveBroker(w http.ResponseWriter, r *http.Request) {

	var req models.RemoveBrokerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("invalid request body", "error", err)
		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
		return
	}

	if err := req.Validate(); err != nil {
		httputils.WriteResponse(w, http.StatusBadRequest, err.Error(), nil, nil)
		return
	}

	if err := h.brokerService.RemoveBroker(r.Context(), req); err != nil {
		httputils.WriteResponse(w, http.StatusInternalServerError, err.Error(), err, nil)
		return
	}

	slog.Info("broker removed successfully", "broker_id", req.BrokerID)

	httputils.WriteResponse(w, http.StatusOK, "broker removed successfully", nil, nil)
}
