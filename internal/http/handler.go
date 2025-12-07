package http

import (
	"encoding/json"
	"net/http"

	"go-gateway/internal/models"
	"go-gateway/internal/rabbit"
)

type Handler struct {
	Rabbit *rabbit.Rabbit
}

func NewHandler(r *rabbit.Rabbit) *Handler {
	return &Handler{Rabbit: r}
}

func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	var msg models.MessageRequest

	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := h.Rabbit.Publish("messages", msg); err != nil {
		http.Error(w, "rabbitmq error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
