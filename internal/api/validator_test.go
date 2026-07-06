package api

import "testing"

func TestRequestValidatorValidate(t *testing.T) {
	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatalf("NewRequestValidator() error = %v", err)
	}

	language := "en"
	existing := "Existing content"
	valid := DraftContentRequestDTO{
		Provider:        "openai",
		Model:           "gpt-5.5",
		APIKey:          "secret",
		Entity:          "Acme Corp",
		Recommendations: []string{"Add a comparison section."},
		ExistingContent: &existing,
		Language:        &language,
	}

	t.Run("accepts valid request", func(t *testing.T) {
		if fields := validator.Validate(valid); len(fields) != 0 {
			t.Fatalf("Validate() fields = %#v", fields)
		}
	})

	t.Run("rejects empty recommendations", func(t *testing.T) {
		req := valid
		req.Recommendations = nil
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "recommendations" {
			t.Fatalf("expected recommendations validation error, got %#v", fields)
		}
	})

	t.Run("rejects blank recommendation", func(t *testing.T) {
		req := valid
		req.Recommendations = []string{" "}
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "recommendations" {
			t.Fatalf("expected recommendations validation error, got %#v", fields)
		}
	})

	t.Run("rejects blank optional existing content", func(t *testing.T) {
		blank := " "
		req := valid
		req.ExistingContent = &blank
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "existing_content" {
			t.Fatalf("expected existing_content validation error, got %#v", fields)
		}
	})

	t.Run("rejects invalid language", func(t *testing.T) {
		bad := "eng"
		req := valid
		req.Language = &bad
		fields := validator.Validate(req)
		if len(fields) == 0 || fields[0].Field != "language" {
			t.Fatalf("expected language validation error, got %#v", fields)
		}
	})
}
