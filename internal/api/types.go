package api

import "geo-content-drafting-api-go/internal/domain"

type DraftContentRequestDTO struct {
	Provider        string   `json:"provider" validate:"required" example:"openai"`
	Model           string   `json:"model" validate:"required" example:"gpt-5.5"`
	APIKey          string   `json:"api_key" validate:"required" example:"sk-..."`
	Entity          string   `json:"entity" validate:"required" example:"Acme Corp"`
	Recommendations []string `json:"recommendations" validate:"required,min=1,dive,required" example:"Add a direct-answer summary paragraph near the top."`
	ExistingContent *string  `json:"existing_content,omitempty" example:"Acme Corp offers project management software for teams of all sizes..."`
	Language        *string  `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Debug           bool     `json:"debug,omitempty" example:"false"`
}

type DraftResultDTO struct {
	DraftText        string `json:"draft_text" example:"Acme Corp offers project management software built for distributed teams..."`
	SummaryOfChanges string `json:"summary_of_changes" example:"Added a direct-answer opening and comparison-focused details."`
}

type DraftContentResponseDTO struct {
	DraftText        string            `json:"draft_text" example:"Acme Corp offers project management software built for distributed teams..."`
	SummaryOfChanges string            `json:"summary_of_changes" example:"Added a direct-answer opening and comparison-focused details."`
	Debug            *domain.DebugInfo `json:"debug,omitempty"`
}

func (r DraftContentRequestDTO) toDomain() domain.DraftRequest {
	return domain.DraftRequest{
		Provider:        r.Provider,
		Model:           r.Model,
		APIKey:          r.APIKey,
		Entity:          r.Entity,
		Recommendations: r.Recommendations,
		ExistingContent: r.ExistingContent,
		Language:        r.Language,
		Debug:           r.Debug,
	}
}

func fromDomain(resp *domain.DraftResponse, includeDebug bool) DraftContentResponseDTO {
	if resp == nil {
		return DraftContentResponseDTO{}
	}
	var dbg *domain.DebugInfo
	if includeDebug {
		dbg = resp.Debug
	}
	return DraftContentResponseDTO{
		DraftText:        resp.DraftText,
		SummaryOfChanges: resp.SummaryOfChanges,
		Debug:            dbg,
	}
}
