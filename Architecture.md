# Architecture

AEO Answer Retrieval API is a stateless Stage 2 AEO pipeline service. It sends exactly one caller-provided `query` to one specified answer engine and returns the answer engine's actual natural-language `answer_text`, response-format metadata, and any citations natively exposed by that provider.

## Why this service differs from other AEO services

Most sibling AEO/GEO services ask an LLM to analyze input and return constrained JSON. This service intentionally does not constrain the answer into a JSON schema because the answer itself is the observable product: it should represent what a user would see from the engine. `answer_text` is therefore a normal successful response field, not a debug artifact.

`debug.provider_raw_response` remains available for the lower-level raw HTTP body from the provider. It is request-scoped, excludes `api_key`, and is only returned on debug success or established provider error paths.

## Dependency graph

```text
cmd/server -> api -> service -> domain.Retriever <- provider/openai
                                      ^                    |
                                      |                    v
                                  provider/common <- provider factory
config ----^
```

## Request lifecycle

1. API receives `POST /api/v1/retrieve-answer`.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES` before strict JSON parsing.
3. Validation requires `provider`, `model`, `api_key`, and non-blank `query`; optional `language` must be ISO 639-1.
4. The service selects a single provider adapter through the factory and wraps exactly one provider call with `PROVIDER_CALL_TIMEOUT`.
5. The OpenAI adapter sends the query text unaltered as the Responses API input. If `language` is provided, it is included only as an instruction hint.
6. The adapter enables the native web-search tool for OpenAI so URL citations come from response annotations when available.
7. The adapter returns `answer_text`, detects `engine_response_format` (`plain_text`, `markdown`, `html`, `mixed`), and structurally extracts native URL citation annotations.
8. API serializes `query`, `answer_text`, `engine_response_format`, and `citations`. Debug details are included only when requested.

## Provider strategy

The provider boundary is `domain.Retriever`. Adapters should:

- reuse a single HTTP client constructed at wiring time;
- keep API keys request-scoped only;
- surface non-2xx provider failures as `provider_unavailable`;
- surface unusable successful responses as `malformed_provider_response`;
- parse only native citation metadata, never synthesized source lists requested from a model.

Implemented now: OpenAI via the official Go SDK and Responses API.

Future standard adapters may include Perplexity, Gemini, and Copilot. Google AI Overviews is explicitly out of scope for this adapter pattern because no stable public API is assumed; it may require browser automation or scraping with separate legal/ToS review and a different architecture.

## Security/redaction

Never log `api_key` or raw `query`. Provider debug request payloads redact the query as `[REDACTED_QUERY]`. `answer_text` is returned to the caller as normal response content but is not logged by default.

## Non-goals

- No response normalization.
- No multi-engine fan-out or merging.
- No mention extraction, claim extraction, entity resolution, sentiment, confidence scoring, or verdicts.
- No calls to other internal services.
- No persistence, cache, retries, CORS, or authentication layer.

## Statelessness

There is no persistence, cache, mutable global state, retry state, or in-memory cross-request state. Each request is handled independently.
