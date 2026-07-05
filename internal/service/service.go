package service

import (
	"context"
	"time"

	"aeo-answer-retrieval-api-go/internal/domain"
)

type ProviderFactory interface {
	NewRetriever(provider string) (domain.Retriever, error)
}

type AnswerRetrievalService struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewAnswerRetrievalService(factory ProviderFactory, callTimeout time.Duration) *AnswerRetrievalService {
	return &AnswerRetrievalService{factory: factory, callTimeout: callTimeout}
}

func (s *AnswerRetrievalService) RetrieveAnswer(ctx context.Context, req domain.RetrieveRequest) (*domain.RetrieveResponse, error) {
	provider, err := s.factory.NewRetriever(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := provider.Retrieve(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded && domain.ErrorCode(err) != domain.CodeProviderTimeout {
			return nil, domain.NewError(domain.CodeProviderTimeout, "provider call timed out", context.DeadlineExceeded)
		}
		return nil, err
	}
	return resp, nil
}
