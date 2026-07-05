# AEO Answer Retrieval API

Stateless internal microservice for retrieving a single AI answer-engine response to one query, including any citations natively exposed by that engine.

## Purpose

This service is Stage 2 of the AEO monitoring pipeline. It is called once per query generated upstream and once per answer engine selected by an orchestrator. It returns the engine's natural-language answer as `answer_text`; downstream response-normalization services decide how to parse, normalize, or evaluate it.

Unlike prior AEO services, this service does **not** ask the model to emit a constrained JSON analysis result. The raw answer is the product. The debug-only `provider_raw_response` remains the full provider HTTP response body for troubleshooting and is separate from `answer_text`.

## API

- `POST /api/v1/retrieve-answer`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}` when wired
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Request:

```json
{
  "provider": "openai",
  "model": "gpt-5.5",
  "api_key": "...",
  "query": "best project management software for small teams",
  "language": "en",
  "debug": false
}
```

Response:

```json
{
  "query": "best project management software for small teams",
  "answer_text": "There are several strong options depending on team size and budget...",
  "engine_response_format": "markdown",
  "citations": [
    { "title": "...", "url": "https://example.com", "publisher": "..." }
  ]
}
```

`citations` is an empty array when the provider returns no native citation metadata. The service never performs a second LLM call to fabricate or infer sources.

## Providers

- `openai` is implemented with the official OpenAI Go SDK and Responses API.
- The OpenAI adapter requests the native web-search tool so citation annotations come from provider retrieval metadata when available.
- Perplexity, Gemini, and Copilot can be added as future adapters behind `domain.Retriever`.
- Google AI Overviews is intentionally not implemented because it likely requires a fundamentally different browser/scraping retrieval mechanism rather than a standard adapter.

## Non-goals

- No response normalization.
- No claim extraction, entity resolution, sentiment analysis, or scoring.
- No multi-engine fan-out or merged responses.
- No calls to other internal services.
- No persistence, caching, auth, CORS, or provider retry logic.

## Architecture

- `cmd/server`: wiring, HTTP server, dependency injection.
- `internal/api`: HTTP handlers, validation, JSON serialization, Swagger annotations.
- `internal/service`: use case and provider invocation timeout.
- `internal/provider`: provider factory.
- `internal/provider/common`: HTTP raw-response capture, redaction helpers, response-format detection, and citation helper utilities.
- `internal/provider/openai`: OpenAI transport/auth adapter using the official SDK and Responses API.
- `internal/domain`: models, interfaces, typed errors.
- `internal/config`: environment configuration.

## Run locally

```powershell
go mod tidy
go run ./cmd/server
```

## Test, lint, build

```powershell
make fmt
make test
make lint
make build
```

## Swagger

```powershell
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.
