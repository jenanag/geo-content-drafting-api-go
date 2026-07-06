package common

import (
	"fmt"
	"strings"

	"geo-content-drafting-api-go/internal/domain"
)

const (
	ResponseSchemaName             = "content_drafting_response"
	RedactedExistingContent        = "[REDACTED_EXISTING_CONTENT]"
	RedactedRecommendation         = "[REDACTED_RECOMMENDATION]"
	RedactedRecommendationsHeading = "[REDACTED_RECOMMENDATIONS]"
)

func SystemInstructions() string {
	return strings.Join([]string{
		"You are a structured-output drafting service for one content artifact.",
		"Draft or rewrite plain text content for the specified entity using every recommendation provided.",
		"Integrate recommendations coherently; do not append disconnected fragments or create separate outputs per recommendation.",
		"If existing content is provided, build on it and preserve accurate information instead of discarding it wholesale.",
		"Write for AI answer-engine extraction: use clear direct-answer statements, concrete specifics, and avoid vague marketing language.",
		"Do not generate new recommendations, score extractability, simulate extraction, create schema markup, publish, fetch external content, or call other services.",
		"Return structured JSON only with draft_text and summary_of_changes fields. Do not include markdown fences or text outside JSON.",
	}, " ")
}

func BuildUserInput(req domain.DraftRequest) string {
	return buildUserInput(req, false)
}

func BuildRedactedUserInput(req domain.DraftRequest) string {
	return buildUserInput(req, true)
}

func buildUserInput(req domain.DraftRequest, redacted bool) string {
	var b strings.Builder
	b.WriteString("Entity:\n")
	b.WriteString(req.Entity)
	b.WriteString("\n\nRecommendations to apply together:\n")
	if redacted {
		if len(req.Recommendations) == 0 {
			b.WriteString(RedactedRecommendationsHeading)
		} else {
			for i := range req.Recommendations {
				fmt.Fprintf(&b, "%d. %s\n", i+1, RedactedRecommendation)
			}
		}
	} else {
		for i, recommendation := range req.Recommendations {
			fmt.Fprintf(&b, "%d. %s\n", i+1, recommendation)
		}
	}
	if req.ExistingContent != nil {
		b.WriteString("\nExisting content to revise:\n")
		if redacted {
			b.WriteString(RedactedExistingContent)
		} else {
			b.WriteString(*req.ExistingContent)
		}
		b.WriteByte('\n')
	}
	if req.Language != nil {
		b.WriteString("\nLanguage hint (ISO 639-1): ")
		b.WriteString(*req.Language)
		b.WriteByte('\n')
	}
	b.WriteString("\nOutput requirements:\n")
	b.WriteString("Return one JSON object only. draft_text must contain the complete drafted or rewritten plain-text content. summary_of_changes must briefly describe changes or, for a fresh draft, what the draft covers.\n")
	return b.String()
}

func ResponseSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"draft_text", "summary_of_changes"},
		"properties": map[string]any{
			"draft_text": map[string]any{
				"type": "string",
			},
			"summary_of_changes": map[string]any{
				"type": "string",
			},
		},
	}
}
