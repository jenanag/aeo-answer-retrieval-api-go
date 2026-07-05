package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"aeo-answer-retrieval-api-go/internal/domain"
	"aeo-answer-retrieval-api-go/internal/provider/common"

	openai "github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

const defaultBaseURL = "https://api.openai.com/v1"

type OpenAIProvider struct {
	httpClient *http.Client
	baseURL    string
}

func NewOpenAIProvider(httpClient *http.Client) *OpenAIProvider {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &OpenAIProvider{httpClient: httpClient, baseURL: defaultBaseURL}
}

func NewOpenAIProviderWithBaseURL(httpClient *http.Client, baseURL string) *OpenAIProvider {
	provider := NewOpenAIProvider(httpClient)
	if baseURL != "" {
		provider.baseURL = baseURL
	}
	return provider
}

func (p *OpenAIProvider) Retrieve(ctx context.Context, req domain.RetrieveRequest) (*domain.RetrieveResponse, error) {
	var rawResponseBody string
	client := openai.NewClient(
		option.WithAPIKey(req.APIKey),
		option.WithBaseURL(p.baseURL),
		option.WithHTTPClient(p.httpClient),
		option.WithMaxRetries(0),
		option.WithMiddleware(captureRawResponseBody(&rawResponseBody)),
	)

	params := responseParams(req)
	debug := &domain.DebugInfo{ProviderRequestPayload: providerRequestPayload(req)}

	started := time.Now()
	result, err := client.Responses.New(ctx, params)
	debug.DurationMS = time.Since(started).Milliseconds()
	debug.ProviderRawResponse = rawResponseBody
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, domain.NewProviderDebugError(domain.CodeProviderTimeout, "provider request timed out", ctx.Err(), debug)
		}
		return nil, domain.NewProviderDebugError(domain.CodeProviderUnavailable, "provider request failed", err, debug)
	}

	answerText := result.OutputText()
	if strings.TrimSpace(answerText) == "" {
		return nil, domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response did not include answer text", nil, debug)
	}

	return &domain.RetrieveResponse{
		Query:                req.Query,
		AnswerText:           answerText,
		EngineResponseFormat: common.DetectEngineResponseFormat(answerText),
		Citations:            citationsFromResponse(result),
		Debug:                debug,
	}, nil
}

func responseParams(req domain.RetrieveRequest) responses.ResponseNewParams {
	return responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(common.BuildUserInput(req))},
		Instructions: openai.String(common.SystemInstructions(req)),
		Model:        req.Model,
		Store:        openai.Bool(false),
		Tools: []responses.ToolUnionParam{
			responses.ToolParamOfWebSearchPreview(responses.WebSearchToolTypeWebSearchPreview),
		},
	}
}

func citationsFromResponse(resp *responses.Response) []domain.Citation {
	if resp == nil {
		return []domain.Citation{}
	}
	payloads := make([]common.CitationPayload, 0)
	for _, item := range resp.Output {
		if item.Type != "message" {
			continue
		}
		message := item.AsMessage()
		for _, content := range message.Content {
			if content.Type != "output_text" {
				continue
			}
			for _, annotation := range content.Annotations {
				if annotation.Type != "url_citation" {
					continue
				}
				payloads = append(payloads, common.CitationPayload{Type: annotation.Type, Title: annotation.Title, URL: annotation.URL})
			}
		}
	}
	return common.CitationsFromPayloads(payloads)
}

func providerRequestPayload(req domain.RetrieveRequest) string {
	payload := map[string]any{
		"input":        common.BuildRedactedUserInput(req),
		"instructions": common.SystemInstructions(req),
		"model":        req.Model,
		"store":        false,
		"tools": []map[string]any{
			{"type": string(responses.WebSearchToolTypeWebSearchPreview)},
		},
	}
	// api_key is used only as an Authorization header by the SDK. It is explicitly
	// excluded from this redacted debug payload and must never be added here.
	body, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(body)
}

func captureRawResponseBody(raw *string) option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		resp, err := next(req)
		if err != nil {
			return resp, err
		}
		return common.CaptureResponseBody(resp, raw)
	}
}
