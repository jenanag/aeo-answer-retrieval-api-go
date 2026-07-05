package domain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	CodeValidationError           = "validation_error"
	CodeInvalidProvider           = "invalid_provider"
	CodeProviderUnavailable       = "provider_unavailable"
	CodeProviderTimeout           = "provider_timeout"
	CodeMalformedProviderResponse = "malformed_provider_response"
	CodeInternalError             = "internal_error"
)

// RetrieveRequest is the domain request. Optional fields are pointers so nil means not provided.
type RetrieveRequest struct {
	Provider string  `json:"provider" validate:"required"`
	Model    string  `json:"model" validate:"required"`
	APIKey   string  `json:"api_key" validate:"required"`
	Query    string  `json:"query" validate:"required"`
	Language *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic"`
	Debug    bool    `json:"debug,omitempty"`
}

type EngineResponseFormat string

const (
	EngineResponseFormatPlainText EngineResponseFormat = "plain_text"
	EngineResponseFormatMarkdown  EngineResponseFormat = "markdown"
	EngineResponseFormatHTML      EngineResponseFormat = "html"
	EngineResponseFormatMixed     EngineResponseFormat = "mixed"
)

type Citation struct {
	Title     string `json:"title,omitempty"`
	URL       string `json:"url"`
	Publisher string `json:"publisher,omitempty"`
}

type RetrieveResponse struct {
	Query                string               `json:"query"`
	AnswerText           string               `json:"answer_text"`
	EngineResponseFormat EngineResponseFormat `json:"engine_response_format"`
	Citations            []Citation           `json:"citations"`
	Debug                *DebugInfo           `json:"debug,omitempty"`
}

type DebugInfo struct {
	ProviderRawResponse    string `json:"provider_raw_response,omitempty"`
	ProviderRequestPayload string `json:"provider_request_payload,omitempty"`
	DurationMS             int64  `json:"duration_ms"`
}

type ErrorResponse struct {
	Code                string     `json:"code"`
	Message             string     `json:"message"`
	ProviderRawResponse string     `json:"provider_raw_response,omitempty"`
	Debug               *DebugInfo `json:"debug,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

type ProviderMetadata struct {
	RawResponse    string
	RequestPayload string
	Duration       time.Duration
}

type AppError struct {
	Code                string
	Message             string
	Err                 error
	ProviderRawResponse string
	Metadata            ProviderMetadata
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Err.Error())
	}
	return e.Code + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func NewError(code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NewProviderDebugError(code, message string, err error, debug *DebugInfo) *AppError {
	appErr := &AppError{Code: code, Message: message, Err: err}
	if debug != nil {
		appErr.ProviderRawResponse = debug.ProviderRawResponse
		appErr.Metadata = ProviderMetadata{RawResponse: debug.ProviderRawResponse, RequestPayload: debug.ProviderRequestPayload, Duration: time.Duration(debug.DurationMS) * time.Millisecond}
	}
	return appErr
}

func ProviderRawResponse(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.ProviderRawResponse != "" {
			return appErr.ProviderRawResponse
		}
		return appErr.Metadata.RawResponse
	}
	return ""
}

func ProviderDebugInfo(err error) *DebugInfo {
	var appErr *AppError
	if errors.As(err, &appErr) {
		meta := appErr.Metadata
		if meta.RawResponse != "" || meta.RequestPayload != "" || meta.Duration > 0 {
			return &DebugInfo{ProviderRawResponse: meta.RawResponse, ProviderRequestPayload: meta.RequestPayload, DurationMS: meta.Duration.Milliseconds()}
		}
	}
	return nil
}

func HTTPStatusForCode(code string) int {
	switch code {
	case CodeValidationError, CodeInvalidProvider:
		return http.StatusBadRequest
	case CodeProviderUnavailable, CodeMalformedProviderResponse:
		return http.StatusBadGateway
	case CodeProviderTimeout:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func ErrorCode(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeProviderTimeout
	}
	return CodeInternalError
}

type Retriever interface {
	Retrieve(ctx context.Context, req RetrieveRequest) (*RetrieveResponse, error)
}

type RetrieverFactory interface {
	NewRetriever(provider string) (Retriever, error)
}
