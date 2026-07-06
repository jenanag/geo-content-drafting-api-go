# API

## POST `/api/v1/draft-content`

Draft or rewrite a single piece of content, applying the given recommendations coherently, optimized for AI answer-engine extraction.

Request:

```json
{
  "provider": "openai",
  "model": "gpt-5.5",
  "api_key": "...",
  "entity": "Acme Corp",
  "recommendations": [
    "Add a dedicated comparison page contrasting Acme Corp with top remote-team-focused competitors.",
    "Include a direct-answer summary paragraph near the top."
  ],
  "existing_content": "Acme Corp offers project management software for teams of all sizes...",
  "language": "en",
  "debug": false
}
```

Required fields: `provider`, `model`, `api_key`, `entity`, and `recommendations`. `recommendations` must contain at least one non-empty string. `existing_content` and `language` are optional nil-able fields; if omitted, they are omitted from the provider prompt. If supplied, `existing_content` and `language` must be non-empty, and `language` must be ISO 639-1.

Response is one object, not a list:

```json
{
  "draft_text": "Acme Corp offers project management software built for teams of all sizes, including fully remote and distributed teams...",
  "summary_of_changes": "Added a direct-answer opening sentence and comparison-focused remote-team feature details."
}
```

`draft_text` is the drafted or revised plain-text content. `summary_of_changes` describes changes relative to `existing_content`, or describes coverage for a fresh draft.

Debug response includes a redacted provider request payload and raw provider response:

```json
{
  "draft_text": "...",
  "summary_of_changes": "...",
  "debug": {
    "provider_raw_response": "...",
    "provider_request_payload": "{... redacted existing_content and recommendations, no api_key ...}",
    "duration_ms": 842
  }
}
```

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `existing_content` and `recommendations` are sensitive by default and are not logged.

## Non-goals

The service does not generate recommendations, simulate extraction, score citability/extractability, create schema markup, publish content, fetch existing content from a CMS/URL, or call other internal services.

## Health

```json
GET /live   -> 200 {"status":"ok"}
GET /ready  -> 200 {"status":"ready"}
GET /health -> 200 {"status":"healthy"}
```

If not ready:

```json
{"code":"internal_error","message":"service not ready"}
```

## Errors

Provider failures use `provider_unavailable`, provider timeouts use `provider_timeout`, malformed provider JSON uses `malformed_provider_response`, unsupported provider names use `invalid_provider`, and request validation failures use `validation_error`.
