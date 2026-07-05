# API

## POST `/api/v1/retrieve-answer`

Send one query to one specified answer engine and return its natural answer text plus any natively provided citations.

### Request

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

| Field | Required | Description |
| --- | --- | --- |
| `provider` | yes | Answer engine provider. `openai` is implemented. |
| `model` | yes | Provider model name. |
| `api_key` | yes | Provider API key, request-scoped only. |
| `query` | yes | Query sent to the answer engine verbatim; must be non-blank after trimming. |
| `language` | no | ISO 639-1 language hint. Does not rewrite `query`. |
| `debug` | no | Boolean flag for debug payload inclusion. |

### Success response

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

`engine_response_format` is one of `plain_text`, `markdown`, `html`, or `mixed`. `citations` may be an empty array when the provider returns no native citation metadata.

`answer_text` is not gated by `debug`; it is the primary output. It is returned without normalization, summarization, or restructuring by this service.

### Debug response

When `debug: true`, successful responses include provider transport diagnostics:

```json
{
  "query": "best project management software for small teams",
  "answer_text": "...",
  "engine_response_format": "markdown",
  "citations": [],
  "debug": {
    "provider_raw_response": "...",
    "provider_request_payload": "{... [REDACTED_QUERY] ..., no api_key ...}",
    "duration_ms": 842
  }
}
```

`api_key` is never returned. The debug request payload redacts `query` as `[REDACTED_QUERY]`.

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

- `validation_error` → invalid JSON, missing fields, non-boolean `debug`, invalid `language`, or blank `query`.
- `invalid_provider` → unsupported provider name.
- `provider_unavailable` → provider request failed or returned non-2xx.
- `provider_timeout` → provider call exceeded `PROVIDER_CALL_TIMEOUT`.
- `malformed_provider_response` → provider returned 2xx but no usable answer text.
- `internal_error` → unexpected service failure.

Provider raw responses are included on established provider error paths according to the service debug/error conventions.
