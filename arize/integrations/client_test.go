package integrations_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/integrations"
)

func TestMain(m *testing.M) {
	var logs strings.Builder
	slog.SetDefault(slog.New(slog.NewTextHandler(io.MultiWriter(os.Stderr, &logs), nil)))
	status := m.Run()
	for _, marker := range []string{"[ALPHA] integrations.", "[BETA] integrations."} {
		if strings.Contains(logs.String(), marker) {
			_, _ = os.Stderr.WriteString("stable integration method emitted a pre-release warning\n")
			status = 1
		}
	}
	os.Exit(status)
}

// helperID encodes a fake base64 resource ID (e.g. "Integration:1:foo") so
// that resolve.IsResourceID returns true and the SDK short-circuits any
// name-to-ID lookup.
func helperID(kind, suffix string) string {
	return base64.StdEncoding.EncodeToString([]byte(kind + ":1:" + suffix))
}

func ptr[T any](v T) *T { return &v }

func newTestServer(t *testing.T, handler http.HandlerFunc) *arize.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := arize.NewClient(arize.Config{
		APIKey:    "test-key",
		APIHost:   srv.Listener.Addr().String(),
		APIScheme: "http",
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	return client
}

// agentUnion builds an Integration union carrying an AGENT variant, so
// handlers can encode a realistic polymorphic response without importing
// internal/generated.
func agentUnion(t *testing.T, id, name string) integrations.Integration {
	t.Helper()
	var it integrations.Integration
	if err := it.FromAgentIntegration(integrations.AgentIntegration{
		Id:        id,
		Name:      name,
		Type:      "AGENT",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Config: integrations.AgentConfig{
			Endpoint:       "https://agent.example.com/replay",
			InputSchema:    map[string]any{"type": "object"},
			RequestPresets: []integrations.AgentRequestPreset{},
		},
		Scopings: []integrations.IntegrationScoping{},
	}); err != nil {
		t.Fatalf("build agent union: %v", err)
	}
	return it
}

// llmUnion builds an Integration union carrying an LLM variant.
func llmUnion(t *testing.T, id, name string) integrations.Integration {
	t.Helper()
	var cfg integrations.LLMConfig
	if err := cfg.FromOpenAiConfig(integrations.OpenAIConfig{
		Provider:                 "OPEN_AI",
		HasApiKey:                true,
		IsFunctionCallingEnabled: true,
	}); err != nil {
		t.Fatalf("build llm config: %v", err)
	}
	var it integrations.Integration
	if err := it.FromLlmIntegration(integrations.LLMIntegration{
		Id:        id,
		Name:      name,
		Type:      "LLM",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Config:    cfg,
		Scopings:  []integrations.IntegrationScoping{},
	}); err != nil {
		t.Fatalf("build llm union: %v", err)
	}
	return it
}

// wireCreateAgent mirrors the JSON the server receives from POST
// /v2/integrations for an agent create.
type wireCreateAgent struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description *string        `json:"description,omitempty"`
	Config      map[string]any `json:"config"`
	Scopings    *[]any         `json:"scopings,omitempty"`
}

// wireCreateLlm mirrors the JSON the server receives from POST
// /v2/integrations for an LLM create.
type wireCreateLlm struct {
	Type     string           `json:"type"`
	Name     string           `json:"name"`
	Config   map[string]any   `json:"config"`
	Scopings []map[string]any `json:"scopings,omitempty"`
}

// wireUpdate mirrors the JSON the server receives from PATCH
// /v2/integrations/{id}.
type wireUpdate struct {
	Type     string         `json:"type"`
	Name     *string        `json:"name,omitempty"`
	Config   map[string]any `json:"config,omitempty"`
	Scopings *[]any         `json:"scopings,omitempty"`
}

func TestEvaluatorIntegration(t *testing.T) {
	id := helperID("RemoteEndpointIntegration", "evaluator")
	spaceID := helperID("Space", "test")
	endpoint := "https://evaluator.example.com/score"
	schema := map[string]any{"type": "object"}
	headers := map[string]string{"X-Token": "test"}
	scopings := []integrations.IntegrationScoping{{OrganizationId: ptr("org"), SpaceId: &spaceID}}
	cfg := integrations.EvaluatorIntegrationConfig{Endpoint: endpoint, InputSchema: schema, HasHeaders: ptr(true)}
	var response integrations.Integration
	if err := response.FromEvaluatorIntegration(integrations.EvaluatorIntegration{Id: id, Name: "judge", Type: "EVALUATOR", Config: cfg}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		method   string
		wantBody string
		invoke   func(context.Context, *integrations.Client) (*integrations.Integration, error)
	}{
		{"create minimal", http.MethodPost,
			`{"type":"EVALUATOR","name":"judge","config":{"endpoint":"https://evaluator.example.com/score","input_schema":{"type":"object"}}}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateEvaluator(ctx, integrations.CreateEvaluatorRequest{Name: "judge", Endpoint: endpoint, InputSchema: schema})
			}},
		{"create with optional fields", http.MethodPost,
			`{"type":"EVALUATOR","name":"judge","description":"score responses","scopings":[{"organization_id":"org","space_id":"` + spaceID + `"}],"config":{"endpoint":"https://evaluator.example.com/score","input_schema":{"type":"object"},"headers":{"X-Token":"test"}}}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateEvaluator(ctx, integrations.CreateEvaluatorRequest{Name: "judge", Endpoint: endpoint, InputSchema: schema, Description: "score responses", Headers: headers, Scopings: scopings})
			}},
		{"rename by name", http.MethodPatch, `{"type":"EVALUATOR","name":"new name"}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{Integration: "judge", Space: spaceID, Name: ptr("new name")})
			}},
		{"clear nullable fields", http.MethodPatch, `{"type":"EVALUATOR","description":null,"scopings":[],"config":{"headers":null}}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{Integration: id, Description: ptr(""), Headers: &map[string]string{}, Scopings: &[]integrations.IntegrationScoping{}})
			}},
		{"clear scopes from nil slice", http.MethodPatch, `{"type":"EVALUATOR","scopings":[]}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{Integration: id, Scopings: new([]integrations.IntegrationScoping)})
			}},
		{"replace config and scopes", http.MethodPatch,
			`{"type":"EVALUATOR","description":"new","scopings":[{"organization_id":"org","space_id":"` + spaceID + `"}],"config":{"endpoint":"https://evaluator.example.com/score","input_schema":{"type":"object"},"headers":{"X-Token":"test"}}}`,
			func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{Integration: id, Description: ptr("new"), Endpoint: &endpoint, InputSchema: &schema, Headers: &headers, Scopings: &scopings})
			}},
		{"get by name", http.MethodGet, "", func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
			return c.Get(ctx, integrations.GetRequest{Integration: "judge", Type: integrations.IntegrationTypeEvaluator, Space: spaceID})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet && r.URL.Path == "/v2/integrations" {
					q := r.URL.Query()
					if q.Get("type") != "EVALUATOR" || q.Get("name") != "judge" || q.Get("space_id") != spaceID {
						t.Errorf("unexpected lookup query %v", q)
					}
					_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{Integrations: []integrations.Integration{response}})
					return
				}
				path := "/v2/integrations/" + id
				if tt.method == http.MethodPost {
					path = "/v2/integrations"
				}
				if r.Method != tt.method || r.URL.Path != path {
					t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.Path, tt.method, path)
				}
				if tt.wantBody != "" {
					var want, got map[string]any
					if err := json.Unmarshal([]byte(tt.wantBody), &want); err != nil {
						t.Error(err)
					}
					if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !reflect.DeepEqual(got, want) {
						t.Errorf("body = %+v, err = %v, want %+v", got, err, want)
					}
				}
				if tt.method == http.MethodPost {
					w.WriteHeader(http.StatusCreated)
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			got, err := tt.invoke(context.Background(), c.Integrations)
			if err != nil || got == nil {
				t.Fatalf("integration = %v, err = %v", got, err)
			}
			evaluator, err := got.AsEvaluatorIntegration()
			if err != nil || evaluator.Id != id || !reflect.DeepEqual(evaluator.Config, cfg) {
				t.Errorf("read evaluator = %+v, err = %v", evaluator, err)
			}
		})
	}
}

func TestListEvaluatorIntegrations(t *testing.T) {
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/integrations" || r.URL.Query().Get("type") != "EVALUATOR" {
			t.Errorf("unexpected list request %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"integrations":[{"type":"EVALUATOR","name":"judge","config":{"has_headers":false}}],"pagination":{"has_more":false}}`)
	})
	resp, err := c.Integrations.List(context.Background(), integrations.ListRequest{Type: integrations.IntegrationTypeEvaluator})
	if err != nil || resp == nil || len(resp.Integrations) != 1 {
		t.Fatalf("list = %+v, err = %v", resp, err)
	}
	evaluator, err := resp.Integrations[0].AsEvaluatorIntegration()
	if err != nil || evaluator.Name != "judge" || evaluator.Config.HasHeaders == nil || *evaluator.Config.HasHeaders {
		t.Errorf("listed evaluator = %+v, err = %v", evaluator, err)
	}
}

func TestDeleteEvaluatorIntegrationByName(t *testing.T) {
	id := helperID("RemoteEndpointIntegration", "evaluator")
	spaceID := helperID("Space", "test")
	tests := []struct {
		name   string
		status int
	}{
		{"success", http.StatusNoContent},
		{"forbidden", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet && r.URL.Path == "/v2/integrations" {
					q := r.URL.Query()
					if q.Get("type") != "EVALUATOR" || q.Get("name") != "judge" || q.Get("space_id") != spaceID {
						t.Errorf("unexpected lookup query %v", q)
					}
					_, _ = io.WriteString(w, `{"integrations":[{"id":"`+id+`","name":"judge","type":"EVALUATOR"}],"pagination":{"has_more":false}}`)
					return
				}
				if r.Method != http.MethodDelete || r.URL.Path != "/v2/integrations/"+id {
					t.Errorf("unexpected delete request %s %s", r.Method, r.URL)
				}
				w.WriteHeader(tt.status)
				if tt.status == http.StatusForbidden {
					_, _ = io.WriteString(w, `{"status":403,"detail":"write permission required"}`)
				}
			})
			err := c.Integrations.Delete(context.Background(), integrations.DeleteRequest{Integration: "judge", Type: integrations.IntegrationTypeEvaluator, Space: spaceID})
			if tt.status == http.StatusForbidden {
				var forbidden *arize.ForbiddenError
				if !errors.As(err, &forbidden) || forbidden.Detail != "write permission required" {
					t.Fatalf("delete error = %v, want ForbiddenError with server detail", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEndpointWritesRejectNilInputSchemaBeforeRequest(t *testing.T) {
	nilSchema := new(map[string]any)
	tests := []struct {
		name   string
		invoke func(context.Context, *integrations.Client) (*integrations.Integration, error)
	}{
		{"agent", func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
			return c.UpdateAgent(ctx, integrations.UpdateAgentRequest{Integration: "agent", InputSchema: nilSchema})
		}},
		{"evaluator update", func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
			return c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{Integration: "judge", InputSchema: nilSchema})
		}},
		{"evaluator create", func(ctx context.Context, c *integrations.Client) (*integrations.Integration, error) {
			return c.CreateEvaluator(ctx, integrations.CreateEvaluatorRequest{Name: "judge", Endpoint: "https://example.com/evaluate"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("nil input schema contacted %s", r.URL)
				w.WriteHeader(http.StatusBadRequest)
			})
			if _, err := tt.invoke(context.Background(), c.Integrations); !errors.Is(err, integrations.ErrNilInputSchema) {
				t.Errorf("write error = %v, want ErrNilInputSchema", err)
			}
		})
	}
}

func TestUpdateEvaluatorRequiresFields(t *testing.T) {
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("empty patch contacted %s", r.URL)
	})
	_, err := c.Integrations.UpdateEvaluator(context.Background(), integrations.UpdateEvaluatorRequest{Integration: "judge"})
	if !errors.Is(err, integrations.ErrNoUpdateFields) {
		t.Errorf("empty patch error = %v", err)
	}
}

func TestSavedLLMIntegration(t *testing.T) {
	integrationID := helperID("LlmIntegration", "saved")
	spaceID := helperID("Space", "inference")
	tests := []struct {
		name        string
		integration string
		space       string
		status      int
		response    string
		want        *integrations.TriggerIntegrationTest
	}{
		{"success by ID", integrationID, spaceID, http.StatusOK, `{"success":true,"error_message":null}`, &integrations.TriggerIntegrationTest{Success: true}},
		{"provider failure by name", "saved", "inference", http.StatusOK, `{"success":false,"error_message":"unknown model"}`, &integrations.TriggerIntegrationTest{ErrorMessage: ptr("unknown model")}},
		{"forbidden in named space", integrationID, "inference", http.StatusForbidden, `{"title":"Forbidden","status":403}`, nil},
		{"integration unavailable", integrationID, spaceID, http.StatusNotFound, `{"title":"Not Found","status":404}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				q := r.URL.Query()
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v2/spaces" && tt.space == "inference":
					if q.Get("name") != "inference" {
						t.Errorf("space lookup query = %v", q)
					}
					_, _ = io.WriteString(w, `{"spaces":[{"id":"`+spaceID+`","name":"inference"}]}`)
				case r.Method == http.MethodGet && r.URL.Path == "/v2/integrations" && tt.integration == "saved":
					if q.Get("type") != "LLM" || q.Get("name") != "saved" || q.Get("space_id") != spaceID {
						t.Errorf("integration lookup query = %v", q)
					}
					_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
						Integrations: []integrations.Integration{llmUnion(t, integrationID, "saved")},
					})
				case r.Method == http.MethodPost && r.URL.Path == "/v2/integrations/"+integrationID+"/test":
					var body struct {
						SpaceID string `json:"space_id"`
						Model   string `json:"model"`
					}
					dec := json.NewDecoder(r.Body)
					dec.DisallowUnknownFields()
					if err := dec.Decode(&body); err != nil || body.SpaceID != spaceID || body.Model != "my-model" {
						t.Errorf("test request body = %+v, err = %v", body, err)
					}
					if tt.status != http.StatusOK {
						w.Header().Set("Content-Type", "application/problem+json")
					}
					w.WriteHeader(tt.status)
					_, _ = io.WriteString(w, tt.response)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
					http.NotFound(w, r)
				}
			})
			got, err := client.Integrations.Test(context.Background(), integrations.TestRequest{
				Integration: tt.integration, Space: tt.space, Model: "my-model",
			})
			if tt.status != http.StatusOK {
				var apiErr *arize.APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != tt.status || got != nil {
					t.Fatalf("result = %+v, err = %v, want API error %d", got, err, tt.status)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result = %+v, err = %v, want %+v", got, err, tt.want)
			}
		})
	}
}

func TestSavedLLMIntegrationModel(t *testing.T) {
	for _, tt := range []struct {
		name  string
		model string
		want  string
	}{
		{name: "empty"},
		{name: "whitespace only", model: " \t\n"},
		{name: "padded", model: "  my-model\t", want: "my-model"},
		{name: "leading byte-order mark", model: "\uFEFF" + strings.Repeat("m", 256), want: strings.Repeat("m", 256)},
		{name: "maximum length", model: strings.Repeat("m", 256), want: strings.Repeat("m", 256)},
		{name: "over maximum length", model: strings.Repeat("m", 257)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			integration := helperID("LlmIntegration", "saved")
			space := helperID("Space", "inference")
			if tt.want == "" {
				integration, space = "saved", "inference"
			}
			client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.want == "" || r.Method != http.MethodPost {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
					http.NotFound(w, r)
					return
				}
				var body map[string]string
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["model"] != tt.want {
					t.Errorf("test request body = %v, err = %v", body, err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"success":true,"error_message":null}`)
			})
			got, err := client.Integrations.Test(context.Background(), integrations.TestRequest{
				Integration: integration, Space: space, Model: tt.model,
			})
			if tt.want == "" {
				if !errors.Is(err, integrations.ErrInvalidTestModel) {
					t.Fatalf("result = %+v, err = %v, want model validation error", got, err)
				}
				return
			}
			if err != nil || got == nil || !got.Success {
				t.Fatalf("result = %+v, err = %v, want successful provider response", got, err)
			}
		})
	}
}

func TestSavedLLMIntegrationNameNotFound(t *testing.T) {
	client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/integrations" || r.URL.Query().Get("name") != "missing" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"integrations":[],"pagination":{"has_more":false}}`)
	})
	got, err := client.Integrations.Test(context.Background(), integrations.TestRequest{
		Integration: "missing", Space: helperID("Space", "inference"), Model: "my-model",
	})
	var notFound *arize.ResourceNotFoundError
	if got != nil || !errors.As(err, &notFound) {
		t.Fatalf("result = %+v, err = %v, want ResourceNotFoundError", got, err)
	}
}

func TestLLMMutationsRequireProviderSpecificMethods(t *testing.T) {
	clientType := reflect.TypeOf((*integrations.Client)(nil))
	for _, name := range []string{"CreateLLM", "UpdateLLM"} {
		if _, exists := clientType.MethodByName(name); exists {
			t.Errorf("unexpected generic LLM integration method %s", name)
		}
	}
}

func TestUpdateLLMProvider(t *testing.T) {
	id := helperID("Integration", "provider-patch")
	tests := []struct {
		name   string
		config map[string]any
		update func(*integrations.Client) (*integrations.Integration, error)
	}{
		{
			name: "OpenAI",
			config: map[string]any{
				"provider": "OPEN_AI", "api_key": "new", "is_function_calling_enabled": false,
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateOpenAI(context.Background(), integrations.UpdateOpenAIRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"), FunctionCallingEnabled: ptr(false),
				})
			},
		},
		{
			name: "AzureOpenAIReplaceConfig",
			config: map[string]any{
				"provider": "AZURE_OPEN_AI", "base_url": "https://example.openai.azure.com", "api_key": "new",
				"headers": map[string]any{"X-Request-Source": "example"}, "is_function_calling_enabled": false,
				"model_names": []any{"gpt-4o-deployment"}, "is_default_models_enabled": false,
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateAzureOpenAI(context.Background(), integrations.UpdateAzureOpenAIRequest{
					Integration: id, BaseURL: ptr("https://example.openai.azure.com"), APIKey: ptr("new"),
					Headers: ptr(map[string]string{"X-Request-Source": "example"}), FunctionCallingEnabled: ptr(false),
					ModelNames: ptr([]string{"gpt-4o-deployment"}), IsDefaultModelsEnabled: ptr(false),
				})
			},
		},
		{
			name: "AzureOpenAIClearCredentialsAndDeploymentNames",
			config: map[string]any{
				"provider": "AZURE_OPEN_AI", "api_key": nil, "headers": nil,
				"model_names": []any{}, "is_default_models_enabled": true,
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateAzureOpenAI(context.Background(), integrations.UpdateAzureOpenAIRequest{
					Integration: id, APIKey: ptr(""), Headers: ptr(map[string]string{}),
					ModelNames: ptr([]string{}), IsDefaultModelsEnabled: ptr(true),
				})
			},
		},
		{
			name:   "Anthropic",
			config: map[string]any{"provider": "ANTHROPIC", "base_url": nil},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateAnthropic(context.Background(), integrations.UpdateAnthropicRequest{
					Integration: id, Space: "unused", BaseURL: ptr(""),
				})
			},
		},
		{
			name:   "Gemini",
			config: map[string]any{"provider": "GEMINI", "api_key": "new"},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateGemini(context.Background(), integrations.UpdateGeminiRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"),
				})
			},
		},
		{
			name: "AWSBedrock",
			config: map[string]any{
				"provider": "AWS_BEDROCK", "auth": map[string]any{"auth_type": "BEARER_TOKEN", "api_key": "new"},
				"is_default_models_enabled": false, "model_names": []any{"anthropic.claude-3"},
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateAWSBedrock(context.Background(), integrations.UpdateAWSBedrockRequest{
					Integration: id, Space: "unused", IsDefaultModelsEnabled: ptr(false), ModelNames: ptr([]string{"anthropic.claude-3"}),
					Auth: &integrations.CreateAWSBedrockAuth{
						BearerToken: &integrations.CreateAWSBedrockBearerTokenAuth{APIKey: "new"},
					},
				})
			},
		},
		{
			name: "Custom",
			config: map[string]any{
				"provider": "CUSTOM", "headers": nil, "is_default_models_enabled": false,
				"model_names": []any{"custom-model"}, "is_function_calling_enabled": true,
				"auth": map[string]any{
					"auth_type": "OAUTH2_CLIENT_CREDENTIALS", "token_url": "https://oauth.example.com/token",
					"client_id": "client-id", "client_secret": "client-secret", "scopes": "inference", "audience": "models",
				},
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateCustom(context.Background(), integrations.UpdateCustomRequest{
					Integration: id, Space: "unused", Headers: ptr(map[string]string{}), IsDefaultModelsEnabled: ptr(false),
					ModelNames: ptr([]string{"custom-model"}), FunctionCallingEnabled: ptr(true),
					Auth: &integrations.CreateCustomAuth{
						OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{
							TokenURL: "https://oauth.example.com/token", ClientID: "client-id", ClientSecret: "client-secret",
							Scopes: "inference", Audience: "models",
						},
					},
				})
			},
		},
		{
			name: "VertexAI",
			config: map[string]any{
				"provider": "VERTEX_AI", "project_id": "new-project", "location": "us-east1", "project_access_label": "new-label",
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateVertexAI(context.Background(), integrations.UpdateVertexAIRequest{
					Integration: id, Space: "unused", ProjectID: ptr("new-project"), Location: ptr("us-east1"), ProjectAccessLabel: ptr("new-label"),
				})
			},
		},
		{
			name: "NvidiaNIM",
			config: map[string]any{
				"provider": "NVIDIA_NIM", "api_key": "new", "base_url": nil, "headers": map[string]any{"X-Tenant": "team"},
				"is_default_models_enabled": true, "is_function_calling_enabled": false, "model_names": []any{},
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateNvidiaNIM(context.Background(), integrations.UpdateNvidiaNIMRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"), BaseURL: ptr(""), Headers: ptr(map[string]string{"X-Tenant": "team"}),
					IsDefaultModelsEnabled: ptr(true), FunctionCallingEnabled: ptr(false), ModelNames: ptr([]string{}),
				})
			},
		},
		{
			name: "LiteLLM",
			config: map[string]any{
				"provider": "LITELLM", "api_key": "new", "base_url": "https://models.example.com",
				"headers": nil, "model_names": []any{"litellm-model"}, "is_function_calling_enabled": true,
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateLiteLLM(context.Background(), integrations.UpdateLiteLLMRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"), BaseURL: ptr("https://models.example.com"),
					Headers: ptr(map[string]string(nil)), ModelNames: ptr([]string{"litellm-model"}), FunctionCallingEnabled: ptr(true),
				})
			},
		},
		{
			name: "Fireworks",
			config: map[string]any{
				"provider": "FIREWORKS", "api_key": "new", "is_default_models_enabled": true,
				"model_names": []any{}, "is_function_calling_enabled": false,
			},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateFireworks(context.Background(), integrations.UpdateFireworksRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"), IsDefaultModelsEnabled: ptr(true),
					ModelNames: ptr([]string(nil)), FunctionCallingEnabled: ptr(false),
				})
			},
		},
		{
			name:   "TogetherAi",
			config: map[string]any{"provider": "TOGETHER_AI", "model_names": []any{"together-model"}},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateTogetherAi(context.Background(), integrations.UpdateTogetherAiRequest{
					Integration: id, Space: "unused", ModelNames: ptr([]string{"together-model"}),
				})
			},
		},
		{
			name:   "DeepSeek",
			config: map[string]any{"provider": "DEEP_SEEK", "is_default_models_enabled": false},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateDeepSeek(context.Background(), integrations.UpdateDeepSeekRequest{
					Integration: id, Space: "unused", IsDefaultModelsEnabled: ptr(false),
				})
			},
		},
		{
			name:   "TypeSafeAi",
			config: map[string]any{"provider": "TYPE_SAFE_AI", "api_key": "new"},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateTypeSafeAi(context.Background(), integrations.UpdateTypeSafeAiRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"),
				})
			},
		},
		{
			name:   "Perplexity",
			config: map[string]any{"provider": "PERPLEXITY", "api_key": "new"},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdatePerplexity(context.Background(), integrations.UpdatePerplexityRequest{
					Integration: id, Space: "unused", APIKey: ptr("new"),
				})
			},
		},
		{
			name:   "Cloudflare",
			config: map[string]any{"provider": "CLOUDFLARE", "account_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "api_key": "new"},
			update: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.UpdateCloudflare(context.Background(), integrations.UpdateCloudflareRequest{
					Integration: id, Space: "unused", AccountID: ptr("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"), APIKey: ptr("new"),
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := llmUnion(t, id, "provider-patch")
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPatch || r.URL.Path != "/v2/integrations/"+id {
					t.Errorf("request = %s %s, want PATCH by ID", r.Method, r.URL.Path)
				}
				var body wireUpdate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode update body: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if body.Type != "LLM" || !reflect.DeepEqual(body.Config, tt.config) || body.Name != nil || body.Scopings != nil {
					t.Errorf("request body = %+v, want type LLM and config %v", body, tt.config)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(response)
			})
			result, err := tt.update(c.Integrations)
			if err != nil {
				t.Fatalf("update: %v", err)
			}
			llm, err := result.AsLlmIntegration()
			if err != nil || llm.Id != id {
				t.Errorf("updated integration = %q, %v, want %q", llm.Id, err, id)
			}
		})
	}
}

func TestUpdateLLMProviderRejectsBlankRequiredFields(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		field      string
		allowClear bool
		update     func(*integrations.Client, *string) (*integrations.Integration, error)
	}{
		{
			name:  "OpenAIKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateOpenAI(ctx, integrations.UpdateOpenAIRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name: "AzureOpenAIKey", field: "api_key", allowClear: true,
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateAzureOpenAI(ctx, integrations.UpdateAzureOpenAIRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "AzureOpenAIBaseURL",
			field: "base_url",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateAzureOpenAI(ctx, integrations.UpdateAzureOpenAIRequest{Integration: "provider-patch", BaseURL: value})
			},
		},
		{
			name:  "AnthropicKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateAnthropic(ctx, integrations.UpdateAnthropicRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "GeminiKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateGemini(ctx, integrations.UpdateGeminiRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "LiteLLMKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateLiteLLM(ctx, integrations.UpdateLiteLLMRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "FireworksKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateFireworks(ctx, integrations.UpdateFireworksRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "TogetherAiKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateTogetherAi(ctx, integrations.UpdateTogetherAiRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "DeepSeekKey",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateDeepSeek(ctx, integrations.UpdateDeepSeekRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "TypeSafeAi",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateTypeSafeAi(ctx, integrations.UpdateTypeSafeAiRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "Perplexity",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdatePerplexity(ctx, integrations.UpdatePerplexityRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "Cloudflare",
			field: "api_key",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateCloudflare(ctx, integrations.UpdateCloudflareRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name:  "CloudflareAccountID",
			field: "account_id",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateCloudflare(ctx, integrations.UpdateCloudflareRequest{Integration: "provider-patch", AccountID: value})
			},
		},
		{
			name:  "Custom",
			field: "base_url",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateCustom(ctx, integrations.UpdateCustomRequest{Integration: "provider-patch", BaseURL: value})
			},
		},
		{
			name:  "LiteLLM",
			field: "base_url",
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateLiteLLM(ctx, integrations.UpdateLiteLLMRequest{Integration: "provider-patch", BaseURL: value})
			},
		},
		{
			name: "CustomAPIKey", field: "api_key", allowClear: true,
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateCustom(ctx, integrations.UpdateCustomRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name: "NvidiaNIMAPIKey", field: "api_key", allowClear: true,
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateNvidiaNIM(ctx, integrations.UpdateNvidiaNIMRequest{Integration: "provider-patch", APIKey: value})
			},
		},
		{
			name: "AnthropicBaseURL", field: "base_url", allowClear: true,
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateAnthropic(ctx, integrations.UpdateAnthropicRequest{Integration: "provider-patch", BaseURL: value})
			},
		},
		{
			name: "NvidiaNIMBaseURL", field: "base_url", allowClear: true,
			update: func(c *integrations.Client, value *string) (*integrations.Integration, error) {
				return c.UpdateNvidiaNIM(ctx, integrations.UpdateNvidiaNIMRequest{Integration: "provider-patch", BaseURL: value})
			},
		},
	}

	for _, tt := range tests {
		for _, input := range []struct{ name, value string }{{"empty", ""}, {"whitespace", " \t\n"}} {
			if tt.allowClear && input.value == "" {
				continue
			}
			t.Run(tt.name+"/"+input.name, func(t *testing.T) {
				c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
					t.Errorf("blank %s contacted the server: %s %s", tt.field, r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
				})
				_, err := tt.update(c.Integrations, &input.value)
				if !errors.Is(err, integrations.ErrBlankUpdateField) || !strings.Contains(err.Error(), tt.field) {
					t.Errorf("update error = %v, want a validation error for %s", err, tt.field)
				}
			})
		}
	}
}

func TestUpdateLLMProviderMetadata(t *testing.T) {
	id := helperID("Integration", "metadata")
	tests := []struct {
		name     string
		rename   *string
		scopings *[]integrations.IntegrationScoping
	}{
		{name: "Rename", rename: ptr("new-name")},
		{name: "ClearScopings", scopings: ptr([]integrations.IntegrationScoping{})},
		{name: "ClearScopingsWithNilSlice", scopings: ptr([]integrations.IntegrationScoping(nil))},
		{name: "NoFields"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := llmUnion(t, id, "original-name")
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if tt.rename == nil && tt.scopings == nil {
					t.Error("an empty patch contacted the server")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v2/integrations":
					query := r.URL.Query()
					if query.Get("name") != "original-name" || query.Get("type") != "LLM" || query.Get("space_name") != "target-space" {
						t.Errorf("name resolution query = %v, want name, type and space filters", query)
					}
					_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{Integrations: []integrations.Integration{current}})
				case r.Method == http.MethodPatch && r.URL.Path == "/v2/integrations/"+id:
					var body wireUpdate
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode update body: %v", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					if !reflect.DeepEqual(body.Config, map[string]any{"provider": "OPEN_AI"}) {
						t.Errorf("config = %v, want provider only", body.Config)
					}
					if !reflect.DeepEqual(body.Name, tt.rename) {
						t.Errorf("name = %v, want %v", body.Name, tt.rename)
					}
					if tt.scopings == nil && body.Scopings != nil ||
						tt.scopings != nil && (body.Scopings == nil || len(*body.Scopings) != 0) {
						t.Errorf("scopings = %v, want %v", body.Scopings, tt.scopings)
					}
					_ = json.NewEncoder(w).Encode(current)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			_, err := c.Integrations.UpdateOpenAI(context.Background(), integrations.UpdateOpenAIRequest{
				Integration: "original-name", Space: "target-space", Name: tt.rename, Scopings: tt.scopings,
			})
			if tt.rename == nil && tt.scopings == nil {
				if !errors.Is(err, integrations.ErrNoUpdateFields) {
					t.Errorf("update error = %v, want ErrNoUpdateFields", err)
				}
			} else if err != nil {
				t.Errorf("update: %v", err)
			}
		})
	}
}

func TestCreateLLMProviderOptions(t *testing.T) {
	tests := []struct {
		name         string
		create       func(*integrations.Client) (*integrations.Integration, error)
		want         map[string]any
		wantScopings []map[string]any
		err          error
	}{
		{
			name: "AzureOpenAICustomDeployment",
			create: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateAzureOpenAI(context.Background(), integrations.CreateAzureOpenAIRequest{
					Name: "provider-options", BaseURL: "https://example.openai.azure.com", APIKey: "key",
					Headers: map[string]string{"X-Request-Source": "example"}, ModelNames: []string{"gpt-4o-deployment"},
					IsDefaultModelsEnabled: integrations.BooleanDisabled, FunctionCallingEnabled: integrations.BooleanDisabled,
					Scopings: []integrations.IntegrationScoping{{SpaceId: ptr("space-azure")}},
				})
			},
			want: map[string]any{
				"provider": "AZURE_OPEN_AI", "base_url": "https://example.openai.azure.com", "api_key": "key",
				"headers": map[string]any{"X-Request-Source": "example"}, "model_names": []any{"gpt-4o-deployment"},
				"is_default_models_enabled": false, "is_function_calling_enabled": false,
			},
			wantScopings: []map[string]any{{"space_id": "space-azure"}},
		},
		{
			name: "AzureOpenAIDefaultCatalog",
			create: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateAzureOpenAI(context.Background(), integrations.CreateAzureOpenAIRequest{
					Name: "provider-options", BaseURL: "https://example.openai.azure.com",
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			want: map[string]any{
				"provider": "AZURE_OPEN_AI", "base_url": "https://example.openai.azure.com", "is_default_models_enabled": true,
			},
		},
		{
			name: "AnthropicBaseURL",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateAnthropic(context.Background(), integrations.CreateAnthropicRequest{Name: "provider-options", APIKey: "key", BaseURL: "https://models.example.com"})
			},
			want: map[string]any{"provider": "ANTHROPIC", "api_key": "key", "base_url": "https://models.example.com"},
		},
		{
			name: "FireworksBooleanSettingsOmitted",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateFireworks(context.Background(), integrations.CreateFireworksRequest{
					Name: "provider-options", APIKey: "key",
				})
			},
			want: map[string]any{"provider": "FIREWORKS", "api_key": "key"},
		},
		{
			name: "FireworksFunctionCallingEnabled",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateFireworks(context.Background(), integrations.CreateFireworksRequest{
					Name: "provider-options", APIKey: "key",
					FunctionCallingEnabled: integrations.BooleanEnabled, IsDefaultModelsEnabled: integrations.BooleanDisabled,
				})
			},
			want: map[string]any{
				"provider": "FIREWORKS", "api_key": "key", "is_function_calling_enabled": true, "is_default_models_enabled": false,
			},
		},
		{
			name: "FireworksFunctionCallingDisabled",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateFireworks(context.Background(), integrations.CreateFireworksRequest{
					Name: "provider-options", APIKey: "key",
					FunctionCallingEnabled: integrations.BooleanDisabled, IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			want: map[string]any{
				"provider": "FIREWORKS", "api_key": "key", "is_function_calling_enabled": false, "is_default_models_enabled": true,
			},
		},
		{
			name: "FireworksInvalidBooleanSetting",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateFireworks(context.Background(), integrations.CreateFireworksRequest{
					Name: "provider-options", APIKey: "key", FunctionCallingEnabled: integrations.BooleanSetting(3),
				})
			},
			err: integrations.ErrInvalidBooleanSetting,
		},
		{
			name: "CustomOmittedAuth",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name: "provider-options", BaseURL: "https://models.example.com",
					ModelNames: []string{"test-model"},
				})
			},
			want: map[string]any{
				"provider": "CUSTOM", "base_url": "https://models.example.com", "model_names": []any{"test-model"},
			},
		},
		{
			name: "CustomDefaultAuth",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:                   "provider-options",
					BaseURL:                "https://models.example.com",
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
					Auth:                   integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{APIKey: "key"}},
				})
			},
			want: map[string]any{
				"provider": "CUSTOM", "base_url": "https://models.example.com", "is_default_models_enabled": true,
				"auth": map[string]any{"auth_type": "DEFAULT", "api_key": "key"},
			},
		},
		{
			name: "CustomOAuth",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:    "provider-options",
					BaseURL: "https://models.example.com", IsDefaultModelsEnabled: integrations.BooleanEnabled,
					Auth: integrations.CreateCustomAuth{
						OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{
							TokenURL: "https://auth.example.com/token", ClientID: "client", ClientSecret: "secret",
							Scopes: "read models", Audience: "https://models.example.com",
						},
					},
				})
			},
			want: map[string]any{
				"provider": "CUSTOM", "base_url": "https://models.example.com", "is_default_models_enabled": true,
				"auth": map[string]any{
					"auth_type": "OAUTH2_CLIENT_CREDENTIALS", "token_url": "https://auth.example.com/token",
					"client_id": "client", "client_secret": "secret", "scopes": "read models",
					"audience": "https://models.example.com",
				},
			},
		},
		{
			name: "CustomConflictingAuth",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:    "provider-options",
					BaseURL: "https://models.example.com",
					APIKey:  "key",
					Auth:    integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{}},
				})
			},
			err: integrations.ErrConflictingCustomCredentials,
		},
		{
			name: "CustomMultipleAuthModes",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:    "provider-options",
					BaseURL: "https://models.example.com",
					Auth: integrations.CreateCustomAuth{
						Default:                 &integrations.CreateCustomDefaultAuth{},
						OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{},
					},
				})
			},
			err: integrations.ErrInvalidCustomAuth,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := llmUnion(t, helperID("Integration", "created-id"), "provider-options")
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.err != nil {
					t.Error("invalid configuration contacted the server")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.Method != http.MethodPost || r.URL.Path != "/v2/integrations" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var body wireCreateLlm
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode create body: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if body.Type != "LLM" || !reflect.DeepEqual(body.Config, tt.want) {
					t.Errorf("request body = %+v, want type LLM and config %v", body, tt.want)
				}
				if !reflect.DeepEqual(body.Scopings, tt.wantScopings) {
					t.Errorf("scopings = %v, want %v", body.Scopings, tt.wantScopings)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(response)
			})
			_, err := tt.create(c.Integrations)
			if !errors.Is(err, tt.err) {
				t.Errorf("create error = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestCreateLLMRejectsBlankCredentialsAndURLs(t *testing.T) {
	validURL := "https://models.example.com"
	tests := []struct {
		name   string
		create func(*integrations.Client) (*integrations.Integration, error)
		field  string
	}{
		{
			name: "OpenAI/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateOpenAI(context.Background(), integrations.CreateOpenAIRequest{Name: "blank-field", APIKey: " \t"})
			},
		},
		{
			name: "AzureOpenAI/missing_base_url", field: "base_url",
			create: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateAzureOpenAI(context.Background(), integrations.CreateAzureOpenAIRequest{
					Name: "blank-field", IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
		},
		{
			name: "AzureOpenAI/blank_base_url", field: "base_url",
			create: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateAzureOpenAI(context.Background(), integrations.CreateAzureOpenAIRequest{
					Name: "blank-field", BaseURL: " \t", IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
		},
		{
			name: "AzureOpenAI/blank_api_key", field: "api_key",
			create: func(c *integrations.Client) (*integrations.Integration, error) {
				return c.CreateAzureOpenAI(context.Background(), integrations.CreateAzureOpenAIRequest{
					Name: "blank-field", BaseURL: validURL, APIKey: " \t", IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
		},
		{
			name: "Anthropic/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateAnthropic(context.Background(), integrations.CreateAnthropicRequest{Name: "blank-field", APIKey: " \t"})
			},
		},
		{
			name: "Gemini/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateGemini(context.Background(), integrations.CreateGeminiRequest{Name: "blank-field"})
			},
		},
		{
			name: "LiteLLM/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateLiteLLM(context.Background(), integrations.CreateLiteLLMRequest{Name: "blank-field", BaseURL: validURL, APIKey: " \t"})
			},
		},
		{
			name: "Fireworks/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateFireworks(context.Background(), integrations.CreateFireworksRequest{Name: "blank-field"})
			},
		},
		{
			name: "TogetherAi/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateTogetherAi(context.Background(), integrations.CreateTogetherAiRequest{Name: "blank-field", APIKey: " \t"})
			},
		},
		{
			name: "DeepSeek/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateDeepSeek(context.Background(), integrations.CreateDeepSeekRequest{Name: "blank-field"})
			},
		},
		{
			name: "TypeSafeAi/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateTypeSafeAi(context.Background(), integrations.CreateTypeSafeAiRequest{Name: "blank-field"})
			},
		},
		{
			name: "Perplexity/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreatePerplexity(context.Background(), integrations.CreatePerplexityRequest{Name: "blank-field", APIKey: " \t"})
			},
		},
		{
			name: "Cloudflare/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCloudflare(context.Background(), integrations.CreateCloudflareRequest{Name: "blank-field", AccountID: strings.Repeat("a", 32)})
			},
		},
		{
			name: "Cloudflare/account_id", field: "account_id",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCloudflare(context.Background(), integrations.CreateCloudflareRequest{Name: "blank-field", APIKey: "key", AccountID: " \t"})
			},
		},
		{
			name: "Anthropic/base_url", field: "base_url",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateAnthropic(context.Background(), integrations.CreateAnthropicRequest{Name: "blank-field", APIKey: "key", BaseURL: " \t"})
			},
		},
		{
			name: "Custom/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{Name: "blank-field", BaseURL: validURL, APIKey: " \t"})
			},
		},
		{
			name: "Custom/base_url", field: "base_url",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{Name: "blank-field", BaseURL: " \t"})
			},
		},
		{
			name: "LiteLLM/base_url", field: "base_url",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateLiteLLM(context.Background(), integrations.CreateLiteLLMRequest{Name: "blank-field", APIKey: "key"})
			},
		},
		{
			name: "NvidiaNIM/api_key", field: "api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateNvidiaNIM(context.Background(), integrations.CreateNvidiaNIMRequest{Name: "blank-field", APIKey: " \t"})
			},
		},
		{
			name: "NvidiaNIM/base_url", field: "base_url",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateNvidiaNIM(context.Background(), integrations.CreateNvidiaNIMRequest{Name: "blank-field", BaseURL: " \t"})
			},
		},
		{
			name: "Custom/default_auth/api_key", field: "auth.api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:    "blank-field",
					BaseURL: validURL,
					Auth:    integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{APIKey: " \t"}},
				})
			},
		},
		{
			name: "Custom/oauth/token_url", field: "auth.token_url",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateCustom(context.Background(), integrations.CreateCustomRequest{
					Name:    "blank-field",
					BaseURL: validURL,
					Auth: integrations.CreateCustomAuth{OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{
						TokenURL: " \t", ClientID: "client", ClientSecret: "secret",
					}},
				})
			},
		},
		{
			name: "AWSBedrock/bearer_token/api_key", field: "auth.api_key",
			create: func(client *integrations.Client) (*integrations.Integration, error) {
				return client.CreateAWSBedrock(context.Background(), integrations.CreateAWSBedrockRequest{
					Name: "blank-field",
					Auth: integrations.CreateAWSBedrockAuth{BearerToken: &integrations.CreateAWSBedrockBearerTokenAuth{APIKey: " \t"}},
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("blank %s contacted the server: %s %s", tt.field, r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			})
			_, err := tt.create(c.Integrations)
			if !errors.Is(err, integrations.ErrBlankCreateField) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("create error = %v, want a validation error for %s", err, tt.field)
			}
		})
	}
}

func TestCustomOAuthRejectsBlankCredentials(t *testing.T) {
	tests := []struct {
		name         string
		field        string
		clientID     string
		clientSecret string
	}{
		{name: "EmptyClientID", field: "auth.client_id", clientSecret: "secret"},
		{name: "WhitespaceClientID", field: "auth.client_id", clientID: " \t", clientSecret: "secret"},
		{name: "EmptyClientSecret", field: "auth.client_secret", clientID: "client"},
		{name: "WhitespaceClientSecret", field: "auth.client_secret", clientID: "client", clientSecret: " \t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := integrations.CreateCustomAuth{
				OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{
					TokenURL:     "https://auth.example.com/token",
					ClientID:     tt.clientID,
					ClientSecret: tt.clientSecret,
				},
			}
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("blank %s contacted the server: %s %s", tt.field, r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			})
			_, err := c.Integrations.CreateCustom(context.Background(), integrations.CreateCustomRequest{
				Name: "blank-field", BaseURL: "https://models.example.com", Auth: auth,
			})
			if !errors.Is(err, integrations.ErrBlankCreateField) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("create error = %v, want a validation error for %s", err, tt.field)
			}
			_, err = c.Integrations.UpdateCustom(context.Background(), integrations.UpdateCustomRequest{
				Integration: "blank-field", Auth: &auth,
			})
			if !errors.Is(err, integrations.ErrBlankUpdateField) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("update error = %v, want a validation error for %s", err, tt.field)
			}
		})
	}
}

func TestVertexAIRejectsBlankConfigFields(t *testing.T) {
	tests := []struct {
		name  string
		field string
		blank string
	}{
		{name: "EmptyProjectID", field: "project_id"},
		{name: "WhitespaceProjectID", field: "project_id", blank: " \t"},
		{name: "EmptyLocation", field: "location"},
		{name: "WhitespaceLocation", field: "location", blank: " \t"},
		{name: "EmptyProjectAccessLabel", field: "project_access_label"},
		{name: "WhitespaceProjectAccessLabel", field: "project_access_label", blank: " \t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			create := integrations.CreateVertexAIRequest{
				Name: "blank-field", ProjectID: "project", Location: "us-central1", ProjectAccessLabel: "access-label",
			}
			update := integrations.UpdateVertexAIRequest{Integration: "blank-field"}
			switch tt.field {
			case "project_id":
				create.ProjectID, update.ProjectID = tt.blank, ptr(tt.blank)
			case "location":
				create.Location, update.Location = tt.blank, ptr(tt.blank)
			case "project_access_label":
				create.ProjectAccessLabel, update.ProjectAccessLabel = tt.blank, ptr(tt.blank)
			}
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("blank %s contacted the server: %s %s", tt.field, r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			})
			_, err := c.Integrations.CreateVertexAI(context.Background(), create)
			if !errors.Is(err, integrations.ErrBlankCreateField) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("create error = %v, want a validation error for %s", err, tt.field)
			}
			_, err = c.Integrations.UpdateVertexAI(context.Background(), update)
			if !errors.Is(err, integrations.ErrBlankUpdateField) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("update error = %v, want a validation error for %s", err, tt.field)
			}
		})
	}
}

func TestUpdateCustomAuth(t *testing.T) {
	id := helperID("Integration", "custom")
	tests := []struct {
		name   string
		key    *string
		auth   *integrations.CreateCustomAuth
		config map[string]any
		err    error
	}{
		{
			name: "ConflictingAuth",
			key:  ptr("new-key"),
			auth: &integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{}},
			err:  integrations.ErrConflictingCustomCredentials,
		},
		{
			name: "ConflictingAuthWithClear",
			key:  ptr(""),
			auth: &integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{}},
			err:  integrations.ErrConflictingCustomCredentials,
		},
		{name: "EmptyAuth", auth: &integrations.CreateCustomAuth{}, err: integrations.ErrInvalidCustomAuth},
		{
			name: "MultipleModes",
			auth: &integrations.CreateCustomAuth{
				Default:                 &integrations.CreateCustomDefaultAuth{},
				OAuth2ClientCredentials: &integrations.CreateCustomOAuth2ClientCredentialsAuth{},
			},
			err: integrations.ErrInvalidCustomAuth,
		},
		{
			name: "DefaultAuthClearsCredential",
			auth: &integrations.CreateCustomAuth{Default: &integrations.CreateCustomDefaultAuth{}},
			config: map[string]any{
				"provider": "CUSTOM",
				"auth":     map[string]any{"auth_type": "DEFAULT"},
			},
		},
		{
			name:   "ExplicitKeyClear",
			key:    ptr(""),
			config: map[string]any{"provider": "CUSTOM", "api_key": nil},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.err != nil {
					t.Error("invalid auth contacted the server")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.Method != http.MethodPatch || r.URL.Path != "/v2/integrations/"+id {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var body wireUpdate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode update body: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if body.Type != "LLM" || !reflect.DeepEqual(body.Config, tt.config) {
					t.Errorf("request body = %+v, want type LLM and config %v", body, tt.config)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(llmUnion(t, id, "custom"))
			})
			_, err := c.Integrations.UpdateCustom(context.Background(), integrations.UpdateCustomRequest{
				Integration: id, APIKey: tt.key, Auth: tt.auth,
			})
			if !errors.Is(err, tt.err) {
				t.Errorf("update error = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestUpdateLLMProviderMismatch(t *testing.T) {
	id := helperID("Integration", "mismatch")
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v2/integrations/"+id {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body wireUpdate
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode update body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Config["provider"] != "OPEN_AI" {
			t.Errorf("config = %v, want the selected provider", body.Config)
		}
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"status":422,"detail":"provider is immutable"}`)
	})
	_, err := c.Integrations.UpdateOpenAI(context.Background(), integrations.UpdateOpenAIRequest{
		Integration: id, Name: ptr("new-name"),
	})
	var unprocessable *arize.UnprocessableEntityError
	if !errors.As(err, &unprocessable) || unprocessable.Detail != "provider is immutable" {
		t.Errorf("update error = %v, want the provider mismatch from REST", err)
	}
}

func TestListIntegrationsTerminalCursor(t *testing.T) {
	client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/integrations" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"integrations":[],"pagination":{"has_more":false,"next_cursor":null}}`)
	})
	page, err := client.Integrations.List(context.Background(), integrations.ListRequest{})
	if err != nil || page == nil {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
	if want := (arize.PaginationMetadata{}); page.Pagination != want {
		t.Errorf("pagination = %+v, want %+v", page.Pagination, want)
	}
}

func TestIntegrations(t *testing.T) {
	// Handler constructors decode the request body, run the caller-supplied
	// assert closure inside the handler (where the request is in scope, per
	// the AGENTS.md rule: never assert via shared captured state), and respond
	// with a canned integration. The `check` closure validates only the
	// returned value and error.
	agentCreateHandler := func(id, name string, assert func(body wireCreateAgent)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body wireCreateAgent
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			assert(body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(agentUnion(t, id, name))
		}
	}
	llmCreateHandler := func(id, name string, assert func(body wireCreateLlm)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body wireCreateLlm
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			assert(body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(llmUnion(t, id, name))
		}
	}
	agentUpdateHandler := func(id, name string, assert func(body wireUpdate, raw map[string]any)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body wireUpdate
			rawBytes, _ := io.ReadAll(r.Body)
			raw := map[string]any{}
			_ = json.Unmarshal(rawBytes, &body)
			_ = json.Unmarshal(rawBytes, &raw)
			assert(body, raw)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(agentUnion(t, id, name))
		}
	}
	llmUpdateHandler := func(id, name string, assert func(body wireUpdate, raw map[string]any)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body wireUpdate
			rawBytes, _ := io.ReadAll(r.Body)
			raw := map[string]any{}
			_ = json.Unmarshal(rawBytes, &body)
			_ = json.Unmarshal(rawBytes, &raw)
			assert(body, raw)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(llmUnion(t, id, name))
		}
	}

	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
		check   func(t *testing.T, got any, err error)
	}{
		{
			name: "List_LLM_Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != "LLM" {
					t.Errorf("type query: got %q, want %q", got, "LLM")
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
					Integrations: []integrations.Integration{llmUnion(t, "int-1", "my-llm")},
					Pagination:   arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{Type: integrations.IntegrationTypeLLM, Limit: 10})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.ListIntegrations)
				if len(resp.Integrations) != 1 {
					t.Fatalf("expected 1 integration, got %d", len(resp.Integrations))
				}
				llm, err := resp.Integrations[0].AsLlmIntegration()
				if err != nil {
					t.Fatalf("unwrap llm: %v", err)
				}
				if llm.Name != "my-llm" {
					t.Errorf("name: got %q, want %q", llm.Name, "my-llm")
				}
			},
		},
		{
			name: "List_Agent_Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != "AGENT" {
					t.Errorf("type query: got %q, want %q", got, "AGENT")
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
					Integrations: []integrations.Integration{agentUnion(t, "int-a", "my-agent")},
					Pagination:   arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{Type: integrations.IntegrationTypeAgent})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.ListIntegrations)
				agent, err := resp.Integrations[0].AsAgentIntegration()
				if err != nil {
					t.Fatalf("unwrap agent: %v", err)
				}
				if agent.Config.Endpoint == "" {
					t.Error("expected agent config endpoint to be populated")
				}
			},
		},
		{
			name: "List_Untyped_Merged",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if _, ok := r.URL.Query()["type"]; ok {
					t.Errorf("type query param should be omitted, got %q", r.URL.Query().Get("type"))
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
					Integrations: []integrations.Integration{
						llmUnion(t, "int-1", "my-llm"),
						agentUnion(t, "int-a", "my-agent"),
					},
					Pagination: arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.ListIntegrations)
				if len(resp.Integrations) != 2 {
					t.Fatalf("expected 2 integrations, got %d", len(resp.Integrations))
				}
				var types []string
				for _, it := range resp.Integrations {
					d, err := it.Discriminator()
					if err != nil {
						t.Fatalf("discriminator: %v", err)
					}
					types = append(types, d)
				}
				if types[0] != "LLM" || types[1] != "AGENT" {
					t.Errorf("discriminators: got %v, want [LLM AGENT]", types)
				}
			},
		},
		{
			name: "List_QueryParams",
			handler: func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if got := q.Get("name"); got != "openai" {
					t.Errorf("name: got %q, want %q", got, "openai")
				}
				if got := q.Get("space_id"); got != helperID("Space", "demo") {
					t.Errorf("space_id: got %q", got)
				}
				if got := q.Get("limit"); got != "25" {
					t.Errorf("limit: got %q, want %q", got, "25")
				}
				if got := q.Get("cursor"); got != "next-page-token" {
					t.Errorf("cursor: got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
					Pagination: arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{
					Type:   integrations.IntegrationTypeLLM,
					Name:   "openai",
					Space:  helperID("Space", "demo"),
					Limit:  25,
					Cursor: "next-page-token",
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "List_DefaultLimit_SpaceNameSubstring",
			handler: func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if got := q.Get("limit"); got != "50" {
					t.Errorf("default limit: got %q, want %q", got, "50")
				}
				if got := q.Get("space_name"); got != "prod" {
					t.Errorf("space_name: got %q, want %q", got, "prod")
				}
				if got := q.Get("space_id"); got != "" {
					t.Errorf("space_id should be empty when filtering by name, got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
					Pagination: arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{
					Type:  integrations.IntegrationTypeAgent,
					Space: "prod", // bare name → space_name substring filter
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Get_Agent_Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(agentUnion(t, "int-a", "my-agent"))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.Get(ctx, integrations.GetRequest{
					Integration: helperID("Integration", "int-a"),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.Integration)
				agent, err := resp.AsAgentIntegration()
				if err != nil {
					t.Fatalf("unwrap agent: %v", err)
				}
				if agent.Name != "my-agent" {
					t.Errorf("name: got %q, want %q", agent.Name, "my-agent")
				}
			},
		},
		{
			name: "Get_Llm_Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(llmUnion(t, "int-1", "my-llm"))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.Get(ctx, integrations.GetRequest{
					Integration: helperID("Integration", "int-1"),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.Integration)
				llm, err := resp.AsLlmIntegration()
				if err != nil {
					t.Fatalf("unwrap llm: %v", err)
				}
				oa, err := llm.Config.AsOpenAiConfig()
				if err != nil {
					t.Fatalf("unwrap openai config: %v", err)
				}
				if oa.Provider != "OPEN_AI" {
					t.Errorf("provider: got %q, want %q", oa.Provider, "OPEN_AI")
				}
			},
		},
		{
			name: "Get_ByName_ResolvesViaList",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case strings.HasSuffix(r.URL.Path, "/v2/integrations"):
					q := r.URL.Query()
					if q.Get("name") != "my-agent" {
						t.Errorf("list query name: got %q, want %q", q.Get("name"), "my-agent")
					}
					if q.Get("type") != "AGENT" {
						t.Errorf("list query type: got %q, want %q", q.Get("type"), "AGENT")
					}
					_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{
						Integrations: []integrations.Integration{agentUnion(t, "int-resolved", "my-agent")},
						Pagination:   arize.PaginationMetadata{HasMore: false},
					})
				case strings.Contains(r.URL.Path, "/v2/integrations/"):
					if !strings.HasSuffix(r.URL.Path, "/int-resolved") {
						t.Errorf("get path: got %q, want suffix /int-resolved", r.URL.Path)
					}
					_ = json.NewEncoder(w).Encode(agentUnion(t, "int-resolved", "my-agent"))
				default:
					t.Errorf("unexpected request path: %q", r.URL.Path)
				}
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.Get(ctx, integrations.GetRequest{
					Integration: "my-agent", // bare name → triggers list-and-match
					Type:        integrations.IntegrationTypeAgent,
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.Integration)
				agent, err := resp.AsAgentIntegration()
				if err != nil {
					t.Fatalf("unwrap agent: %v", err)
				}
				if agent.Id != "int-resolved" {
					t.Errorf("id: got %q, want %q", agent.Id, "int-resolved")
				}
			},
		},
		{
			name: "Get_ByName_MissingType",
			handler: func(w http.ResponseWriter, r *http.Request) {
				t.Error("server should not be called when type is missing for name resolution")
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.Get(ctx, integrations.GetRequest{Integration: "my-agent"})
			},
			check: func(t *testing.T, _ any, err error) {
				if err == nil {
					t.Fatal("expected error resolving a name without a type, got nil")
				}
			},
		},
		{
			name: "Get_NotFound",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"title": "not found", "status": 404})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.Get(ctx, integrations.GetRequest{
					Integration: helperID("Integration", "missing"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				var nfe *arize.NotFoundError
				if !errors.As(err, &nfe) {
					t.Errorf("expected *NotFoundError, got %T: %v", err, err)
				}
			},
		},
		{
			name: "CreateAgent_Success",
			handler: agentCreateHandler("int-new", "new-agent", func(body wireCreateAgent) {
				if body.Type != "AGENT" {
					t.Errorf("type: got %q, want %q", body.Type, "AGENT")
				}
				if body.Name != "new-agent" {
					t.Errorf("name: got %q, want %q", body.Name, "new-agent")
				}
				if body.Description == nil || *body.Description != "my agent" {
					t.Errorf("description: got %v, want %q", body.Description, "my agent")
				}
				if body.Config["endpoint"] != "https://agent.example.com/replay" {
					t.Errorf("config.endpoint: got %v", body.Config["endpoint"])
				}
				if _, ok := body.Config["input_schema"]; !ok {
					t.Error("config.input_schema missing from body")
				}
				// Unset optional collections omitted.
				if _, ok := body.Config["headers"]; ok {
					t.Error("config.headers: expected omitted")
				}
				if body.Scopings != nil {
					t.Errorf("scopings: expected omitted, got %v", body.Scopings)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAgent(ctx, integrations.CreateAgentRequest{
					Name:        "new-agent",
					Endpoint:    "https://agent.example.com/replay",
					InputSchema: map[string]any{"type": "object"},
					Description: "my agent",
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*integrations.Integration)
				if _, err := resp.AsAgentIntegration(); err != nil {
					t.Fatalf("unwrap agent: %v", err)
				}
			},
		},
		{
			name: "CreateAgent_WithPresetsAndHeaders",
			handler: agentCreateHandler("int-p", "agent-presets", func(body wireCreateAgent) {
				hdrs, ok := body.Config["headers"].(map[string]any)
				if !ok || hdrs["X-Token"] != "abc" {
					t.Errorf("config.headers: got %v", body.Config["headers"])
				}
				presets, ok := body.Config["request_presets"].([]any)
				if !ok || len(presets) != 1 {
					t.Errorf("config.request_presets: got %v", body.Config["request_presets"])
					return
				}
				p0 := presets[0].(map[string]any)
				if p0["name"] != "default" {
					t.Errorf("preset name: got %v", p0["name"])
				}
				if p0["description"] != "the default preset" {
					t.Errorf("preset description: got %v", p0["description"])
				}
				if body.Scopings == nil || len(*body.Scopings) != 1 {
					t.Errorf("scopings: got %v", body.Scopings)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAgent(ctx, integrations.CreateAgentRequest{
					Name:        "agent-presets",
					Endpoint:    "https://agent.example.com/replay",
					InputSchema: map[string]any{"type": "object"},
					Headers:     map[string]string{"X-Token": "abc"},
					RequestPresets: []integrations.AgentRequestPresetInput{{
						Name:        "default",
						Config:      map[string]any{"foo": "bar"},
						Description: "the default preset",
					}},
					Scopings: []integrations.IntegrationScoping{{OrganizationId: ptr("org-1")}},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_OpenAI_Success",
			handler: llmCreateHandler("int-oa", "openai", func(body wireCreateLlm) {
				if body.Type != "LLM" {
					t.Errorf("type: got %q, want %q", body.Type, "LLM")
				}
				if want := []map[string]any{{"space_id": "space-openai"}}; !reflect.DeepEqual(body.Scopings, want) {
					t.Errorf("scopings: got %v, want %v", body.Scopings, want)
				}
				if body.Config["provider"] != "OPEN_AI" {
					t.Errorf("config.provider: got %v, want OPEN_AI", body.Config["provider"])
				}
				if body.Config["api_key"] != "sk-secret" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				// IsFunctionCallingEnabled left nil → omitted.
				if _, ok := body.Config["is_function_calling_enabled"]; ok {
					t.Error("config.is_function_calling_enabled: expected omitted")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateOpenAI(ctx, integrations.CreateOpenAIRequest{
					Name:     "openai",
					Scopings: []integrations.IntegrationScoping{{SpaceId: ptr("space-openai")}},
					APIKey:   "sk-secret",
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Anthropic_FunctionCallingDisabled",
			handler: llmCreateHandler("int-an", "anthropic", func(body wireCreateLlm) {
				if body.Config["provider"] != "ANTHROPIC" {
					t.Errorf("config.provider: got %v, want ANTHROPIC", body.Config["provider"])
				}
				v, ok := body.Config["is_function_calling_enabled"]
				if !ok {
					t.Error("is_function_calling_enabled missing; expected false")
				} else if v != false {
					t.Errorf("is_function_calling_enabled: got %v, want false", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAnthropic(ctx, integrations.CreateAnthropicRequest{
					Name:                   "anthropic",
					APIKey:                 "sk-ant",
					FunctionCallingEnabled: integrations.BooleanDisabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Gemini_Success",
			handler: llmCreateHandler("int-gm", "gemini", func(body wireCreateLlm) {
				if body.Config["provider"] != "GEMINI" {
					t.Errorf("config.provider: got %v, want GEMINI", body.Config["provider"])
				}
				if body.Config["api_key"] != "sk-gem" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateGemini(ctx, integrations.CreateGeminiRequest{
					Name:   "gemini",
					APIKey: "sk-gem",
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Custom_Success",
			handler: llmCreateHandler("int-cu", "custom", func(body wireCreateLlm) {
				if body.Config["provider"] != "CUSTOM" {
					t.Errorf("config.provider: got %v, want CUSTOM", body.Config["provider"])
				}
				if body.Config["base_url"] != "https://llm.example.com/v1" {
					t.Errorf("config.base_url: got %v", body.Config["base_url"])
				}
				if body.Config["api_key"] != "sk-custom" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				hdrs, ok := body.Config["headers"].(map[string]any)
				if !ok || hdrs["X-Org"] != "acme" {
					t.Errorf("config.headers: got %v", body.Config["headers"])
				}
				if body.Config["is_default_models_enabled"] != true {
					t.Errorf("config.is_default_models_enabled: got %v, want true", body.Config["is_default_models_enabled"])
				}
				names, ok := body.Config["model_names"].([]any)
				if !ok || len(names) != 1 || names[0] != "my-model" {
					t.Errorf("config.model_names: got %v", body.Config["model_names"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateCustom(ctx, integrations.CreateCustomRequest{
					Name:                   "custom",
					BaseURL:                "https://llm.example.com/v1",
					APIKey:                 "sk-custom",
					Headers:                map[string]string{"X-Org": "acme"},
					ModelNames:             []string{"my-model"},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Custom_ClientCertificate",
			handler: llmCreateHandler("int-cu", "custom", func(body wireCreateLlm) {
				cert, ok := body.Config["client_certificate"].(map[string]any)
				if !ok {
					t.Fatalf("config.client_certificate: got %v", body.Config["client_certificate"])
				}
				want := map[string]any{
					"certificate_pem":         "cert-pem",
					"private_key_pem":         "key-pem",
					"private_key_passphrase":  "secret",
					"apply_to_token_endpoint": false,
					"apply_to_model_endpoint": true,
				}
				for k, v := range want {
					if cert[k] != v {
						t.Errorf("config.client_certificate.%s: got %v, want %v", k, cert[k], v)
					}
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateCustom(ctx, integrations.CreateCustomRequest{
					Name:    "custom",
					BaseURL: "https://llm.example.com/v1",
					ClientCertificate: &integrations.CreateClientCertificateInput{
						CertificatePEM:       "cert-pem",
						PrivateKeyPEM:        "key-pem",
						PrivateKeyPassphrase: "secret",
						ApplyToModelEndpoint: true,
					},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_VertexAI_Success",
			handler: llmCreateHandler("int-vx", "vertex", func(body wireCreateLlm) {
				if body.Config["provider"] != "VERTEX_AI" {
					t.Errorf("config.provider: got %v, want VERTEX_AI", body.Config["provider"])
				}
				if body.Config["project_id"] != "my-proj" {
					t.Errorf("config.project_id: got %v", body.Config["project_id"])
				}
				if body.Config["location"] != "us-central1" {
					t.Errorf("config.location: got %v", body.Config["location"])
				}
				if body.Config["project_access_label"] != "arize-access" {
					t.Errorf("config.project_access_label: got %v", body.Config["project_access_label"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateVertexAI(ctx, integrations.CreateVertexAIRequest{
					Name:               "vertex",
					ProjectID:          "my-proj",
					Location:           "us-central1",
					ProjectAccessLabel: "arize-access",
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_NvidiaNIM_Success",
			handler: llmCreateHandler("int-nv", "nvidia", func(body wireCreateLlm) {
				if body.Config["provider"] != "NVIDIA_NIM" {
					t.Errorf("config.provider: got %v, want NVIDIA_NIM", body.Config["provider"])
				}
				if body.Config["base_url"] != "https://nim.example.com/v1" {
					t.Errorf("config.base_url: got %v", body.Config["base_url"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateNvidiaNIM(ctx, integrations.CreateNvidiaNIMRequest{
					Name:                   "nvidia",
					BaseURL:                "https://nim.example.com/v1",
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_LiteLLM_Success",
			handler: llmCreateHandler("int-ll", "litellm", func(body wireCreateLlm) {
				if body.Config["provider"] != "LITELLM" {
					t.Errorf("config.provider: got %v, want LITELLM", body.Config["provider"])
				}
				if body.Config["base_url"] != "https://litellm.internal:4000" {
					t.Errorf("config.base_url: got %v", body.Config["base_url"])
				}
				if body.Config["api_key"] != "sk-litellm-x" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				if _, present := body.Config["is_default_models_enabled"]; present {
					t.Errorf("config.is_default_models_enabled must not be sent for LITELLM")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateLiteLLM(ctx, integrations.CreateLiteLLMRequest{
					Name:       "litellm",
					BaseURL:    "https://litellm.internal:4000",
					APIKey:     "sk-litellm-x",
					ModelNames: []string{"team-gpt-4o"},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Fireworks_Success",
			handler: llmCreateHandler("int-fw", "fireworks", func(body wireCreateLlm) {
				if body.Config["provider"] != "FIREWORKS" {
					t.Errorf("config.provider: got %v, want FIREWORKS", body.Config["provider"])
				}
				if body.Config["api_key"] != "fw-key-x" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				if body.Config["is_default_models_enabled"] != true {
					t.Errorf("config.is_default_models_enabled: got %v, want true", body.Config["is_default_models_enabled"])
				}
				if _, present := body.Config["base_url"]; present {
					t.Errorf("config.base_url must not be sent for FIREWORKS")
				}
				if _, present := body.Config["headers"]; present {
					t.Errorf("config.headers must not be sent for FIREWORKS")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateFireworks(ctx, integrations.CreateFireworksRequest{
					Name:                   "fireworks",
					APIKey:                 "fw-key-x",
					ModelNames:             []string{"accounts/fireworks/models/llama-v3p1-8b-instruct"},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_TogetherAi_Success",
			handler: llmCreateHandler("int-ta", "together-ai", func(body wireCreateLlm) {
				if body.Config["provider"] != "TOGETHER_AI" {
					t.Errorf("config.provider: got %v, want TOGETHER_AI", body.Config["provider"])
				}
				if body.Config["api_key"] != "together-key-x" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				if body.Config["is_default_models_enabled"] != true {
					t.Errorf("config.is_default_models_enabled: got %v, want true", body.Config["is_default_models_enabled"])
				}
				if _, present := body.Config["base_url"]; present {
					t.Errorf("config.base_url must not be sent for TOGETHER_AI")
				}
				if _, present := body.Config["headers"]; present {
					t.Errorf("config.headers must not be sent for TOGETHER_AI")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateTogetherAi(ctx, integrations.CreateTogetherAiRequest{
					Name:                   "together-ai",
					APIKey:                 "together-key-x",
					ModelNames:             []string{"meta-llama/Llama-3.3-70B-Instruct-Turbo"},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_DeepSeek_Success",
			handler: llmCreateHandler("int-ds", "deepseek", func(body wireCreateLlm) {
				if body.Config["provider"] != "DEEP_SEEK" {
					t.Errorf("config.provider: got %v, want DEEP_SEEK", body.Config["provider"])
				}
				if body.Config["api_key"] != "deepseek-key-x" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				if body.Config["is_default_models_enabled"] != true {
					t.Errorf("config.is_default_models_enabled: got %v, want true", body.Config["is_default_models_enabled"])
				}
				if _, present := body.Config["base_url"]; present {
					t.Errorf("config.base_url must not be sent for DEEP_SEEK")
				}
				if _, present := body.Config["headers"]; present {
					t.Errorf("config.headers must not be sent for DEEP_SEEK")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateDeepSeek(ctx, integrations.CreateDeepSeekRequest{
					Name:                   "deepseek",
					APIKey:                 "deepseek-key-x",
					ModelNames:             []string{"deepseek-flash"},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Bedrock_DefaultAuth",
			handler: llmCreateHandler("int-bd", "bedrock-default", func(body wireCreateLlm) {
				if body.Config["provider"] != "AWS_BEDROCK" {
					t.Errorf("config.provider: got %v, want AWS_BEDROCK", body.Config["provider"])
				}
				if body.Config["is_default_models_enabled"] != true {
					t.Errorf("config.is_default_models_enabled: got %v, want true", body.Config["is_default_models_enabled"])
				}
				auth, ok := body.Config["auth"].(map[string]any)
				if !ok {
					t.Errorf("config.auth: got %v", body.Config["auth"])
					return
				}
				if auth["auth_type"] != "DEFAULT" {
					t.Errorf("auth.auth_type: got %v, want DEFAULT", auth["auth_type"])
				}
				if auth["role_arn"] != "arn:aws:iam::123:role/arize" {
					t.Errorf("auth.role_arn: got %v", auth["role_arn"])
				}
				if auth["external_id"] != "ext-1" {
					t.Errorf("auth.external_id: got %v", auth["external_id"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAWSBedrock(ctx, integrations.CreateAWSBedrockRequest{
					Name: "bedrock-default",
					Auth: integrations.CreateAWSBedrockAuth{
						Default: &integrations.CreateAWSBedrockDefaultAuth{
							RoleARN:    "arn:aws:iam::123:role/arize",
							ExternalID: "ext-1",
						},
					},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Bedrock_BearerTokenAuth",
			handler: llmCreateHandler("int-bb", "bedrock-bearer", func(body wireCreateLlm) {
				auth, ok := body.Config["auth"].(map[string]any)
				if !ok {
					t.Errorf("config.auth: got %v", body.Config["auth"])
					return
				}
				if auth["auth_type"] != "BEARER_TOKEN" {
					t.Errorf("auth.auth_type: got %v, want BEARER_TOKEN", auth["auth_type"])
				}
				if auth["api_key"] != "bedrock-token" {
					t.Errorf("auth.api_key: got %v", auth["api_key"])
				}
				names, ok := body.Config["model_names"].([]any)
				if !ok || len(names) != 1 || names[0] != "anthropic.claude-v2" {
					t.Errorf("config.model_names: got %v", body.Config["model_names"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAWSBedrock(ctx, integrations.CreateAWSBedrockRequest{
					Name: "bedrock-bearer",
					Auth: integrations.CreateAWSBedrockAuth{
						BearerToken: &integrations.CreateAWSBedrockBearerTokenAuth{
							APIKey: "bedrock-token",
						},
					},
					ModelNames: []string{"anthropic.claude-v2"},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "CreateLlm_Bedrock_ProxyWithHeadersAuth",
			handler: llmCreateHandler("int-bp", "bedrock-proxy", func(body wireCreateLlm) {
				auth, ok := body.Config["auth"].(map[string]any)
				if !ok {
					t.Errorf("config.auth: got %v", body.Config["auth"])
					return
				}
				if auth["auth_type"] != "PROXY_WITH_HEADERS" {
					t.Errorf("auth.auth_type: got %v, want PROXY_WITH_HEADERS", auth["auth_type"])
				}
				if auth["base_url"] != "https://proxy.example.com" {
					t.Errorf("auth.base_url: got %v", auth["base_url"])
				}
				hdrs, ok := auth["headers"].(map[string]any)
				if !ok || hdrs["X-Proxy"] != "yes" {
					t.Errorf("auth.headers: got %v", auth["headers"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAWSBedrock(ctx, integrations.CreateAWSBedrockRequest{
					Name: "bedrock-proxy",
					Auth: integrations.CreateAWSBedrockAuth{
						ProxyWithHeaders: &integrations.CreateAWSBedrockProxyWithHeadersAuth{
							BaseURL: "https://proxy.example.com",
							Headers: map[string]string{"X-Proxy": "yes"},
						},
					},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name:    "CreateLlm_Bedrock_InvalidAuth",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAWSBedrock(ctx, integrations.CreateAWSBedrockRequest{
					Name:                   "bedrock-noauth",
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, integrations.ErrInvalidBedrockAuth) {
					t.Errorf("expected ErrInvalidBedrockAuth, got %v", err)
				}
			},
		},
		{
			name:    "CreateLlm_Bedrock_MultipleAuthModes",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAWSBedrock(ctx, integrations.CreateAWSBedrockRequest{
					Name: "bedrock-multiauth",
					Auth: integrations.CreateAWSBedrockAuth{
						Default: &integrations.CreateAWSBedrockDefaultAuth{
							RoleARN: "arn:aws:iam::123:role/arize",
						},
						BearerToken: &integrations.CreateAWSBedrockBearerTokenAuth{
							APIKey: "bedrock-token",
						},
					},
					IsDefaultModelsEnabled: integrations.BooleanEnabled,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, integrations.ErrInvalidBedrockAuth) {
					t.Errorf("expected ErrInvalidBedrockAuth, got %v", err)
				}
			},
		},
		{
			name: "CreateAgent_Conflict",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_ = json.NewEncoder(w).Encode(map[string]any{"title": "conflict", "status": 409})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateAgent(ctx, integrations.CreateAgentRequest{
					Name:        "dup",
					Endpoint:    "https://x.example.com",
					InputSchema: map[string]any{},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				var ce *arize.ConflictError
				if !errors.As(err, &ce) {
					t.Errorf("expected *ConflictError, got %T: %v", err, err)
				}
			},
		},
		{
			name: "UpdateAgent_NameOnly",
			handler: agentUpdateHandler("int-a", "renamed", func(body wireUpdate, raw map[string]any) {
				if body.Type != "AGENT" {
					t.Errorf("type: got %q, want %q", body.Type, "AGENT")
				}
				if body.Name == nil || *body.Name != "renamed" {
					t.Errorf("name: got %v, want %q", body.Name, "renamed")
				}
				// No config fields set → config omitted entirely.
				if _, present := raw["config"]; present {
					t.Error("config: expected omitted when no config fields patched")
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAgent(ctx, integrations.UpdateAgentRequest{
					Integration: helperID("Integration", "int-a"),
					Name:        ptr("renamed"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateAgent_ConfigFields",
			handler: agentUpdateHandler("int-a", "my-agent", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present when config fields patched")
					return
				}
				if body.Config["endpoint"] != "https://new.example.com/replay" {
					t.Errorf("config.endpoint: got %v", body.Config["endpoint"])
				}
				presets, ok := body.Config["request_presets"].([]any)
				if !ok || len(presets) != 1 {
					t.Errorf("config.request_presets: got %v", body.Config["request_presets"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAgent(ctx, integrations.UpdateAgentRequest{
					Integration: helperID("Integration", "int-a"),
					Endpoint:    ptr("https://new.example.com/replay"),
					RequestPresets: &[]integrations.AgentRequestPresetInput{{
						Name:   "p1",
						Config: map[string]any{"a": 1},
					}},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateAgent_ClearScopesFromNilSlice",
			handler: agentUpdateHandler("int-a", "my-agent", func(_ wireUpdate, body map[string]any) {
				if !reflect.DeepEqual(body["scopings"], []any{}) {
					t.Errorf("scopings = %#v, want []", body["scopings"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAgent(ctx, integrations.UpdateAgentRequest{
					Integration: helperID("Integration", "int-a"),
					Scopings:    new([]integrations.IntegrationScoping),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "UpdateAgent_ClearDescription",
			handler: agentUpdateHandler("int-a", "my-agent", func(_ wireUpdate, raw map[string]any) {
				v, present := raw["description"]
				if !present {
					t.Error("description: expected present (explicit null), got omitted")
				}
				if v != nil {
					t.Errorf("description: got %v, want null", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAgent(ctx, integrations.UpdateAgentRequest{
					Integration: helperID("Integration", "int-a"),
					Description: ptr(""), // &"" → clear
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name:    "UpdateAgent_NoFields",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAgent(ctx, integrations.UpdateAgentRequest{
					Integration: helperID("Integration", "int-a"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, integrations.ErrNoUpdateFields) {
					t.Errorf("expected ErrNoUpdateFields, got %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_RotateKey",
			handler: llmUpdateHandler("int-1", "my-llm", func(body wireUpdate, _ map[string]any) {
				if body.Type != "LLM" {
					t.Errorf("type: got %q, want %q", body.Type, "LLM")
				}
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				if body.Config["api_key"] != "sk-rotated" {
					t.Errorf("config.api_key: got %v", body.Config["api_key"])
				}
				if body.Config["is_function_calling_enabled"] != false {
					t.Errorf("config.is_function_calling_enabled: got %v, want false", body.Config["is_function_calling_enabled"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateOpenAI(ctx, integrations.UpdateOpenAIRequest{
					Integration:            helperID("Integration", "int-1"),
					APIKey:                 ptr("sk-rotated"),
					FunctionCallingEnabled: ptr(false),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_BedrockAuth",
			handler: llmUpdateHandler("int-bd", "bedrock", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				auth, ok := body.Config["auth"].(map[string]any)
				if !ok {
					t.Errorf("config.auth: got %v", body.Config["auth"])
					return
				}
				if auth["auth_type"] != "DEFAULT" {
					t.Errorf("auth.auth_type: got %v, want DEFAULT", auth["auth_type"])
				}
				if auth["role_arn"] != "arn:aws:iam::999:role/new" {
					t.Errorf("auth.role_arn: got %v", auth["role_arn"])
				}
				names, ok := body.Config["model_names"].([]any)
				if !ok || len(names) != 1 || names[0] != "anthropic.claude-3" {
					t.Errorf("config.model_names: got %v", body.Config["model_names"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAWSBedrock(ctx, integrations.UpdateAWSBedrockRequest{
					Integration: helperID("Integration", "int-bd"),
					Auth: &integrations.CreateAWSBedrockAuth{
						Default: &integrations.CreateAWSBedrockDefaultAuth{
							RoleARN: "arn:aws:iam::999:role/new",
						},
					},
					ModelNames: &[]string{"anthropic.claude-3"},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name:    "UpdateLlm_BedrockAuth_Invalid",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAWSBedrock(ctx, integrations.UpdateAWSBedrockRequest{
					Integration: helperID("Integration", "int-bd"),
					Auth:        &integrations.CreateAWSBedrockAuth{},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, integrations.ErrInvalidBedrockAuth) {
					t.Errorf("expected ErrInvalidBedrockAuth, got %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_CustomFields",
			handler: llmUpdateHandler("int-cu", "custom", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				if body.Config["base_url"] != "https://new.example.com/v1" {
					t.Errorf("config.base_url: got %v", body.Config["base_url"])
				}
				hdrs, ok := body.Config["headers"].(map[string]any)
				if !ok || hdrs["X-New"] != "1" {
					t.Errorf("config.headers: got %v", body.Config["headers"])
				}
				if body.Config["is_default_models_enabled"] != false {
					t.Errorf("config.is_default_models_enabled: got %v, want false", body.Config["is_default_models_enabled"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration:            helperID("Integration", "int-cu"),
					BaseURL:                ptr("https://new.example.com/v1"),
					Headers:                &map[string]string{"X-New": "1"},
					IsDefaultModelsEnabled: ptr(false),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_ClientCertificateScopesOnly",
			handler: llmUpdateHandler("int-cu", "custom", func(body wireUpdate, _ map[string]any) {
				cert, ok := body.Config["client_certificate"].(map[string]any)
				if !ok {
					t.Fatalf("config.client_certificate: got %v", body.Config["client_certificate"])
				}
				for _, k := range []string{"certificate_pem", "private_key_pem", "private_key_passphrase"} {
					if _, present := cert[k]; present {
						t.Errorf("config.client_certificate.%s: expected omitted", k)
					}
				}
				if cert["apply_to_token_endpoint"] != true || cert["apply_to_model_endpoint"] != false {
					t.Errorf("config.client_certificate scopes: got %v", cert)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration:       helperID("Integration", "int-cu"),
					ClientCertificate: &integrations.UpdateClientCertificateInput{ApplyToTokenEndpoint: true},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_DeleteClientCertificate",
			handler: llmUpdateHandler("int-cu", "custom", func(body wireUpdate, _ map[string]any) {
				v, present := body.Config["client_certificate"]
				if !present {
					t.Error("config.client_certificate: expected present (explicit null), got omitted")
				}
				if v != nil {
					t.Errorf("config.client_certificate: got %v, want null", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration:             helperID("Integration", "int-cu"),
					DeleteClientCertificate: true,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name:    "UpdateLlm_ClientCertificateConflict",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration:             helperID("Integration", "int-cu"),
					ClientCertificate:       &integrations.UpdateClientCertificateInput{ApplyToModelEndpoint: true},
					DeleteClientCertificate: true,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, integrations.ErrClientCertificateConflict) {
					t.Errorf("expected ErrClientCertificateConflict, got %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_HeadersClear",
			handler: llmUpdateHandler("int-cu", "custom", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				v, present := body.Config["headers"]
				if !present {
					t.Error("config.headers: expected present (explicit null), got omitted")
				}
				if v != nil {
					t.Errorf("config.headers: got %v, want null", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				var cleared map[string]string
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration: helperID("Integration", "int-cu"),
					Headers:     &cleared, // pointer to nil map → JSON null
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_ClearApiKey",
			handler: llmUpdateHandler("int-cu", "custom", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				v, present := body.Config["api_key"]
				if !present {
					t.Error("config.api_key: expected present (explicit null), got omitted")
				}
				if v != nil {
					t.Errorf("config.api_key: got %v, want null", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
					Integration: helperID("Integration", "int-cu"),
					APIKey:      ptr(""), // &"" → clear
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_ClearBaseURL",
			handler: llmUpdateHandler("int-an", "anthropic", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				v, present := body.Config["base_url"]
				if !present {
					t.Error("config.base_url: expected present (explicit null), got omitted")
				}
				if v != nil {
					t.Errorf("config.base_url: got %v, want null", v)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateAnthropic(ctx, integrations.UpdateAnthropicRequest{
					Integration: helperID("Integration", "int-an"),
					BaseURL:     ptr(""), // &"" → clear
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "UpdateLlm_VertexAIFields",
			handler: llmUpdateHandler("int-vx", "vertex", func(body wireUpdate, _ map[string]any) {
				if body.Config == nil {
					t.Error("config: expected present")
					return
				}
				if body.Config["project_id"] != "new-proj" {
					t.Errorf("config.project_id: got %v", body.Config["project_id"])
				}
				if body.Config["location"] != "us-east1" {
					t.Errorf("config.location: got %v", body.Config["location"])
				}
				if body.Config["project_access_label"] != "new-label" {
					t.Errorf("config.project_access_label: got %v", body.Config["project_access_label"])
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateVertexAI(ctx, integrations.UpdateVertexAIRequest{
					Integration:        helperID("Integration", "int-vx"),
					ProjectID:          ptr("new-proj"),
					Location:           ptr("us-east1"),
					ProjectAccessLabel: ptr("new-label"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Delete_Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				wantSuffix := "/" + helperID("Integration", "int-1")
				if !strings.HasSuffix(r.URL.Path, wantSuffix) {
					t.Errorf("delete path: got %q, want suffix %q", r.URL.Path, wantSuffix)
				}
				w.WriteHeader(http.StatusNoContent)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Integrations.Delete(ctx, integrations.DeleteRequest{
					Integration: helperID("Integration", "int-1"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Delete_NotFound",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"title": "not found", "status": 404})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Integrations.Delete(ctx, integrations.DeleteRequest{
					Integration: helperID("Integration", "missing"),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				var nfe *arize.NotFoundError
				if !errors.As(err, &nfe) {
					t.Errorf("expected *NotFoundError, got %T: %v", err, err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestServer(t, tt.handler)
			got, err := tt.invoke(context.Background(), client)
			tt.check(t, got, err)
		})
	}
}

func TestDecisionJudgeIntegrations(t *testing.T) {
	createHandler := func(id string, assert func(cfg map[string]any)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var body wireCreateLlm
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			if body.Type != "LLM" {
				t.Errorf("type: got %q, want LLM", body.Type)
			}
			assert(body.Config)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(llmUnion(t, id, body.Name))
		}
	}
	const accountID = "0123456789abcdef0123456789abcdef"

	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
	}{
		{
			name: "CreateLlm_TypeSafeAi",
			handler: createHandler("int-ts", func(cfg map[string]any) {
				want := map[string]any{"provider": "TYPE_SAFE_AI", "api_key": "ts-key"}
				if !reflect.DeepEqual(cfg, want) {
					t.Errorf("config: got %v, want %v", cfg, want)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateTypeSafeAi(ctx, integrations.CreateTypeSafeAiRequest{
					Name:   "type-safe-ai",
					APIKey: "ts-key",
				})
			},
		},
		{
			name: "CreateLlm_Perplexity",
			handler: createHandler("int-pplx", func(cfg map[string]any) {
				want := map[string]any{"provider": "PERPLEXITY", "api_key": "pplx-key"}
				if !reflect.DeepEqual(cfg, want) {
					t.Errorf("config: got %v, want %v", cfg, want)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreatePerplexity(ctx, integrations.CreatePerplexityRequest{
					Name:   "perplexity",
					APIKey: "pplx-key",
				})
			},
		},
		{
			name: "CreateLlm_Cloudflare",
			handler: createHandler("int-cf", func(cfg map[string]any) {
				want := map[string]any{"provider": "CLOUDFLARE", "api_key": "cf-token", "account_id": accountID}
				if !reflect.DeepEqual(cfg, want) {
					t.Errorf("config: got %v, want %v", cfg, want)
				}
			}),
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.CreateCloudflare(ctx, integrations.CreateCloudflareRequest{
					Name:   "cloudflare",
					APIKey: "cf-token", AccountID: accountID,
				})
			},
		},
		{
			name: "List_ProviderFilter",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("provider"); got != "CLOUDFLARE" {
					t.Errorf("provider: got %q, want CLOUDFLARE", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{Pagination: arize.PaginationMetadata{HasMore: false}})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{Provider: integrations.LLMProviderCloudflare})
			},
		},
		{
			name: "List_NoProviderByDefault",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("provider") {
					t.Errorf("provider must be absent, got %q", r.URL.Query().Get("provider"))
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(integrations.ListIntegrations{Pagination: arize.PaginationMetadata{HasMore: false}})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.List(ctx, integrations.ListRequest{})
			},
		},
		{
			name: "UpdateLlm_CloudflareAccountID",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireUpdate
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &body)
				want := map[string]any{"provider": "CLOUDFLARE", "api_key": "cf-token-2", "account_id": accountID}
				if !reflect.DeepEqual(body.Config, want) {
					t.Errorf("config: got %v, want %v", body.Config, want)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(llmUnion(t, "int-cf", "cloudflare"))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Integrations.UpdateCloudflare(ctx, integrations.UpdateCloudflareRequest{
					Integration: helperID("Integration", "int-cf"),
					APIKey:      ptr("cf-token-2"),
					AccountID:   ptr(accountID),
				})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestServer(t, tt.handler)
			if _, err := tt.invoke(context.Background(), client); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDecisionJudgeIntegrations_ReadConfigs(t *testing.T) {
	var cfg integrations.LLMConfig
	if err := json.Unmarshal([]byte(`{"provider":"CLOUDFLARE","has_api_key":true,"account_id":"0123456789abcdef0123456789abcdef"}`), &cfg); err != nil {
		t.Fatal(err)
	}
	v, err := cfg.ValueByDiscriminator()
	if err != nil {
		t.Fatal(err)
	}
	cf, ok := v.(integrations.CloudflareConfig)
	if !ok {
		t.Fatalf("expected CloudflareConfig, got %T", v)
	}
	if cf.AccountId != "0123456789abcdef0123456789abcdef" || !cf.HasApiKey {
		t.Errorf("unexpected config: %+v", cf)
	}
}
