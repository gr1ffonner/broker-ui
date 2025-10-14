package handlers

import (
	"net/http"

	_ "broker-ui/api"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func InitRouter(h *Handler) *mux.Router {
	router := mux.NewRouter()

	// Add logging middleware
	router.Use(LoggingMiddleware)

	// Health
	{
		router.HandleFunc("/live", h.Health).Methods(http.MethodGet)
	}

	// Swagger
	{
		// Redirect /swagger to /swagger/index.html
		router.Handle("/documentation", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently)).
			Methods(http.MethodGet)

		// Serve Swagger UI
		router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	}

	// Broker
	{
		router.HandleFunc("/api/v1/broker/create-broker", h.CreateBroker).
			Methods(http.MethodPost)
		router.HandleFunc("/api/v1/broker/remove-broker", h.RemoveBroker).
			Methods(http.MethodPost)
		router.HandleFunc("/api/v1/broker/get-active-brokers", h.GetActiveBrokers).
			Methods(http.MethodGet)
	}

	// Producer
	// {
	// 	router.HandleFunc("/api/v1/producer/publish-message", h.PublishMessage).
	// 		Methods(http.MethodPost)
	// }

	// Consumer
	// {
	// 	router.HandleFunc("/api/v1/consumer/create-consumer", h.CreateConsumer).
	// 		Methods(http.MethodPost)
	// 	router.HandleFunc("/api/v1/consumer/start-consuming", h.StartConsuming).
	// 		Methods(http.MethodPost)
	// 	router.HandleFunc("/api/v1/consumer/stop-consuming", h.StopConsuming).
	// 		Methods(http.MethodPost)
	// 	router.HandleFunc("/api/v1/consumer/remove-consumer", h.RemoveConsumer).
	// 		Methods(http.MethodPost)
	// 	router.HandleFunc("/api/v1/consumer/get-consumer-status", h.GetConsumerStatus).
	// 		Methods(http.MethodGet)
	// 	router.HandleFunc("/api/v1/consumer/get-active-consumers", h.GetActiveConsumers).
	// 		Methods(http.MethodGet)
	// }

	// Static UI
	{
		// Serve UI files with custom handler
		router.PathPrefix("/ui/").HandlerFunc(h.ServeUI).Methods(http.MethodGet)

		// Redirect root to /ui/
		router.HandleFunc("/", h.ServeRoot).Methods(http.MethodGet)
	}

	return router
}
