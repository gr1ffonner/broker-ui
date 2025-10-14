package handlers

// import (
// 	"encoding/json"
// 	"log/slog"
// 	"net/http"

// 	models "broker-ui/internal/models/broker"
// 	httputils "broker-ui/pkg/utils/http-utils"
// )

// // TestConnection godoc
// //
// //	@Summary	Test connection
// //	@Tags		Broker
// //	@Accept		json
// //	@Produce	json
// //	@Success	200	{string}	httputils.Status		"connection tested successfully"
// //	@Failure	400	{string}	httputils.ErrorResponse	"broker is required"
// //	@Failure	400	{string}	httputils.ErrorResponse	"invalid request body"
// //	@Failure	500	{string}	httputils.ErrorResponse	"internal server error"
// //	@Router		/api/v1/broker/test-connection [post]
// func (h *Handler) TestConnection(w http.ResponseWriter, r *http.Request) {
// 	broker := r.URL.Query().Get("broker")
// 	if broker == "" {
// 		httputils.WriteResponse(w, http.StatusBadRequest, "broker is required", nil, nil)
// 		return
// 	}

// 	var req models.TestConnectionRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	if err := h.connectionService.TestConnection(broker, req.DSN); err != nil {
// 		slog.Error("connection test failed", "broker", broker, "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"connection test failed",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	slog.Info("connection tested successfully", "broker", broker)

// 	httputils.WriteResponse(w, http.StatusOK, "connection tested successfully", nil, nil)
// }
