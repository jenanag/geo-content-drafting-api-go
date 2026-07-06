# Contributing

## Service scope

`geo-content-drafting-api-go` has one responsibility: produce one drafted or rewritten content artifact from caller-supplied recommendations and optional caller-supplied existing content.

Do not add recommendation generation, extraction simulation, citability/extractability scoring, schema markup generation, publishing, external content fetching, internal service calls, persistence, caching, or batch job behavior.

## API shape

Keep `POST /api/v1/draft-content` one-to-one: one request produces one response object with `draft_text` and `summary_of_changes`. Do not reintroduce a list wrapper around output.

`recommendations` may contain multiple instructions because they jointly inform one draft; this is not independent batch processing.

## Validation and security

- Require `provider`, `model`, `api_key`, `entity`, and at least one non-empty recommendation.
- `existing_content` and `language` must remain optional pointer/nil-able fields.
- Omit absent optional fields from provider prompts.
- Validate `language` as ISO 639-1 when present.
- Keep `api_key` request-scoped only.
- Do not log `existing_content` or `recommendations`.
- Keep debug provider payloads redacted and free of `api_key`.

## Checks before submitting

```bash
go mod tidy
make fmt
make test
make swagger
make lint
```

Maintain at least 80% coverage for changed packages and keep Swagger/docs aligned with the actual request and response schema.

