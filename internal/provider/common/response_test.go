package common

import (
	"testing"

	"aeo-answer-retrieval-api-go/internal/domain"
)

func TestDetectEngineResponseFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want domain.EngineResponseFormat
	}{
		{name: "plain", text: "There are several strong options depending on budget.", want: domain.EngineResponseFormatPlainText},
		{name: "markdown", text: "## Options\n- Asana\n- Trello", want: domain.EngineResponseFormatMarkdown},
		{name: "html", text: "<p>There are several options.</p>", want: domain.EngineResponseFormatHTML},
		{name: "mixed", text: "## Options\n<p>Asana</p>", want: domain.EngineResponseFormatMixed},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := DetectEngineResponseFormat(tt.text); got != tt.want {
				t.Fatalf("DetectEngineResponseFormat() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseCitationMetadata(t *testing.T) {
	t.Parallel()

	raw := `{"annotations":[{"type":"url_citation","title":"Example","url":"https://example.com","publisher":"Example Inc"}]}`
	citations := ParseCitationMetadata(raw)
	if len(citations) != 1 {
		t.Fatalf("len(citations) = %d, want 1", len(citations))
	}
	if citations[0].Title != "Example" || citations[0].URL != "https://example.com" || citations[0].Publisher != "Example Inc" {
		t.Fatalf("unexpected citation: %+v", citations[0])
	}
}

func TestParseCitationMetadataNoneAndMalformed(t *testing.T) {
	t.Parallel()

	if got := ParseCitationMetadata(`{"annotations":[]}`); len(got) != 0 {
		t.Fatalf("empty annotations len = %d, want 0", len(got))
	}
	if got := ParseCitationMetadata(`not-json`); len(got) != 0 {
		t.Fatalf("malformed metadata len = %d, want 0", len(got))
	}
}

func TestCitationsFromPayloadsOmitsMalformed(t *testing.T) {
	t.Parallel()

	got := CitationsFromPayloads([]CitationPayload{
		{Type: "url_citation", Title: "Bad", URL: "not a url"},
		{Type: "file_citation", Title: "Wrong type", URL: "https://example.com/file"},
		{Type: "url_citation", Title: "Good", URL: "https://example.com/good"},
		{Type: "url_citation", Title: "Duplicate", URL: "https://example.com/good"},
	})
	if len(got) != 1 {
		t.Fatalf("len(citations) = %d, want 1: %+v", len(got), got)
	}
	if got[0].Title != "Good" || got[0].URL != "https://example.com/good" {
		t.Fatalf("unexpected citation: %+v", got[0])
	}
}
