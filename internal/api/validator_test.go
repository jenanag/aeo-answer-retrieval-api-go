package api

import "testing"

func TestRequestValidator(t *testing.T) {
	t.Parallel()

	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatalf("NewRequestValidator() error = %v", err)
	}
	language := "en"
	valid := RetrieveAnswerRequestDTO{Provider: "openai", Model: "gpt-5.5", APIKey: "key", Query: "best tools", Language: &language}
	if fields := validator.Validate(valid); len(fields) != 0 {
		t.Fatalf("valid fields = %+v, want none", fields)
	}

	t.Run("whitespace query rejected", func(t *testing.T) {
		req := valid
		req.Query = " \t\n "
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "query" {
			t.Fatalf("fields = %+v, want query validation", fields)
		}
	})

	t.Run("language must be iso639-1", func(t *testing.T) {
		badLanguage := "eng"
		req := valid
		req.Language = &badLanguage
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "language" {
			t.Fatalf("fields = %+v, want language validation", fields)
		}
	})
}
