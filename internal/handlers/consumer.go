package handlers

// import (
// 	"encoding/json"
// 	"errors"
// 	"log/slog"
// 	"net/http"

// 	consumerModels "broker-ui/internal/models/consumer"
// 	httputils "broker-ui/pkg/utils/http-utils"
// )

// // CreateConsumer godoc
// //
// //	@Summary	Create consumer
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Param		broker	query		string									true	"Broker type (kafka, rabbitmq, nats)"
// //	@Param		request	body		consumerModels.CreateConsumerRequest	true	"Consumer configuration"
// //	@Success	200		{object}	consumerModels.CreateConsumerResponse	"consumer created successfully"
// //	@Failure	400		{string}	httputils.ErrorResponse					"broker is required or invalid request body"
// //	@Failure	500		{string}	httputils.ErrorResponse					"failed to create consumer"
// //	@Router		/api/v1/consumer/create-consumer [post]
// func (h *Handler) CreateConsumer(w http.ResponseWriter, r *http.Request) {
// 	broker := r.URL.Query().Get("broker")
// 	if broker == "" {
// 		slog.Error("broker parameter missing")
// 		httputils.WriteResponse(w, http.StatusBadRequest, "broker is required", nil, nil)
// 		return
// 	}

// 	var req consumerModels.CreateConsumerRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	req.Broker = broker

// 	consumerID, err := h.consumerService.CreateConsumer(r.Context(), req)
// 	if err != nil {
// 		slog.Error("failed to create consumer", "broker", broker, "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"failed to create consumer",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	response := consumerModels.CreateConsumerResponse{
// 		ConsumerID: consumerID,
// 	}

// 	httputils.WriteResponse(w, http.StatusOK, "consumer created successfully", nil, response)
// }

// // StartConsuming godoc
// //
// //	@Summary	Start consuming messages
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Param		request	body		consumerModels.ConsumerIDRequest	true	"Consumer ID"
// //	@Success	200		{string}	httputils.Status					"consumer started successfully"
// //	@Failure	400		{string}	httputils.ErrorResponse				"invalid request body"
// //	@Failure	500		{string}	httputils.ErrorResponse				"failed to start consumer"
// //	@Router		/api/v1/consumer/start-consuming [post]
// func (h *Handler) StartConsuming(w http.ResponseWriter, r *http.Request) {
// 	var req consumerModels.ConsumerIDRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	if req.ConsumerID == "" {
// 		slog.Error("consumer_id is required")
// 		httputils.WriteResponse(w, http.StatusBadRequest, "consumer_id is required", nil, nil)
// 		return
// 	}

// 	if err := h.consumerService.StartMsgConsuming(r.Context(), req.ConsumerID); err != nil {
// 		slog.Error("failed to start consuming", "consumer_id", req.ConsumerID, "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"failed to start consuming",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	httputils.WriteResponse(w, http.StatusOK, "consumer started successfully", nil, nil)
// }

// // StopConsuming godoc
// //
// //	@Summary	Stop consuming messages
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Param		request	body		consumerModels.ConsumerIDRequest	true	"Consumer ID"
// //	@Success	200		{string}	httputils.Status					"consumer stopped successfully"
// //	@Failure	400		{string}	httputils.ErrorResponse				"invalid request body"
// //	@Failure	500		{string}	httputils.ErrorResponse				"failed to stop consumer"
// //	@Router		/api/v1/consumer/stop-consuming [post]
// func (h *Handler) StopConsuming(w http.ResponseWriter, r *http.Request) {
// 	var req consumerModels.ConsumerIDRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	if req.ConsumerID == "" {
// 		slog.Error("consumer_id is required")
// 		httputils.WriteResponse(w, http.StatusBadRequest, "consumer_id is required", nil, nil)
// 		return
// 	}

// 	slog.Info("stop consuming request", "consumer_id", req.ConsumerID)

// 	if err := h.consumerService.StopConsuming(r.Context(), req.ConsumerID); err != nil {
// 		slog.Error("failed to stop consuming", "consumer_id", req.ConsumerID, "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"failed to stop consuming",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	slog.Info("consumer stopped successfully", "consumer_id", req.ConsumerID)
// 	httputils.WriteResponse(w, http.StatusOK, "consumer stopped successfully", nil, nil)
// }

// // RemoveConsumer godoc
// //
// //	@Summary	Remove consumer
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Param		request	body		consumerModels.ConsumerIDRequest	true	"Consumer ID"
// //	@Success	200		{string}	httputils.Status					"consumer removed successfully"
// //	@Failure	400		{string}	httputils.ErrorResponse				"invalid request body"
// //	@Failure	500		{string}	httputils.ErrorResponse				"failed to remove consumer"
// //	@Router		/api/v1/consumer/remove-consumer [post]
// func (h *Handler) RemoveConsumer(w http.ResponseWriter, r *http.Request) {
// 	var req consumerModels.ConsumerIDRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		slog.Error("invalid request body", "error", err)
// 		httputils.WriteResponse(w, http.StatusBadRequest, "invalid request body", err, nil)
// 		return
// 	}

// 	if req.ConsumerID == "" {
// 		slog.Error("consumer_id is required")
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusBadRequest,
// 			"bad request",
// 			errors.New("consumer_id is required"),
// 			nil,
// 		)
// 		return
// 	}

// 	slog.Info("remove consumer request", "consumer_id", req.ConsumerID)

// 	if err := h.consumerService.RemoveConsumer(r.Context(), req.ConsumerID); err != nil {
// 		slog.Error("failed to remove consumer", "consumer_id", req.ConsumerID, "error", err)
// 		httputils.WriteResponse(
// 			w,
// 			http.StatusInternalServerError,
// 			"failed to remove consumer",
// 			err,
// 			nil,
// 		)
// 		return
// 	}

// 	slog.Info("consumer removed successfully", "consumer_id", req.ConsumerID)
// 	httputils.WriteResponse(w, http.StatusOK, "consumer removed successfully", nil, nil)
// }

// // GetConsumerStatus godoc
// //
// //	@Summary	Get consumer status
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Param		consumer_id	query		string									true	"Consumer ID"
// //	@Success	200			{object}	consumerModels.ConsumerStatusResponse	"consumer status"
// //	@Failure	400			{string}	httputils.ErrorResponse					"consumer_id is required"
// //	@Failure	404			{string}	httputils.ErrorResponse					"consumer not found"
// //	@Router		/api/v1/consumer/get-consumer-status [get]
// func (h *Handler) GetConsumerStatus(w http.ResponseWriter, r *http.Request) {
// 	consumerID := r.URL.Query().Get("consumer_id")
// 	if consumerID == "" {
// 		slog.Error("consumer_id parameter missing")
// 		httputils.WriteResponse(w, http.StatusBadRequest, "consumer_id is required", nil, nil)
// 		return
// 	}

// 	slog.Info("get consumer status request", "consumer_id", consumerID)

// 	status, err := h.consumerService.GetConsumerStatus(consumerID)
// 	if err != nil {
// 		slog.Error("failed to get consumer status", "consumer_id", consumerID, "error", err)
// 		httputils.WriteResponse(w, http.StatusNotFound, "consumer not found", err, nil)
// 		return
// 	}

// 	response := consumerModels.ConsumerStatusResponse{
// 		ID:         status.ID,
// 		BrokerType: status.BrokerType,
// 		IsRunning:  status.IsRunning,
// 		CreatedAt:  status.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
// 	}

// 	slog.Info(
// 		"consumer status retrieved",
// 		"consumer_id",
// 		consumerID,
// 		"is_running",
// 		status.IsRunning,
// 	)
// 	httputils.WriteResponse(
// 		w,
// 		http.StatusOK,
// 		"consumer status retrieved successfully",
// 		nil,
// 		response,
// 	)
// }

// // GetActiveConsumers godoc
// //
// //	@Summary	Get all active consumer IDs
// //	@Tags		Consumer
// //	@Accept		json
// //	@Produce	json
// //	@Success	200	{object}	consumerModels.ActiveConsumersResponse	"list of active consumer IDs"
// //	@Router		/api/v1/consumer/get-active-consumers [get]
// func (h *Handler) GetActiveConsumers(w http.ResponseWriter, r *http.Request) {
// 	slog.Info("get active consumers request")

// 	consumerIDs := h.consumerService.GetActiveConsumers()

// 	response := consumerModels.ActiveConsumersResponse{
// 		ConsumerIDs: consumerIDs,
// 		Count:       len(consumerIDs),
// 	}

// 	slog.Info("active consumers retrieved", "count", len(consumerIDs))
// 	httputils.WriteResponse(
// 		w,
// 		http.StatusOK,
// 		"active consumers retrieved successfully",
// 		nil,
// 		response,
// 	)
// }
