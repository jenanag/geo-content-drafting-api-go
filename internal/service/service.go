package service

import (
	"context"
	"time"

	"geo-content-drafting-api-go/internal/domain"
)

type ProviderFactory interface {
	NewDrafter(provider string) (domain.Drafter, error)
}

type ContentDraftingService struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewContentDraftingService(factory ProviderFactory, callTimeout time.Duration) *ContentDraftingService {
	return &ContentDraftingService{factory: factory, callTimeout: callTimeout}
}

func (s *ContentDraftingService) DraftContent(ctx context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
	provider, err := s.factory.NewDrafter(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := provider.Draft(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded && domain.ErrorCode(err) != domain.CodeProviderTimeout {
			return nil, domain.NewError(domain.CodeProviderTimeout, "provider call timed out", context.DeadlineExceeded)
		}
		return nil, err
	}
	return resp, nil
}
