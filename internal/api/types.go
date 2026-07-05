package api

import "aeo-answer-retrieval-api-go/internal/domain"

type RetrieveAnswerRequestDTO struct {
	Provider string  `json:"provider" validate:"required" example:"openai"`
	Model    string  `json:"model" validate:"required" example:"gpt-5.5"`
	APIKey   string  `json:"api_key" validate:"required" example:"sk-..."`
	Query    string  `json:"query" validate:"required" example:"best project management software for small teams"`
	Language *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Debug    bool    `json:"debug,omitempty" example:"false"`
}

type CitationDTO struct {
	Title     string `json:"title,omitempty" example:"Best Project Management Software"`
	URL       string `json:"url" example:"https://example.com/project-management"`
	Publisher string `json:"publisher,omitempty" example:"Example"`
}

type RetrieveAnswerResponseDTO struct {
	Query                string            `json:"query" example:"best project management software for small teams"`
	AnswerText           string            `json:"answer_text" example:"There are several strong options depending on team size and budget..."`
	EngineResponseFormat string            `json:"engine_response_format" enums:"plain_text,markdown,html,mixed" example:"markdown"`
	Citations            []CitationDTO     `json:"citations"`
	Debug                *domain.DebugInfo `json:"debug,omitempty"`
}

func (r RetrieveAnswerRequestDTO) toDomain() domain.RetrieveRequest {
	return domain.RetrieveRequest{
		Provider: r.Provider,
		Model:    r.Model,
		APIKey:   r.APIKey,
		Query:    r.Query,
		Language: r.Language,
		Debug:    r.Debug,
	}
}

func fromDomain(resp *domain.RetrieveResponse, includeDebug bool) RetrieveAnswerResponseDTO {
	citations := make([]CitationDTO, 0)
	if resp != nil && resp.Citations != nil {
		citations = make([]CitationDTO, 0, len(resp.Citations))
		for _, item := range resp.Citations {
			citations = append(citations, CitationDTO{Title: item.Title, URL: item.URL, Publisher: item.Publisher})
		}
	}
	var dbg *domain.DebugInfo
	if includeDebug && resp != nil {
		dbg = resp.Debug
	}
	if resp == nil {
		return RetrieveAnswerResponseDTO{Citations: citations, Debug: dbg}
	}
	return RetrieveAnswerResponseDTO{
		Query:                resp.Query,
		AnswerText:           resp.AnswerText,
		EngineResponseFormat: string(resp.EngineResponseFormat),
		Citations:            citations,
		Debug:                dbg,
	}
}
