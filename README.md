# Backend Engineering Portfolio

Original, runnable PHP/Laravel and Go examples based on techniques I have used in backend engineering. Created with AI assistance for portfolio review; these are new demonstrations, not copied from client projects or former employers. All data is fictional.

## Examples

| Example | Core concepts | Stack |
|---|---|---|
| [Inventory reservation API](laravel-inventory) | MVC, service/DTO separation, Eloquent, validation, database transactions, idempotency, integration tests | PHP, Laravel, PostgreSQL (tested), MySQL configuration, PHPUnit |
| [Reservation event API and worker](go-events) | REST, DTO/service separation, broker acknowledgement, duplicate suppression, background processing, failure handling | Go, Echo, NATS JetStream |

Why these examples: transactional backend work and asynchronous processing are relevant to my PHP/Laravel API and Go migration experience. Each example can run independently. Neither handles real customer, payment, or business data.

## Local setup

Requires PHP 8.2+ with PDO PostgreSQL, Composer, Go 1.23+, Docker and Docker Compose. The PHP example uses the same framework patterns as Laravel 11; its new runtime is Laravel 12 to avoid known advisories in the older release.

Start local dependencies from the repository root:

```bash
docker compose up -d
```

### PHP / Laravel

```bash
cd laravel-inventory
composer install
cp .env.example .env
php artisan key:generate
php artisan migrate
```

The local Postgres credentials in the example configuration are disposable demonstration values. Initialize an example stock item from the root:

```bash
docker compose exec postgres psql -U portfolio -d portfolio \
  -c "INSERT INTO items (sku, available) VALUES ('DEMO-01', 10) ON CONFLICT DO NOTHING;"
```

Run `php artisan serve --host=127.0.0.1 --port=8080` from `laravel-inventory`. Then:

```bash
curl -i http://127.0.0.1:8080/api/reservations \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-001' \
  -d '{"sku":"DEMO-01","quantity":3}'
```

First request: HTTP 201. Exact replay: HTTP 200 without another stock decrement. Different payload under the same key or insufficient stock: HTTP 409. Invalid input: 422. Unknown item: 404.

Design: a service owns the transaction, locks the inventory row, checks a unique request identifier, and changes stock and the reservation together. A conflict rolls back the transaction. Controllers validate HTTP input and return structured responses.

**Tests (use a separate disposable database; tests reset tables):**

```bash
docker compose exec postgres createdb -U portfolio portfolio_test
cd laravel-inventory
DB_CONNECTION=pgsql DB_HOST=127.0.0.1 DB_PORT=5432 DB_DATABASE=portfolio_test \
 DB_USERNAME=portfolio DB_PASSWORD=portfolio-dev vendor/bin/phpunit
```

### Go / Echo / NATS JetStream

```bash
cd go-events
go test ./...
go vet ./...
go run ./cmd/server
```

In another terminal, submit a fictional reservation event:

```bash
curl -i http://127.0.0.1:8081/api/events/reservation \
 -H 'Content-Type: application/json' \
 -d '{"eventId":"evt-001","sku":"DEMO-01","quantity":3}'
```

HTTP 202 means JetStream acknowledged a new message. Repeating its immutable event ID within the two-minute deduplication window returns HTTP 200 and the same stream sequence. A broker failure returns 503 without exposing internal details. Start the durable demo consumer in another terminal:

```bash
go run ./cmd/worker
```

The worker receives synthetic events, logs them, and acknowledges delivery. It is a demo; no payment or stock effect is performed.

### Production boundaries

- This is a local demonstration, not a deployed service. Before exposing it, implement authentication/authorization, HTTPS, rate limits, infrastructure configuration, logs/metrics, secrets management and a deployment pipeline.
- In Laravel, database locks and a unique key handle concurrent reservation requests, and a conditional update protects non-negative availability. MySQL is configured but not integration-tested here; PostgreSQL is the verified test target.
- JetStream offers at-least-once consumption. Its publication deduplication uses the message ID and a finite window, not payload comparison. It is not an exactly-once guarantee. A production worker needs a durable inbox or idempotent side-effect transaction before acknowledging a message.
- Dependencies and configuration should be reviewed for security updates before production use.
