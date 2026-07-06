package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo-content-drafting-api-go/internal/domain"
	"geo-content-drafting-api-go/internal/provider/common"
)

func TestOpenAIConstructorsAndParams(t *testing.T) {
	provider := NewOpenAIProvider(nil)
	if provider.httpClient == nil || provider.baseURL != defaultBaseURL {
		t.Fatalf("unexpected default provider %#v", provider)
	}
	custom := NewOpenAIProviderWithBaseURL(http.DefaultClient, "http://example.test/v1")
	if custom.httpClient != http.DefaultClient || custom.baseURL != "http://example.test/v1" {
		t.Fatalf("unexpected custom provider %#v", custom)
	}
	params := responseParams(domain.DraftRequest{Model: "gpt-5.5", Entity: "Acme", Recommendations: []string{"Add summary."}})
	if params.Model != "gpt-5.5" {
		t.Fatalf("model = %q", params.Model)
	}
}

func TestProviderRequestPayloadExcludesAPIKeyAndRedactsInput(t *testing.T) {
	existing := "Sensitive existing content"
	payload := providerRequestPayload(domain.DraftRequest{
		Provider:        "openai",
		Model:           "gpt-5.5",
		APIKey:          "sk-secret",
		Entity:          "Acme Corp",
		Recommendations: []string{"Sensitive recommendation"},
		ExistingContent: &existing,
	})

	if payload == "" {
		t.Fatal("providerRequestPayload() returned empty payload")
	}
	if strings.Contains(payload, "sk-secret") || strings.Contains(payload, existing) || strings.Contains(payload, "Sensitive recommendation") || strings.Contains(payload, "api_key") {
		t.Fatalf("payload leaked sensitive data: %s", payload)
	}
	if !strings.Contains(payload, common.RedactedExistingContent) || !strings.Contains(payload, common.RedactedRecommendation) {
		t.Fatalf("payload missing redaction placeholders: %s", payload)
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	if decoded["model"] != "gpt-5.5" {
		t.Fatalf("model = %v", decoded["model"])
	}
}

func TestCaptureRawResponseBodyMiddleware(t *testing.T) {
	var raw string
	middleware := captureRawResponseBody(&raw)
	resp, err := middleware(&http.Request{}, func(*http.Request) (*http.Response, error) {
		return &http.Response{Body: ioNopCloser{strings.NewReader("raw body")}}, nil
	})
	if err != nil || resp == nil || raw != "raw body" {
		t.Fatalf("middleware resp=%#v err=%v raw=%q", resp, err, raw)
	}
}

type ioNopCloser struct{ *strings.Reader }

func (c ioNopCloser) Close() error { return nil }

func TestDraftWithMockOpenAISuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Fatalf("missing auth header %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_123",
			"object":"response",
			"created_at":123,
			"status":"completed",
			"model":"gpt-5.5",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"draft_text\":\"Draft\",\"summary_of_changes\":\"Summary\"}","annotations":[]}]}]
		}`))
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	resp, err := provider.Draft(context.Background(), domain.DraftRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme", Recommendations: []string{"Add summary."}})
	if err != nil {
		t.Fatalf("Draft() error = %v", err)
	}
	if resp.DraftText != "Draft" || resp.SummaryOfChanges != "Summary" || resp.Debug == nil || resp.Debug.ProviderRawResponse == "" {
		t.Fatalf("unexpected response %#v", resp)
	}
	if strings.Contains(resp.Debug.ProviderRequestPayload, "sk-test") {
		t.Fatalf("debug payload leaked API key: %s", resp.Debug.ProviderRequestPayload)
	}
}

func TestDraftWithMockOpenAIMalformedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_123",
			"object":"response",
			"created_at":123,
			"status":"completed",
			"model":"gpt-5.5",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"not json","annotations":[]}]}]
		}`))
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	_, err := provider.Draft(context.Background(), domain.DraftRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme", Recommendations: []string{"Add summary."}})
	if domain.ErrorCode(err) != domain.CodeMalformedProviderResponse {
		t.Fatalf("expected malformed provider response, got %v", err)
	}
}

func TestDraftWithMockOpenAIProviderUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	_, err := provider.Draft(context.Background(), domain.DraftRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme", Recommendations: []string{"Add summary."}})
	if domain.ErrorCode(err) != domain.CodeProviderUnavailable {
		t.Fatalf("expected provider unavailable, got %v", err)
	}
}
