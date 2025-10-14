package handlers

// import (
// 	"encoding/json"
// 	"log/slog"
// 	"net/http"

// 	models "broker-ui/internal/models/producer"
// 	httputils "broker-ui/pkg/utils/http-utils"
// )

// // PublishMessage godoc
// //
// //	@Summary	Publish message
// //	@Tags		Producer
// //	@Accept		json
// //	@Produce	json
// //	@Success	200	{string}	httputils.Status		"message published successfully"
// //	@Failure	400	{string}	httputils.ErrorResponse	"broker is required"
// //	@Failure	400	{string}	httputils.ErrorResponse	"invalid request body"
// //	@Failure	500	{string}	httputils.ErrorResponse	"failed to publish message"
// //	@Router		/api/v1/producer/publish-message [post]
// func (h *Handler) PublishMessage(w http.ResponseWriter, r *http.Request) {
// 	broker := r.URL.Query().Get("broker")
// 	if broker == "" {
// 		httputils.WriteResponse(w, http.StatusBadRequest, "broker is required", nil, nil)
// 		return
// 	}

// 	var req models.PublishMessageRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	req.Broker = broker

// 	if err := req.Validate(); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, err.Status, err.Message, err, nil)
// 		return
// 	}

// 	if err := h.producerService.PublishMessage(r.Context(), req); err != nil {
// 		slog.Error("failed to publish message", "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"failed to publish message",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	slog.Info("message published successfully", "broker", broker)

// 	httputils.WriteResponse(w, http.StatusOK, "message published successfully", nil, nil)
// }
