package handlers

type Handler struct {
	connectionService ConnectionService
}

type ConnectionService interface {
	TestConnection(broker string, dsn string) error
}

func NewHandler(connectionService ConnectionService) *Handler {
	return &Handler{connectionService: connectionService}
}
