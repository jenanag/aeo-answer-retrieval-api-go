package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aeo-answer-retrieval-api-go/internal/domain"

	"github.com/openai/openai-go/responses"
)

func TestProviderRequestPayloadRedactsQueryAndExcludesAPIKey(t *testing.T) {
	t.Parallel()

	payload := providerRequestPayload(domain.RetrieveRequest{
		Provider: "openai",
		Model:    "gpt-5.5",
		APIKey:   "secret-key",
		Query:    "sensitive query",
	})
	if strings.Contains(payload, "secret-key") {
		t.Fatalf("payload contains api key: %s", payload)
	}
	if strings.Contains(payload, "sensitive query") {
		t.Fatalf("payload contains raw query: %s", payload)
	}
	if !strings.Contains(payload, "[REDACTED_QUERY]") {
		t.Fatalf("payload missing redacted query: %s", payload)
	}
	if !strings.Contains(payload, "web_search_preview") {
		t.Fatalf("payload missing web search tool: %s", payload)
	}
}

func TestResponseParamsSendsQueryUnalteredWhenLanguageProvided(t *testing.T) {
	t.Parallel()

	language := "en"
	query := "  best project management software?  "
	params := responseParams(domain.RetrieveRequest{Model: "gpt-5.5", Query: query, Language: &language})
	body, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	encoded := string(body)
	if !strings.Contains(encoded, query) {
		t.Fatalf("request body does not include unaltered query %q: %s", query, encoded)
	}
	if !strings.Contains(encoded, "Prefer answering in ISO 639-1 language: en") {
		t.Fatalf("request body missing language hint: %s", encoded)
	}
}

func TestCitationsFromResponse(t *testing.T) {
	t.Parallel()

	raw := `{
	  "id":"resp_1",
	  "object":"response",
	  "created_at":0,
	  "error":null,
	  "incomplete_details":null,
	  "instructions":null,
	  "metadata":{},
	  "model":"gpt-5.5",
	  "output":[{"id":"msg_1","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"Answer","annotations":[{"type":"url_citation","start_index":0,"end_index":6,"title":"Example","url":"https://example.com"},{"type":"file_citation","file_id":"file","filename":"file.txt","index":0}]}]}],
	  "parallel_tool_calls":false,
	  "temperature":1,
	  "tool_choice":"auto",
	  "tools":[],
	  "top_p":1,
	  "background":false,
	  "max_output_tokens":null,
	  "max_tool_calls":null,
	  "previous_response_id":null,
	  "prompt":null,
	  "prompt_cache_key":null,
	  "reasoning":{},
	  "safety_identifier":null,
	  "service_tier":"auto",
	  "status":"completed",
	  "text":{},
	  "top_logprobs":0,
	  "truncation":"disabled",
	  "usage":null,
	  "user":null
	}`
	var resp responses.Response
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	citations := citationsFromResponse(&resp)
	if len(citations) != 1 {
		t.Fatalf("len(citations) = %d, want 1: %+v", len(citations), citations)
	}
	if citations[0].Title != "Example" || citations[0].URL != "https://example.com" {
		t.Fatalf("unexpected citation: %+v", citations[0])
	}
}

func TestCitationsFromResponseNone(t *testing.T) {
	t.Parallel()

	if got := citationsFromResponse(&responses.Response{}); len(got) != 0 {
		t.Fatalf("len(citations) = %d, want 0", len(got))
	}
}

func TestRetrieveWithMockedOpenAI(t *testing.T) {
	t.Parallel()

	var requestBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requestBody = string(body)
		_ = r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(openAISuccessResponse()))
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	resp, err := provider.Retrieve(context.Background(), domain.RetrieveRequest{Provider: "openai", Model: "gpt-5.5", APIKey: "key", Query: "best tools"})
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	if resp.Query != "best tools" || resp.AnswerText != "## Answer\n- Item" || resp.EngineResponseFormat != domain.EngineResponseFormatMarkdown {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if len(resp.Citations) != 1 || resp.Citations[0].URL != "https://example.com" {
		t.Fatalf("citations = %+v", resp.Citations)
	}
	if resp.Debug == nil || resp.Debug.ProviderRawResponse == "" || resp.Debug.ProviderRequestPayload == "" {
		t.Fatalf("missing debug: %+v", resp.Debug)
	}
	if strings.Contains(requestBody, "api_key") || !strings.Contains(requestBody, "web_search_preview") {
		t.Fatalf("unexpected provider request body: %s", requestBody)
	}
}

func TestRetrieveMalformedUnavailableAndTimeout(t *testing.T) {
	t.Parallel()

	t.Run("malformed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			malformed := strings.Replace(openAISuccessResponse(), `"text":"## Answer\n- Item"`, `"text":""`, 1)
			_, _ = w.Write([]byte(malformed))
		}))
		defer server.Close()
		provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
		_, err := provider.Retrieve(context.Background(), domain.RetrieveRequest{Model: "gpt-5.5", APIKey: "key", Query: "q"})
		if domain.ErrorCode(err) != domain.CodeMalformedProviderResponse {
			t.Fatalf("ErrorCode = %q, err = %v", domain.ErrorCode(err), err)
		}
	})

	t.Run("unavailable", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, `{"error":"down"}`, http.StatusBadGateway)
		}))
		defer server.Close()
		provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
		_, err := provider.Retrieve(context.Background(), domain.RetrieveRequest{Model: "gpt-5.5", APIKey: "key", Query: "q"})
		if domain.ErrorCode(err) != domain.CodeProviderUnavailable {
			t.Fatalf("ErrorCode = %q, err = %v", domain.ErrorCode(err), err)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(50 * time.Millisecond)
			_, _ = w.Write([]byte(openAISuccessResponse()))
		}))
		defer server.Close()
		provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		defer cancel()
		_, err := provider.Retrieve(ctx, domain.RetrieveRequest{Model: "gpt-5.5", APIKey: "key", Query: "q"})
		if domain.ErrorCode(err) != domain.CodeProviderTimeout {
			t.Fatalf("ErrorCode = %q, err = %v", domain.ErrorCode(err), err)
		}
	})
}

func openAISuccessResponse() string {
	return `{"id":"resp_1","object":"response","created_at":0,"error":null,"incomplete_details":null,"instructions":null,"metadata":{},"model":"gpt-5.5","output":[{"id":"msg_1","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"## Answer\n- Item","annotations":[{"type":"url_citation","start_index":0,"end_index":6,"title":"Example","url":"https://example.com"}]}]}],"parallel_tool_calls":false,"temperature":1,"tool_choice":"auto","tools":[],"top_p":1,"background":false,"max_output_tokens":null,"max_tool_calls":null,"previous_response_id":null,"prompt":null,"prompt_cache_key":null,"reasoning":{},"safety_identifier":null,"service_tier":"auto","status":"completed","text":{},"top_logprobs":0,"truncation":"disabled","usage":null,"user":null}`
}
