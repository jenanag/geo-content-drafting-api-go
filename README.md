# GEO Content Drafting API

Stateless internal microservice for drafting or rewriting one piece of content optimized for AI answer-engine extraction, based on one or more caller-supplied recommendations.

This service runs after content recommendation and before AI extraction simulation. It consumes recommendations; it does not generate recommendations, score extractability, simulate extraction, publish content, fetch CMS/URL content, generate schema markup, or call other internal services.

## Architecture

- `cmd/server`: wiring, HTTP server, dependency injection.
- `internal/api`: HTTP handlers, validation, JSON serialization, Swagger annotations.
- `internal/service`: use case and provider invocation timeout.
- `internal/provider`: provider factory.
- `internal/provider/common`: shared prompt, strict one-object schema, parser, redacted debug payload, and raw response capture helpers.
- `internal/provider/openai`: OpenAI transport/auth adapter using the official SDK and Responses API.
- `internal/domain`: models, interfaces, typed errors.
- `internal/config`: environment configuration.

## API

- `POST /api/v1/draft-content`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}` when configured and wired
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Request fields:

- `provider`, `model`, `api_key`, `entity`, and non-empty `recommendations` are required.
- `existing_content` and `language` are optional and omitted from the provider prompt when absent.
- `language`, when supplied, must be an ISO 639-1 two-letter hint.
- `debug` is optional and must be boolean when present.

Response is one object, not a list:

```json
{
  "draft_text": "Acme Corp offers project management software built for distributed teams...",
  "summary_of_changes": "Added a direct-answer opening and comparison-focused details."
}
```

## Security and logging

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `existing_content` and `recommendations` are sensitive by default and are not logged. Debug provider request payloads redact both existing content and recommendations and exclude `api_key`.

The default `MAX_REQUEST_BODY_BYTES` is 1 MiB to allow substantial `existing_content` passages; override it with the environment variable when needed.

## Run locally

```bash
go mod download
go run ./cmd/server
```

## Test, lint, build

```bash
make fmt
make test
make lint
make build
```

## Swagger

```bash
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.

## Docker

```bash
docker compose up --build
```

## Adding a provider

Add a new adapter under `internal/provider/{name}` that implements `domain.Drafter`, then add it to `Factory.NewDrafter`. Reuse `internal/provider/common` for shared prompt/schema/parser/raw-capture behavior where possible. Keep transport and auth adapter-specific.
