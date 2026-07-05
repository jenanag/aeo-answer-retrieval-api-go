package provider

import "testing"

func TestFactoryNewRetriever(t *testing.T) {
	t.Parallel()

	factory := NewFactory(nil)
	if retriever, err := factory.NewRetriever(" OpenAI "); err != nil || retriever == nil {
		t.Fatalf("NewRetriever(openai) = (%v, %v), want retriever", retriever, err)
	}
	if retriever, err := factory.NewRetriever("google_ai_overviews"); err == nil || retriever != nil {
		t.Fatalf("NewRetriever(unsupported) = (%v, %v), want error", retriever, err)
	}
}
