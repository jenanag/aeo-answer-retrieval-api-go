package common

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"aeo-answer-retrieval-api-go/internal/domain"
)

func TestPromptHelpers(t *testing.T) {
	t.Parallel()

	language := "en"
	req := domain.RetrieveRequest{Query: "exact query", Language: &language}
	if got := BuildUserInput(req); got != "exact query" {
		t.Fatalf("BuildUserInput = %q", got)
	}
	if got := BuildRedactedUserInput(req); got != RedactedInput {
		t.Fatalf("BuildRedactedUserInput = %q", got)
	}
	instructions := SystemInstructions(req)
	if !strings.Contains(instructions, "Prefer answering in ISO 639-1 language: en") || strings.Contains(instructions, "exact query") {
		t.Fatalf("unexpected instructions: %s", instructions)
	}
	if schema := ResponseSchema(); len(schema) != 0 {
		t.Fatalf("ResponseSchema = %+v, want empty", schema)
	}
}

func TestCaptureResponseBody(t *testing.T) {
	t.Parallel()

	var raw string
	resp := &http.Response{Body: io.NopCloser(strings.NewReader("provider body"))}
	captured, err := CaptureResponseBody(resp, &raw)
	if err != nil {
		t.Fatalf("CaptureResponseBody() error = %v", err)
	}
	body, err := io.ReadAll(captured.Body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if raw != "provider body" || string(body) != "provider body" {
		t.Fatalf("raw/body = %q/%q", raw, string(body))
	}
}
