package common

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"aeo-answer-retrieval-api-go/internal/domain"
)

var markdownRe = regexp.MustCompile(`(?m)(^#{1,6}\s+|\[[^\]]+\]\([^\)]+\)|\*\*[^*]+\*\*|^[-*+]\s+|^\d+\.\s+|` + "```" + `)`) //nolint:gochecknoglobals

func DetectEngineResponseFormat(text string) domain.EngineResponseFormat {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return domain.EngineResponseFormatPlainText
	}
	hasHTML := strings.Contains(trimmed, "<") && strings.Contains(trimmed, ">") && strings.Contains(strings.ToLower(trimmed), "</")
	hasMarkdown := markdownRe.MatchString(trimmed)
	switch {
	case hasHTML && hasMarkdown:
		return domain.EngineResponseFormatMixed
	case hasHTML:
		return domain.EngineResponseFormatHTML
	case hasMarkdown:
		return domain.EngineResponseFormatMarkdown
	default:
		return domain.EngineResponseFormatPlainText
	}
}

type CitationPayload struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Publisher string `json:"publisher"`
}

func ParseCitationMetadata(raw string) []domain.Citation {
	var payload struct {
		Annotations []CitationPayload `json:"annotations"`
		Citations   []CitationPayload `json:"citations"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return []domain.Citation{}
	}
	items := append(payload.Annotations, payload.Citations...)
	return CitationsFromPayloads(items)
}

func CitationsFromPayloads(items []CitationPayload) []domain.Citation {
	citations := make([]domain.Citation, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		if item.Type != "" && item.Type != "url_citation" {
			continue
		}
		rawURL := strings.TrimSpace(item.URL)
		if rawURL == "" {
			continue
		}
		if _, err := url.ParseRequestURI(rawURL); err != nil {
			continue
		}
		if _, ok := seen[rawURL]; ok {
			continue
		}
		seen[rawURL] = struct{}{}
		citations = append(citations, domain.Citation{
			Title:     strings.TrimSpace(item.Title),
			URL:       rawURL,
			Publisher: strings.TrimSpace(item.Publisher),
		})
	}
	return citations
}
