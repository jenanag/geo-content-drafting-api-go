package common

import "testing"

func TestParseProviderResponse(t *testing.T) {
	result, err := ParseProviderResponse(`{"draft_text":" Draft ","summary_of_changes":" Summary "}`)
	if err != nil {
		t.Fatalf("ParseProviderResponse() error = %v", err)
	}
	if result.DraftText != "Draft" || result.SummaryOfChanges != "Summary" {
		t.Fatalf("unexpected result %#v", result)
	}
}

func TestParseProviderResponseStrictValidation(t *testing.T) {
	tests := []string{
		`{"draft_text":"Draft"}`,
		`{"draft_text":"Draft","summary_of_changes":"Summary","extra":"nope"}`,
		`{"draft_text":"","summary_of_changes":"Summary"}`,
		`{"draft_text":"Draft","summary_of_changes":""}`,
		`[{"draft_text":"Draft","summary_of_changes":"Summary"}]`,
		`{"draft_text":"Draft","summary_of_changes":"Summary"} trailing`,
	}
	for _, body := range tests {
		if _, err := ParseProviderResponse(body); err == nil {
			t.Fatalf("expected error for body %s", body)
		}
	}
}
