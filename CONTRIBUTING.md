# Contributing

## Service contract

AEO Answer Retrieval API retrieves one natural answer from one answer engine for one query. Keep `answer_text` as the primary output and do not hide it behind `debug`.

## Implementation rules

- Do not add multi-engine fan-out to this service.
- Do not normalize, score, summarize, or evaluate the returned answer.
- Do not ask a model to fabricate citations or emit a separate citations JSON block.
- Extract citations only from native provider metadata.
- Keep `query` unaltered when sending it to the provider. Optional `language` may only be a provider instruction hint.
- Never log `api_key` or raw `query`.
- Redact debug provider request payloads with `[REDACTED_QUERY]` and exclude `api_key`.
- Preserve request-scoped provider API keys; do not persist or cache credentials.

## Providers

OpenAI is implemented. Future Perplexity, Gemini, or Copilot adapters should implement `domain.Retriever` and be wired through `internal/provider.Factory`.

Do not add Google AI Overviews as a normal provider adapter unless a stable official API exists. If retrieval requires browser automation or scraping, it needs separate architecture and legal/ToS review.

## Checks

Run before submitting changes:

```bash
go mod tidy
go test ./...
make test
make swagger
make lint
```

The service should maintain at least 80% total coverage excluding generated/tooling constraints.

