# Architecture

Stateless internal microservice for drafting or rewriting one content artifact optimized for AI answer-engine extraction, based on one or more caller-supplied recommendations.

## Dependency graph

`cmd/server` wires dependencies into `internal/api`, which calls `internal/service`, which calls the domain provider interface implemented by adapter packages under `internal/provider/{name}`. Provider adapters reuse `internal/provider/common` for prompt, schema, strict parsing, redacted debug payload, and raw response body capture behavior.

```text
cmd/server -> api -> service -> domain.Drafter <- provider/openai
                                      ^                    |
                                      |                    v
                                  provider/common <- provider factory
config ----^
```

## Request lifecycle

1. API receives `POST /api/v1/draft-content`.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES` before JSON parsing. The default is 1 MiB to allow substantial provided `existing_content`.
3. JSON is decoded strictly and validated: required provider/model/API key/entity, a non-empty recommendations array of non-empty strings, optional non-empty existing content, optional ISO 639-1 language, and boolean debug.
4. The handler passes the incoming request context to the service; it does not create provider timeouts itself.
5. Service selects a provider through the factory and wraps exactly one provider call with `PROVIDER_CALL_TIMEOUT`.
6. Provider adapter builds its SDK request from `provider/common` prompt and JSON schema helpers. Optional `existing_content` and `language` are omitted from the prompt when absent.
7. Provider common parsing validates one strict JSON object with `draft_text` and `summary_of_changes`. Arrays, unknown fields, missing fields, empty strings, and trailing data are malformed provider responses.
8. API serializes one response object, not a list.

## Provider prompt contract

The prompt instructs the model to apply every recommendation together, preserve accurate existing content when revising, use direct-answer and concrete language suited to answer-engine extraction, and return JSON only. It explicitly excludes recommendation generation, extractability scoring, extraction simulation, schema markup generation, publishing, content fetching, and calls to other services.

## Security/redaction

Provider API keys are request-scoped only. Never log or persist API keys. `existing_content` and `recommendations` are sensitive by default and are not logged. Debug provider request payloads exclude `api_key` and redact sensitive inputs using placeholders such as `[REDACTED_EXISTING_CONTENT]` and `[REDACTED_RECOMMENDATION]`.

## Statelessness

There is no persistence, cache, mutable global state, retry state, in-memory cross-request state, fetching of external content, or internal service-to-service calls. Each request is handled independently.
