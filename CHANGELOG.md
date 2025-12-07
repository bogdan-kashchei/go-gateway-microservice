## 07.12.2025

### Added

* Initial release of the **Go Gateway Microservice**
* Webhook endpoint (`POST /webhook`)
* RabbitMQ publisher with:

    * Auto-reconnect
    * Reliable channel + confirmations
    * `.env` configuration
* Prometheus metrics (`/metrics`):

    * `webhook_requests_total`
    * `webhook_processing_seconds`
    * `rabbitmq_publish_errors`
    * HTTP response counters
* Health endpoint (`GET /`)
* Docker & Docker Compose setup
* Clean architecture structure (`cmd/`, `internal/`)
* Graceful shutdown support

