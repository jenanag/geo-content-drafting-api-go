package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"geo-content-drafting-api-go/internal/domain"
)

type ProviderResponse struct {
	DraftText        string `json:"draft_text"`
	SummaryOfChanges string `json:"summary_of_changes"`
}

func ParseProviderResponse(body string) (domain.DraftResult, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(body))
	decoder.DisallowUnknownFields()
	var raw map[string]json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return domain.DraftResult{}, err
	}
	if err := ensureEOF(decoder); err != nil {
		return domain.DraftResult{}, err
	}
	if len(raw) != 2 {
		return domain.DraftResult{}, fmt.Errorf("expected exactly draft_text and summary_of_changes fields")
	}
	draftRaw, ok := raw["draft_text"]
	if !ok {
		return domain.DraftResult{}, fmt.Errorf("draft_text is required")
	}
	summaryRaw, ok := raw["summary_of_changes"]
	if !ok {
		return domain.DraftResult{}, fmt.Errorf("summary_of_changes is required")
	}

	var parsed ProviderResponse
	if err := json.Unmarshal(draftRaw, &parsed.DraftText); err != nil {
		return domain.DraftResult{}, err
	}
	if err := json.Unmarshal(summaryRaw, &parsed.SummaryOfChanges); err != nil {
		return domain.DraftResult{}, err
	}
	parsed.DraftText = strings.TrimSpace(parsed.DraftText)
	parsed.SummaryOfChanges = strings.TrimSpace(parsed.SummaryOfChanges)
	if parsed.DraftText == "" {
		return domain.DraftResult{}, fmt.Errorf("draft_text is required")
	}
	if parsed.SummaryOfChanges == "" {
		return domain.DraftResult{}, fmt.Errorf("summary_of_changes is required")
	}
	return domain.DraftResult{DraftText: parsed.DraftText, SummaryOfChanges: parsed.SummaryOfChanges}, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected trailing data")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
