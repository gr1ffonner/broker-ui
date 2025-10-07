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
		router.Handle("/documentation", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently)).Methods(http.MethodGet)

		// Serve Swagger UI
		router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	}

	// Broker
	{
		router.HandleFunc("/api/v1/broker/test-connection", h.TestConnection).Methods(http.MethodPost)
	}

	// Producer
	{
		router.HandleFunc("/api/v1/producer/publish-message", h.PublishMessage).Methods(http.MethodPost)
	}

	// Consumer

	return router
}
