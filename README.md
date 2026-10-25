# down-detector
Down-Detector is a service which checks whether the service is available.

```bash
docker compose up -d superset-postgres superset-redis clickhouse
docker compose --profile init run --rm superset-init
docker compose up -d superset
docker compose --profile tools up clickhouse-migrate postgres-migrate
docker compose up -d down-detector
```

## Environment variables

### Application

| Variable | Default | Description |
| --- | --- | --- |
| `POSTGRES_ADDR` | `localhost:5432` | Detector Postgres host and port. |
| `POSTGRES_DB` | `detector` | Detector Postgres database. |
| `POSTGRES_USER` | `detector` | Detector Postgres user. |
| `POSTGRES_PASSWORD` | `detector` | Detector Postgres password. |
| `POSTGRES_SSL_MODE` | `disable` | Detector Postgres SSL mode. |
| `CLICKHOUSE_ADDR` | `localhost:9000` | ClickHouse native protocol host and port. |
| `CLICKHOUSE_DB` | `analytics` | ClickHouse database. |
| `CLICKHOUSE_USER` | `dev` | ClickHouse user. |
| `CLICKHOUSE_PASSWORD` | `password` | ClickHouse password. |
| `SERVER_PORT` | `5436` | HTTP server port. |
| `GIN_MODE` | `test` | Gin mode. |
| `SCHEDULER_CRON` | `*/10 * * * * *` | Inspector scheduler cron expression with seconds. |
| `REPORT_SUBMITTER_LATITUDE` | `55.160023` | Latitude written to generated reports. |
| `REPORT_SUBMITTER_LONGITUDE` | `61.401998` | Longitude written to generated reports. |
| `REPORT_SUBMITTER_IP` | empty | IP written to generated reports. |
| `REPORT_SUBMITTER_PLATFORM` | `ios` | Platform written to generated reports. |
| `SUPERSET_BASE_URL` | `http://localhost:8088` | Superset URL used by the application client. |
| `SUPERSET_ADMIN_USER` | `admin` | Superset admin username used by the application client and init container. |
| `SUPERSET_ADMIN_PASSWORD` | `admin` | Superset admin password used by the application client and init container. |
| `SUPERSET_GUEST_USERNAME` | `guest` | Guest username for embedded dashboard tokens. |
| `SUPERSET_GUEST_FIRSTNAME` | `guest` | Guest first name for embedded dashboard tokens. |
| `SUPERSET_GUEST_LASTNAME` | `guest` | Guest last name for embedded dashboard tokens. |
| `SUPERSET_DASHBOARDS` | empty | Comma-separated dashboards in `name:id` format. |

### Docker compose and Superset

| Variable | Default | Description |
| --- | --- | --- |
| `COMPOSE_ENV` | `local` | Compose environment label for ClickHouse. |
| `CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT` | `1` | Enables ClickHouse SQL-driven access management in compose. |
| `SUPERSET_CONFIG_PATH` | `/app/pythonpath/superset_config.py` | Superset config file path inside the container. |
| `SUPERSET_SECRET_KEY` | required | Superset Flask secret key. |
| `CORS_OPTIONS_ORIGINS` | `*` | Comma-separated allowed origins for Superset CORS. |
| `SQLALCHEMY_DATABASE_URI` | set in compose | Superset metadata database URI. |
| `REDIS_HOST` | `redis` in config, `superset-redis` in compose | Redis host for Superset caches. |
| `REDIS_PORT` | `6379` | Redis port for Superset caches. |
| `CACHE_REDIS_DB` | `1` | Redis DB for Superset cache. |
| `RATELIMIT_STORAGE_URI` | `redis://redis:6379/4` in config, `redis://superset-redis:6379/4` in compose | Superset rate limit storage URI. |
| `SUPERSET_ADMIN_FIRST_NAME` | `Admin` | Superset admin first name for init. |
| `SUPERSET_ADMIN_LAST_NAME` | `User` | Superset admin last name for init. |
| `SUPERSET_ADMIN_EMAIL` | `admin@example.com` | Superset admin email for init. |
| `NODE_ENV` | `production` | chouse-ui runtime environment. |
| `JWT_SECRET` | required | chouse-ui JWT secret. |
| `RBAC_ENCRYPTION_KEY` | required | chouse-ui RBAC encryption key. |
| `RBAC_ENCRYPTION_SALT` | required | chouse-ui RBAC encryption salt. |

## Inspector configuration and validation

Omitted inspector fields use these defaults (also when loading stored configurations):

| Inspector | Defaults |
| --- | --- |
| HTTP | `HEAD`, timeout 1 second, expected status codes `200` and `204`. |
| Ping | 5 packets, interval 1 second, timeout 5 seconds, minimum successful-packet fraction `1.0`. |

Explicit timeouts, intervals and packet counts must be positive. Ping `threshold` is a fraction from `0` to `1` (for example, `0.8` permits up to 20% packet loss). HTTP methods and headers must be valid, and `expected_codes` must contain at least one status code from `100` to `599`. Composite inspectors must contain named inspectors with valid configurations. Invalid API configurations return HTTP `400`.

Route URLs must be absolute `http` or `https` URLs with a hostname. User reports require a UUID `route_id`, known error types and platform, valid latitude/longitude and non-negative latency. The public report endpoint accepts only the `user` source.

HTTP transport failures, including DNS errors, refused connections and request timeouts, produce unsuccessful inspection reports. Parent-context cancellation is an execution error, not evidence of a service outage.

## Development checks

```bash
go test -race ./...
go vet ./...
go build -o /tmp/down-detector ./cmd
```

GitHub Actions runs formatting, vet, race tests, and binary/container builds on `feature/**` pushes and pull requests. Publishing an image from `main` requires these checks to pass. Publishing an image does not itself update the server.

## TODO

### Completed

- [x] Pass contexts through scheduler, inspectors and repositories.
- [x] Load application configuration from environment variables.
- [x] Apply inspector configuration defaults and validate API and stored configurations.
- [x] Delete inspector assignments when a route is deleted (`ON DELETE CASCADE` in PostgreSQL).
- [x] Fix composite summaries, ping packet-loss thresholds and automated report processing.
- [x] Add regression tests and CI checks before publishing images.

### Next steps (priority order)

- [ ] Standardize API error responses and status codes; log internal errors without exposing their details to clients.
- [ ] Add structured request logging with request IDs, status codes and durations, plus route IDs in inspection logs.
- [ ] Add bounded route workers, per-route timeouts and an explicit policy for overlapping scheduler runs.
- [ ] Make route changes and delivery to the ClickHouse projection reliable: transactional event recording, retries and reconciliation after failures.
- [ ] Validate application environment configuration at startup; report invalid values instead of silently falling back to defaults.
- [ ] Implement and configure authentication and CORS middleware according to the intended API access model (only recovery middleware is currently enabled).
- [ ] Add an OpenAPI/Swagger specification covering requests, responses and errors.

### Optional

- [ ] Consider a configuration library such as Viper only if configuration sources or complexity outgrow the current environment-based setup.
