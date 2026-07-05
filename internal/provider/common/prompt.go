package common

import (
	"strings"

	"aeo-answer-retrieval-api-go/internal/domain"
)

const (
	ResponseSchemaName = "answer_retrieval_response"
	RedactedInput      = "[REDACTED_QUERY]"
)

func SystemInstructions(req domain.RetrieveRequest) string {
	instructions := []string{
		"Answer the user's query naturally and directly.",
		"Use web search when available and include citations only through native response annotations.",
		"Do not output JSON unless that is the natural answer format for the query.",
	}
	if req.Language != nil && *req.Language != "" {
		instructions = append(instructions, "Prefer answering in ISO 639-1 language: "+*req.Language+".")
	}
	return strings.Join(instructions, " ")
}

func BuildUserInput(req domain.RetrieveRequest) string {
	return req.Query
}

func BuildRedactedUserInput(req domain.RetrieveRequest) string {
	redacted := req
	redacted.Query = RedactedInput
	return BuildUserInput(redacted)
}

func ResponseSchema() map[string]any {
	return map[string]any{}
}
