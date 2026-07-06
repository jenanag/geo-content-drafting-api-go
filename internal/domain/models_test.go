package domain

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewDraftResponseTrimsValues(t *testing.T) {
	debug := &DebugInfo{DurationMS: 1}
	resp := NewDraftResponse(DraftResult{DraftText: " Draft ", SummaryOfChanges: " Summary "}, debug)
	if resp.DraftText != "Draft" || resp.SummaryOfChanges != "Summary" || resp.Debug != debug {
		t.Fatalf("unexpected response %#v", resp)
	}
}

func TestAppErrorHelpers(t *testing.T) {
	base := errors.New("base")
	err := NewError(CodeInvalidProvider, "unsupported provider", base)
	if !strings.Contains(err.Error(), CodeInvalidProvider) || !errors.Is(err, base) {
		t.Fatalf("unexpected app error behavior: %v", err)
	}

	debug := &DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 7}
	providerErr := NewProviderDebugError(CodeMalformedProviderResponse, "bad", base, debug)
	if ProviderRawResponse(providerErr) != "raw" {
		t.Fatalf("ProviderRawResponse() mismatch")
	}
	info := ProviderDebugInfo(providerErr)
	if info == nil || info.ProviderRequestPayload != "payload" || info.DurationMS != 7 {
		t.Fatalf("ProviderDebugInfo() = %#v", info)
	}
	if ProviderRawResponse(base) != "" || ProviderDebugInfo(base) != nil {
		t.Fatal("non-app errors should have no provider debug info")
	}
}

func TestHTTPStatusAndErrorCode(t *testing.T) {
	cases := map[string]int{
		CodeValidationError:           400,
		CodeInvalidProvider:           400,
		CodeProviderUnavailable:       502,
		CodeMalformedProviderResponse: 502,
		CodeProviderTimeout:           504,
		CodeInternalError:             500,
	}
	for code, want := range cases {
		if got := HTTPStatusForCode(code); got != want {
			t.Fatalf("HTTPStatusForCode(%q) = %d", code, got)
		}
	}
	if got := ErrorCode(NewError(CodeInvalidProvider, "bad", nil)); got != CodeInvalidProvider {
		t.Fatalf("ErrorCode(app) = %q", got)
	}
	if got := ErrorCode(context.DeadlineExceeded); got != CodeProviderTimeout {
		t.Fatalf("ErrorCode(deadline) = %q", got)
	}
	if got := ErrorCode(errors.New("x")); got != CodeInternalError {
		t.Fatalf("ErrorCode(generic) = %q", got)
	}
}

func TestProviderDebugInfoFromMetadataOnly(t *testing.T) {
	err := &AppError{Code: CodeProviderUnavailable, Metadata: ProviderMetadata{RawResponse: "raw", RequestPayload: "payload", Duration: 9 * time.Millisecond}}
	info := ProviderDebugInfo(err)
	if info == nil || info.ProviderRawResponse != "raw" || info.DurationMS != 9 {
		t.Fatalf("ProviderDebugInfo() = %#v", info)
	}
}
