package spaces_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize/spaces"
)

func TestSpaceSettings(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if got := body["default_llm_integration"].(map[string]any)["model_name"]; got != "gpt-4.1" {
				t.Errorf("default LLM model: got %q", got)
			}
			if got := body["ml_models_enabled"]; got != false {
				t.Errorf("ml_models_enabled: got %v", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"space-1","name":"demo","created_at":"2026-01-01T00:00:00Z"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	ctx := context.Background()
	if _, err := client.Spaces.Update(ctx, spaces.UpdateRequest{
		Space:                 spaceID("settings"),
		DefaultLLMIntegration: &spaces.DefaultLLMIntegration{IntegrationId: "integration-1", ModelName: "gpt-4.1"},
		MlModelsEnabled:       boolPtr(false),
	}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
}

func boolPtr(value bool) *bool { return &value }
