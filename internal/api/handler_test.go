package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"geo-content-drafting-api-go/internal/domain"
	"geo-content-drafting-api-go/internal/service"
)

type fakeFactory struct {
	provider domain.Drafter
}

func (f fakeFactory) NewDrafter(provider string) (domain.Drafter, error) {
	if strings.TrimSpace(strings.ToLower(provider)) != "openai" {
		return nil, domain.NewError(domain.CodeInvalidProvider, "unsupported provider", nil)
	}
	return f.provider, nil
}

type fakeProvider struct {
	fn func(context.Context, domain.DraftRequest) (*domain.DraftResponse, error)
}

func (p fakeProvider) Draft(ctx context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
	return p.fn(ctx, req)
}

func newTestRouter(t *testing.T, provider domain.Drafter) http.Handler {
	t.Helper()
	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatalf("NewRequestValidator() error = %v", err)
	}
	useCase := service.NewContentDraftingService(fakeFactory{provider: provider}, time.Second)
	handler := NewHandler(useCase, validator, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), 1<<20, true)
	return NewRouter(handler, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
}

func postDraft(t *testing.T, router http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/draft-content", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestDraftContentFreshDraft(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
		if req.ExistingContent != nil {
			t.Fatalf("existing content should be nil for fresh draft")
		}
		return domain.NewDraftResponse(domain.DraftResult{DraftText: "Fresh draft", SummaryOfChanges: "Covers remote-team comparison."}, &domain.DebugInfo{ProviderRequestPayload: "payload"}), nil
	}})

	rec := postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add comparison."],"debug":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp DraftContentResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response JSON error = %v", err)
	}
	if resp.DraftText != "Fresh draft" || resp.SummaryOfChanges == "" {
		t.Fatalf("unexpected response %#v", resp)
	}
	if resp.Debug != nil {
		t.Fatalf("debug should be omitted when debug=false")
	}
}

func TestDraftContentRevisionAndDebug(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
		if req.ExistingContent == nil || *req.ExistingContent != "Existing content" {
			t.Fatalf("existing content not passed through: %#v", req.ExistingContent)
		}
		if req.Language == nil || *req.Language != "en" {
			t.Fatalf("language not passed through: %#v", req.Language)
		}
		return domain.NewDraftResponse(domain.DraftResult{DraftText: "Revised draft", SummaryOfChanges: "Revised opening."}, &domain.DebugInfo{ProviderRequestPayload: "payload-without-api-key", ProviderRawResponse: "raw", DurationMS: 3}), nil
	}})

	rec := postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add summary."],"existing_content":"Existing content","language":"en","debug":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp DraftContentResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response JSON error = %v", err)
	}
	if resp.Debug == nil || strings.Contains(resp.Debug.ProviderRequestPayload, "secret") {
		t.Fatalf("expected populated redacted debug, got %#v", resp.Debug)
	}
}

func TestDraftContentMultipleRecommendationsTogether(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
		if got := len(req.Recommendations); got != 2 {
			t.Fatalf("recommendation count = %d", got)
		}
		return domain.NewDraftResponse(domain.DraftResult{DraftText: "Combined draft", SummaryOfChanges: "Applied both recommendations together."}, nil), nil
	}})

	rec := postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add comparison.","Add direct answer."]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Combined draft") {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
}

func TestDraftContentValidationAndProviderErrors(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, req domain.DraftRequest) (*domain.DraftResponse, error) {
		debug := &domain.DebugInfo{ProviderRawResponse: "not-json", ProviderRequestPayload: "payload", DurationMS: 2}
		return nil, domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", nil, debug)
	}})

	rec := postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":[],"debug":false}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("validation status = %d body = %s", rec.Code, rec.Body.String())
	}

	rec = postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add summary."],"debug":"yes"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "debug must be a boolean") {
		t.Fatalf("debug validation status = %d body = %s", rec.Code, rec.Body.String())
	}

	rec = postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add summary."],"debug":false}`)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "provider_raw_response") {
		t.Fatalf("provider error status = %d body = %s", rec.Code, rec.Body.String())
	}

	rec = postDraft(t, router, `{"provider":"openai","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add summary."],"debug":true}`)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), `"debug"`) || !strings.Contains(rec.Body.String(), `"provider_raw_response":"not-json"`) {
		t.Fatalf("debug provider error status = %d body = %s", rec.Code, rec.Body.String())
	}
}

func TestHealthEndpointsAndRequestID(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, _ domain.DraftRequest) (*domain.DraftResponse, error) {
		return domain.NewDraftResponse(domain.DraftResult{DraftText: "Draft", SummaryOfChanges: "Summary"}, nil), nil
	}})
	for _, path := range []string{"/live", "/ready", "/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Request-ID", "req-1")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("X-Request-ID") != "req-1" {
			t.Fatalf("%s status=%d header=%q body=%s", path, rec.Code, rec.Header().Get("X-Request-ID"), rec.Body.String())
		}
	}

	validator, _ := NewRequestValidator()
	h := NewHandler(fakeUseCase{}, validator, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), 1024, false)
	rec := httptest.NewRecorder()
	h.Ready(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("not-ready status = %d", rec.Code)
	}
}

type fakeUseCase struct{}

func (fakeUseCase) DraftContent(context.Context, domain.DraftRequest) (*domain.DraftResponse, error) {
	return nil, nil
}

func TestInvalidProviderAndHelperFunctions(t *testing.T) {
	router := newTestRouter(t, fakeProvider{fn: func(_ context.Context, _ domain.DraftRequest) (*domain.DraftResponse, error) {
		t.Fatal("provider should not be called")
		return nil, nil
	}})
	rec := postDraft(t, router, `{"provider":"bad","model":"gpt-5.5","api_key":"secret","entity":"Acme Corp","recommendations":["Add summary."]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_provider") {
		t.Fatalf("invalid provider status=%d body=%s", rec.Code, rec.Body.String())
	}

	for _, code := range []string{domain.CodeValidationError, domain.CodeInvalidProvider, domain.CodeProviderUnavailable, domain.CodeProviderTimeout, domain.CodeMalformedProviderResponse, "other"} {
		if defaultMessage(code) == "" {
			t.Fatalf("empty default message for %q", code)
		}
	}
	if rawProviderResponseForError("other", domain.CodeMalformedProviderResponse, domain.NewError(domain.CodeMalformedProviderResponse, "bad", nil)) != "" {
		t.Fatal("non-openai provider should not expose raw response")
	}
	if RequestIDFromContext(context.Background()) != "" {
		t.Fatal("empty context should not have request id")
	}
}
