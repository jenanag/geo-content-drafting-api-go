package provider

import (
	"net/http"
	"testing"

	"geo-content-drafting-api-go/internal/domain"
)

func TestFactoryNewDrafter(t *testing.T) {
	factory := NewFactory(http.DefaultClient)
	if drafter, err := factory.NewDrafter(" OPENAI "); err != nil || drafter == nil {
		t.Fatalf("NewDrafter(openai) = %#v, %v", drafter, err)
	}
	if _, err := factory.NewDrafter("other"); domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected invalid provider, got %v", err)
	}
}
