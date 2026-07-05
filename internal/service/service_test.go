package service

import (
	"context"
	"testing"
	"time"

	"aeo-answer-retrieval-api-go/internal/domain"
)

type fakeFactory struct {
	retriever domain.Retriever
	err       error
}

func (f fakeFactory) NewRetriever(string) (domain.Retriever, error) {
	return f.retriever, f.err
}

type fakeRetriever struct {
	resp *domain.RetrieveResponse
	err  error
	wait time.Duration
}

func (r fakeRetriever) Retrieve(ctx context.Context, _ domain.RetrieveRequest) (*domain.RetrieveResponse, error) {
	if r.wait > 0 {
		select {
		case <-time.After(r.wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return r.resp, r.err
}

func TestRetrieveAnswer(t *testing.T) {
	t.Parallel()

	want := &domain.RetrieveResponse{Query: "q", AnswerText: "a", EngineResponseFormat: domain.EngineResponseFormatPlainText, Citations: []domain.Citation{}}
	svc := NewAnswerRetrievalService(fakeFactory{retriever: fakeRetriever{resp: want}}, time.Second)
	got, err := svc.RetrieveAnswer(context.Background(), domain.RetrieveRequest{Provider: "openai", Query: "q"})
	if err != nil || got != want {
		t.Fatalf("RetrieveAnswer() = (%v, %v), want response", got, err)
	}
}

func TestRetrieveAnswerFactoryErrorAndTimeout(t *testing.T) {
	t.Parallel()

	svc := NewAnswerRetrievalService(fakeFactory{err: domain.NewError(domain.CodeInvalidProvider, "unsupported", nil)}, time.Second)
	if _, err := svc.RetrieveAnswer(context.Background(), domain.RetrieveRequest{Provider: "bad"}); err == nil || domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("factory error = %v, want invalid provider", err)
	}

	svc = NewAnswerRetrievalService(fakeFactory{retriever: fakeRetriever{wait: 50 * time.Millisecond}}, time.Millisecond)
	if _, err := svc.RetrieveAnswer(context.Background(), domain.RetrieveRequest{Provider: "openai"}); err == nil || domain.ErrorCode(err) != domain.CodeProviderTimeout {
		t.Fatalf("timeout error = %v, want provider timeout", err)
	}
}
