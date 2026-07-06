package common

import (
	"strings"
	"testing"

	"geo-content-drafting-api-go/internal/domain"
)

func TestBuildUserInputOmitsOptionalFieldsWhenAbsent(t *testing.T) {
	input := BuildUserInput(domain.DraftRequest{
		Entity:          "Acme Corp",
		Recommendations: []string{"Add a direct-answer summary."},
	})

	if strings.Contains(input, "Existing content to revise") {
		t.Fatalf("expected existing content section to be omitted, got %q", input)
	}
	if strings.Contains(input, "Language hint") {
		t.Fatalf("expected language section to be omitted, got %q", input)
	}
	if !strings.Contains(input, "1. Add a direct-answer summary.") {
		t.Fatalf("expected recommendation in prompt, got %q", input)
	}
}

func TestBuildUserInputIncludesOptionalFieldsWhenPresent(t *testing.T) {
	existing := "Acme Corp offers project management software."
	language := "en"
	input := BuildUserInput(domain.DraftRequest{
		Entity:          "Acme Corp",
		Recommendations: []string{"Add a comparison page.", "Add a direct answer."},
		ExistingContent: &existing,
		Language:        &language,
	})

	for _, want := range []string{"Existing content to revise", existing, "Language hint (ISO 639-1): en", "1. Add a comparison page.", "2. Add a direct answer."} {
		if !strings.Contains(input, want) {
			t.Fatalf("expected prompt to contain %q, got %q", want, input)
		}
	}
}

func TestBuildRedactedUserInputRedactsSensitiveFields(t *testing.T) {
	existing := "Sensitive existing content"
	input := BuildRedactedUserInput(domain.DraftRequest{
		Entity:          "Acme Corp",
		Recommendations: []string{"Sensitive recommendation"},
		ExistingContent: &existing,
	})

	if strings.Contains(input, existing) || strings.Contains(input, "Sensitive recommendation") {
		t.Fatalf("expected sensitive content to be redacted, got %q", input)
	}
	if !strings.Contains(input, RedactedExistingContent) || !strings.Contains(input, RedactedRecommendation) {
		t.Fatalf("expected redaction placeholders, got %q", input)
	}
}

func TestResponseSchemaSingleObject(t *testing.T) {
	schema := ResponseSchema()
	if schema["type"] != "object" {
		t.Fatalf("schema type = %v", schema["type"])
	}
	props := schema["properties"].(map[string]any)
	if props["draft_text"].(map[string]any)["type"] != "string" {
		t.Fatalf("draft_text should be a string property")
	}
	if _, ok := props["draft_text"].(map[string]any)["items"]; ok {
		t.Fatalf("draft_text must not be an array")
	}
}
