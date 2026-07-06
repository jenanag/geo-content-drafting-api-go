package provider

import (
	"net/http"
	"strings"

	"geo-content-drafting-api-go/internal/domain"
	"geo-content-drafting-api-go/internal/provider/openai"
)

type Factory struct {
	httpClient *http.Client
}

func NewFactory(httpClient *http.Client) *Factory {
	return &Factory{httpClient: httpClient}
}

func (f *Factory) NewDrafter(providerName string) (domain.Drafter, error) {
	switch strings.ToLower(strings.TrimSpace(providerName)) {
	case "openai":
		return openai.NewOpenAIProvider(f.httpClient), nil
	default:
		return nil, domain.NewError(domain.CodeInvalidProvider, "unsupported provider", nil)
	}
}
