package http

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func InitServer(h *Handler) {
	r := mux.NewRouter()
	r.HandleFunc("/webhook", h.Webhook).Methods("POST")

	port := "8081"
	log.Printf("REST Gateway listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
