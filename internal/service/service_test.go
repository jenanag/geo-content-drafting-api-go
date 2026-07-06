package service

import (
	"context"
	"testing"
	"time"

	"geo-content-drafting-api-go/internal/domain"
)

type fakeFactory struct {
	provider domain.Drafter
	err      error
}

func (f fakeFactory) NewDrafter(string) (domain.Drafter, error) {
	return f.provider, f.err
}

type fakeDrafter struct {
	fn func(context.Context, domain.DraftRequest) (*domain.DraftResponse, error)
}

func (d fakeDrafter) Draft(ctx context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
	return d.fn(ctx, req)
}

func TestDraftContentSuccess(t *testing.T) {
	svc := NewContentDraftingService(fakeFactory{provider: fakeDrafter{fn: func(_ context.Context, _ domain.DraftRequest) (*domain.DraftResponse, error) {
		return domain.NewDraftResponse(domain.DraftResult{DraftText: "Draft", SummaryOfChanges: "Summary"}, nil), nil
	}}}, time.Second)
	resp, err := svc.DraftContent(context.Background(), domain.DraftRequest{Provider: "openai"})
	if err != nil || resp.DraftText != "Draft" {
		t.Fatalf("DraftContent() = %#v, %v", resp, err)
	}
}

func TestDraftContentFactoryAndTimeoutErrors(t *testing.T) {
	svc := NewContentDraftingService(fakeFactory{err: domain.NewError(domain.CodeInvalidProvider, "bad", nil)}, time.Second)
	if _, err := svc.DraftContent(context.Background(), domain.DraftRequest{}); domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected invalid provider, got %v", err)
	}

	svc = NewContentDraftingService(fakeFactory{provider: fakeDrafter{fn: func(ctx context.Context, _ domain.DraftRequest) (*domain.DraftResponse, error) {
		<-ctx.Done()
		return nil, context.DeadlineExceeded
	}}}, time.Nanosecond)
	if _, err := svc.DraftContent(context.Background(), domain.DraftRequest{}); domain.ErrorCode(err) != domain.CodeProviderTimeout {
		t.Fatalf("expected timeout, got %v", err)
	}
}
