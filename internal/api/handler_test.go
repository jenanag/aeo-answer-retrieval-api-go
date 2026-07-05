package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aeo-answer-retrieval-api-go/internal/domain"
)

type mockUseCase struct {
	resp *domain.RetrieveResponse
	err  error
	req  domain.RetrieveRequest
}

func (m *mockUseCase) RetrieveAnswer(_ context.Context, req domain.RetrieveRequest) (*domain.RetrieveResponse, error) {
	m.req = req
	return m.resp, m.err
}

func newTestHandler(t *testing.T, svc *mockUseCase) *Handler {
	t.Helper()
	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatalf("NewRequestValidator() error = %v", err)
	}
	return NewHandler(svc, validator, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), 32768, true)
}

func performRetrieve(t *testing.T, h *Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/retrieve-answer", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.RetrieveAnswer(rec, req)
	return rec
}

func TestRetrieveAnswerSuccessWithCitations(t *testing.T) {
	t.Parallel()

	svc := &mockUseCase{resp: &domain.RetrieveResponse{
		Query:                "best tools",
		AnswerText:           "## Best tools\n- Asana",
		EngineResponseFormat: domain.EngineResponseFormatMarkdown,
		Citations:            []domain.Citation{{Title: "Example", URL: "https://example.com", Publisher: "Example"}},
		Debug:                &domain.DebugInfo{ProviderRawResponse: `{"ok":true}`, ProviderRequestPayload: `{"input":"[REDACTED_QUERY]"}`, DurationMS: 10},
	}}
	rec := performRetrieve(t, newTestHandler(t, svc), `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"best tools","debug":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got RetrieveAnswerResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.AnswerText != "## Best tools\n- Asana" || got.EngineResponseFormat != "markdown" || len(got.Citations) != 1 {
		t.Fatalf("unexpected response: %+v", got)
	}
	if got.Debug == nil || strings.Contains(got.Debug.ProviderRequestPayload, "key") {
		t.Fatalf("debug missing or leaked key: %+v", got.Debug)
	}
}

func TestRetrieveAnswerSuccessNoCitationsDebugFalse(t *testing.T) {
	t.Parallel()

	svc := &mockUseCase{resp: &domain.RetrieveResponse{
		Query:                "best tools",
		AnswerText:           "Plain answer",
		EngineResponseFormat: domain.EngineResponseFormatPlainText,
		Citations:            []domain.Citation{},
		Debug:                &domain.DebugInfo{ProviderRawResponse: `{"ok":true}`, ProviderRequestPayload: `{"input":"[REDACTED_QUERY]"}`, DurationMS: 10},
	}}
	rec := performRetrieve(t, newTestHandler(t, svc), `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"best tools"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got RetrieveAnswerResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Citations == nil || len(got.Citations) != 0 {
		t.Fatalf("citations = %#v, want empty array", got.Citations)
	}
	if got.Debug != nil {
		t.Fatalf("debug = %+v, want nil", got.Debug)
	}
}

func TestRetrieveAnswerValidationAndUnalteredQuery(t *testing.T) {
	t.Parallel()

	svc := &mockUseCase{resp: &domain.RetrieveResponse{Query: "  exact query  ", AnswerText: "Answer", EngineResponseFormat: domain.EngineResponseFormatPlainText, Citations: []domain.Citation{}}}
	lang := "en"
	_ = lang
	rec := performRetrieve(t, newTestHandler(t, svc), `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"  exact query  ","language":"en"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.req.Query != "  exact query  " {
		t.Fatalf("query sent to service = %q, want unaltered", svc.req.Query)
	}
	if svc.req.Language == nil || *svc.req.Language != "en" {
		t.Fatalf("language = %+v, want en", svc.req.Language)
	}

	rec = performRetrieve(t, newTestHandler(t, &mockUseCase{}), `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"   "}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("whitespace query status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = performRetrieve(t, newTestHandler(t, &mockUseCase{}), `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"x","debug":"yes"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "debug must be a boolean") {
		t.Fatalf("debug validation status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestRetrieveAnswerProviderErrors(t *testing.T) {
	t.Parallel()

	debug := &domain.DebugInfo{ProviderRawResponse: `{"error":"bad"}`, ProviderRequestPayload: `{"input":"[REDACTED_QUERY]"}`, DurationMS: 10}
	tests := []struct {
		name       string
		err        error
		debug      bool
		wantStatus int
		wantCode   string
		wantDebug  bool
	}{
		{name: "malformed", err: domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", nil, debug), wantStatus: http.StatusBadGateway, wantCode: domain.CodeMalformedProviderResponse},
		{name: "unavailable debug", err: domain.NewProviderDebugError(domain.CodeProviderUnavailable, "provider request failed", nil, debug), debug: true, wantStatus: http.StatusBadGateway, wantCode: domain.CodeProviderUnavailable, wantDebug: true},
		{name: "timeout", err: domain.NewError(domain.CodeProviderTimeout, "provider request timed out", context.DeadlineExceeded), wantStatus: http.StatusGatewayTimeout, wantCode: domain.CodeProviderTimeout},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body := `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"best tools"}`
			if tt.debug {
				body = `{"provider":"openai","model":"gpt-5.5","api_key":"key","query":"best tools","debug":true}`
			}
			rec := performRetrieve(t, newTestHandler(t, &mockUseCase{err: tt.err}), body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			var got domain.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal error response: %v", err)
			}
			if got.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", got.Code, tt.wantCode)
			}
			if (got.Debug != nil) != tt.wantDebug {
				t.Fatalf("debug presence = %t, want %t", got.Debug != nil, tt.wantDebug)
			}
			if !tt.debug && tt.wantCode != domain.CodeProviderTimeout && got.ProviderRawResponse == "" {
				t.Fatalf("provider_raw_response missing on non-debug provider error")
			}
		})
	}
}

func TestHealthHandlers(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, &mockUseCase{})
	for _, tc := range []struct {
		name string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{name: "live", fn: h.Live},
		{name: "ready", fn: h.Ready},
		{name: "health", fn: h.Health},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/"+tc.name, nil)
		tc.fn(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", tc.name, rec.Code)
		}
	}
}

func TestReadyNotReady(t *testing.T) {
	t.Parallel()

	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatalf("NewRequestValidator() error = %v", err)
	}
	h := NewHandler(&mockUseCase{}, validator, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), 32768, false)
	rec := httptest.NewRecorder()
	h.Ready(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDefaultMessageInternal(t *testing.T) {
	t.Parallel()
	if got := defaultMessage(domain.CodeInternalError); got != "internal server error" {
		t.Fatalf("defaultMessage = %q", got)
	}
	_ = time.Millisecond
}

func TestValidationDecodeMessagesAndDefaults(t *testing.T) {
	t.Parallel()

	if got := validationDecodeMessage(&http.MaxBytesError{Limit: 1}); got != "request body too large" {
		t.Fatalf("validationDecodeMessage(max bytes) = %q", got)
	}
	if got := validationDecodeMessage(errors.New("json: cannot unmarshal string into Go value of type bool")); got != "debug must be a boolean" {
		t.Fatalf("validationDecodeMessage(bool) = %q", got)
	}
	for code, want := range map[string]string{
		domain.CodeValidationError:           "validation failed",
		domain.CodeInvalidProvider:           "unsupported provider",
		domain.CodeProviderUnavailable:       "provider unavailable",
		domain.CodeProviderTimeout:           "provider request timed out",
		domain.CodeMalformedProviderResponse: "provider response could not be parsed",
		"unknown":                            "internal server error",
	} {
		if got := defaultMessage(code); got != want {
			t.Fatalf("defaultMessage(%q) = %q, want %q", code, got, want)
		}
	}
}

func TestDebugInfoForRawOnlyError(t *testing.T) {
	t.Parallel()

	err := &domain.AppError{Code: domain.CodeProviderUnavailable, ProviderRawResponse: "raw only"}
	info := debugInfoForError(err)
	if info == nil || info.ProviderRawResponse != "raw only" {
		t.Fatalf("debugInfoForError = %+v", info)
	}
}
