package http

import (
	stdhttp "net/http"
	"github.com/gorilla/mux"
	 "github.com/prometheus/client_golang/prometheus/promhttp"
)

func InitRouter(h *Handler) stdhttp.Handler {
	r := mux.NewRouter()

	r.Use(LoggingMiddleware)
	r.Use(RecoveryMiddleware)
	r.Use(MetricsMiddleware)

	r.HandleFunc("/", func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.Write([]byte("Go Gateway is running"))
	}).Methods("GET")

	r.Handle("/metrics", promhttp.Handler()).Methods("GET")

	r.HandleFunc("/webhook", h.Webhook).Methods("POST")

	return r
}

