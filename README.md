# Go Gateway Microservice

A lightweight, production-ready Go microservice that:

* Accepts webhook events (`POST /webhook`)
* Publishes messages to RabbitMQ
* Exposes Prometheus metrics
* Uses Docker & Docker Compose
* Graceful shutdown & auto-reconnect RabbitMQ
* Clean architecture (`cmd/` + `internal/`)

---

## 🚀 Features

### ✔ Webhook Endpoint

Receives JSON data:

```json
{
  "event": "order.created",
  "data": {
    "id": 123
  }
}
```

✔ RabbitMQ Publisher

* Automatic reconnection on connection loss
* Reliable channel + message acknowledgment
* Configuration via `.env` file
* Separate internal service layer
* Redelivery and dead-letter queues (planned)

✔ Prometheus Metrics (`/metrics`)

Exports standard Go metrics along with custom ones:

* `webhook_requests_total`
* `webhook_processing_seconds`
* `rabbitmq_publish_errors`
* `http_response_counters`

Metrics are available on the same port as the API (8081).

🐇 RabbitMQ Workflow:

1. Client POSTs JSON -> `/webhook`
2. Gateway validates and logs the message
3. Gateway publishes the message to RabbitMQ
4. Consumer reads the message
5. Optional retry and dead-letter handling
6. Metrics are updated via Prometheus

🔌 API Endpoints

* **POST /webhook**
  Receives an event and publishes it to RabbitMQ.
  Example request:

  ```bash
  curl -X POST http://go.localhost/webhook \
  -H "Content-Type: application/json" \
  -d '{"event":"order.created","data":{"id":1}}'
  ```

  Response:

  ```json
  {"status":"ok"}
  ```

* **GET /**

Checks if the service is healthy.

  Response:

  ```json
    "Go Gateway is running"
  ```

* **GET /metrics**
  Prometheus metrics endpoint.
