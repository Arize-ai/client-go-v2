package evaluators_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/evaluators"
)

func testID(suffix string) string {
	return base64.StdEncoding.EncodeToString([]byte("Evaluator:1:" + suffix))
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *arize.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := arize.NewClient(arize.Config{
		APIKey: "test-key", APIHost: srv.Listener.Addr().String(), APIScheme: "http",
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// wireEvaluatorCreate mirrors the JSON shape of the Create request body so
// tests can assert on the type discriminator and template config without
// importing internal/generated.
type wireEvaluatorCreate struct {
	Type    string `json:"type"`
	Version struct {
		CommitMessage string `json:"commit_message"`
		CodeConfig    struct {
			Type string `json:"type"`
		} `json:"code_config"`
		TemplateConfig wireTemplateConfig `json:"template_config"`
		RemoteConfig   struct {
			IntegrationId string `json:"integration_id"`
		} `json:"remote_config"`
	} `json:"version"`
}

// wireTemplateConfig captures the template_config fields the SDK is expected to
// serialize. classification_choices is required on write, so tests assert the
// SDK sends the caller's map rather than a nil map (which encodes as null and
// the API rejects).
type wireTemplateConfig struct {
	ClassificationChoices map[string]float64 `json:"classification_choices"`
}

// wireDeleteVersions mirrors the JSON shape of the DeleteVersions request body.
type wireDeleteVersions struct {
	VersionIds []string `json:"version_ids"`
}

// wireCreateVersion mirrors the JSON shape of the CreateVersion request body.
type wireCreateVersion struct {
	CommitMessage string `json:"commit_message"`
	RemoteConfig  struct {
		IntegrationId string `json:"integration_id"`
	} `json:"remote_config"`
}

func TestEvaluators(t *testing.T) {
	updateName := "updated-eval"

	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
		check   func(t *testing.T, got any, err error)
	}{
		{
			name: "List",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluators":[{"id":"ev-1","name":"a"}],"pagination":{"has_more":false}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.List(ctx, evaluators.ListRequest{})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				resp := got.(*evaluators.ListEvaluators)
				if len(resp.Evaluators) != 1 || resp.Evaluators[0].Id != "ev-1" {
					t.Errorf("unexpected list: %+v", resp.Evaluators)
				}
			},
		},
		{
			name: "List_Filters",
			handler: func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if got, want := q.Get("space_id"), testID("sp-1"); got != want {
					t.Errorf("space_id query: want %q, got %q", want, got)
				}
				if got := q.Get("name"); got != "score" {
					t.Errorf("name query: want score, got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluators":[],"pagination":{"has_more":false}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.List(ctx, evaluators.ListRequest{Space: testID("sp-1"), Name: "score"})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "ListTemplates",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/evaluator-templates" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluator_templates":[{"column_name":"hallucination","display_name":"Hallucination","template":"{input}","rails":["hallucinated","factual"],"classification_choices":{"hallucinated":1,"factual":0},"direction":"MINIMIZE","data_granularity":null},{"column_name":"session_frustration","display_name":"Session Frustration","template":"{session}","rails":["frustrated","ok"],"classification_choices":{"frustrated":1,"ok":0},"direction":"MAXIMIZE","data_granularity":"SESSION"}]}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.ListTemplates(ctx)
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				resp := got.(*evaluators.ListEvaluatorTemplates)
				if len(resp.EvaluatorTemplates) != 2 {
					t.Fatalf("unexpected templates: %+v", resp.EvaluatorTemplates)
				}
				session := evaluators.DataGranularity("SESSION")
				want := []evaluators.EvaluatorTemplate{
					{
						ColumnName:            "hallucination",
						DisplayName:           "Hallucination",
						Template:              "{input}",
						Rails:                 []string{"hallucinated", "factual"},
						ClassificationChoices: map[string]float32{"hallucinated": 1, "factual": 0},
						Direction:             evaluators.OptimizationDirection("MINIMIZE"),
						DataGranularity:       nil,
					},
					{
						ColumnName:            "session_frustration",
						DisplayName:           "Session Frustration",
						Template:              "{session}",
						Rails:                 []string{"frustrated", "ok"},
						ClassificationChoices: map[string]float32{"frustrated": 1, "ok": 0},
						Direction:             evaluators.OptimizationDirection("MAXIMIZE"),
						DataGranularity:       &session,
					},
				}
				if !reflect.DeepEqual(resp.EvaluatorTemplates, want) {
					t.Errorf("unexpected templates:\n got: %+v\nwant: %+v", resp.EvaluatorTemplates, want)
				}
			},
		},
		{
			name: "ListTemplates_Error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"status":403,"title":"Forbidden"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.ListTemplates(ctx)
			},
			check: func(t *testing.T, got any, err error) {
				if err == nil {
					t.Fatal("expected error")
				}
			},
		},
		{
			name: "Get",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ev-1","name":"my-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Get(ctx, evaluators.GetRequest{Evaluator: testID("ev-1")})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-1" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name: "Get_WithVersionID",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("version_id"); got != "ver-7" {
					t.Errorf("version_id query: want ver-7, got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ev-1"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Get(ctx, evaluators.GetRequest{Evaluator: testID("ev-1"), VersionID: "ver-7"})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Create_Template",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "TEMPLATE" {
					t.Errorf("body type: want template, got %q", body.Type)
				}
				wantChoices := map[string]float64{"good": 1, "bad": 0}
				if got := body.Version.TemplateConfig.ClassificationChoices; !reflect.DeepEqual(got, wantChoices) {
					t.Errorf("classification_choices: want %v, got %v", wantChoices, got)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-2","name":"new-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "new-eval",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Template: &evaluators.TemplateConfigInput{
							Name:                  "score",
							Template:              "{{input}}",
							ClassificationChoices: &map[string]float32{"good": 1, "bad": 0},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-2" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name: "Create_CodeManaged",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "CODE" {
					t.Errorf("body type: want code, got %q", body.Type)
				}
				if body.Version.CodeConfig.Type != "MANAGED" {
					t.Errorf("code_config type: want managed, got %q", body.Version.CodeConfig.Type)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-3","name":"code-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "code-eval",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Code: &evaluators.CodeConfig{
							Managed: &evaluators.ManagedCodeConfig{
								Name:             "hallucination",
								ManagedEvaluator: "hallucination",
								Variables:        []string{"input"},
							},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "Create_CodeCustom",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "CODE" {
					t.Errorf("body type: want code, got %q", body.Type)
				}
				if body.Version.CodeConfig.Type != "CUSTOM" {
					t.Errorf("code_config type: want custom, got %q", body.Version.CodeConfig.Type)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-4","name":"custom-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "custom-eval",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Code: &evaluators.CodeConfig{
							Custom: &evaluators.CustomCodeConfig{
								Name:      "my-custom",
								Code:      "class Eval:\n    def evaluate(self, **kwargs):\n        return 1",
								Variables: []string{"input"},
							},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-4" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name:    "Create_NoConfig",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{Space: testID("sp-1"), Name: "x"})
			},
			check: func(t *testing.T, got any, err error) {
				if err == nil {
					t.Fatal("expected error for missing version config")
				}
			},
		},
		{
			name: "Create_Remote",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "REMOTE" {
					t.Errorf("body type: want REMOTE, got %q", body.Type)
				}
				if body.Version.RemoteConfig.IntegrationId != "integ-1" {
					t.Errorf("remote_config.integration_id: want integ-1, got %q", body.Version.RemoteConfig.IntegrationId)
				}
				if body.Version.CommitMessage != "initial" {
					t.Errorf("commit_message: want initial, got %q", body.Version.CommitMessage)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-5","name":"remote-eval","type":"REMOTE","version":{"id":"ver-r1","type":"REMOTE","remote_config":{"integration_id":"integ-1"}}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "remote-eval",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Remote:        &evaluators.RemoteConfigInput{IntegrationId: "integ-1"},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-5" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name:    "Create_TemplateAndCode",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "x",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Template:      &evaluators.TemplateConfigInput{Name: "score", Template: "{{input}}"},
						Code: &evaluators.CodeConfig{
							Managed: &evaluators.ManagedCodeConfig{
								Name:             "hallucination",
								ManagedEvaluator: "hallucination",
								Variables:        []string{"input"},
							},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if !errors.Is(err, evaluators.ErrConflictingVersionConfig) {
					t.Fatalf("want ErrConflictingVersionConfig, got %v", err)
				}
			},
		},
		{
			name:    "Create_TemplateAndRemote",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "x",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Template:      &evaluators.TemplateConfigInput{Name: "score", Template: "{{input}}"},
						Remote:        &evaluators.RemoteConfigInput{IntegrationId: "integ-1"},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if !errors.Is(err, evaluators.ErrConflictingVersionConfig) {
					t.Fatalf("want ErrConflictingVersionConfig, got %v", err)
				}
			},
		},
		{
			name:    "Create_ManagedAndCustom",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "x",
					Version: evaluators.VersionConfig{
						CommitMessage: "initial",
						Code: &evaluators.CodeConfig{
							Managed: &evaluators.ManagedCodeConfig{
								Name:             "hallucination",
								ManagedEvaluator: "hallucination",
								Variables:        []string{"input"},
							},
							Custom: &evaluators.CustomCodeConfig{
								Name:      "my-custom",
								Code:      "class Eval:\n    def evaluate(self, **kwargs):\n        return 1",
								Variables: []string{"input"},
							},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if !errors.Is(err, evaluators.ErrConflictingCodeConfig) {
					t.Fatalf("want ErrConflictingCodeConfig, got %v", err)
				}
			},
		},
		{
			name: "Update",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if got := string(body["name"]); got != `"updated-eval"` {
					t.Errorf("name: want updated-eval, got %q", got)
				}
				if _, ok := body["description"]; ok {
					t.Errorf("description should be omitted when nil, got %q", body["description"])
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ev-1","name":"updated-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Update(ctx, evaluators.UpdateRequest{Evaluator: testID("ev-1"), Name: &updateName})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.Evaluator); ev.Name != updateName {
					t.Errorf("unexpected name: %s", ev.Name)
				}
			},
		},
		{
			name: "Update_ClearDescription",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if got, ok := body["description"]; !ok || string(got) != "null" {
					t.Errorf("description: want JSON null, got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ev-1"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				empty := ""
				return c.Evaluators.Update(ctx, evaluators.UpdateRequest{Evaluator: testID("ev-1"), Description: &empty})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:    "Update_NoFields",
			handler: func(w http.ResponseWriter, r *http.Request) { t.Error("server should not be called") },
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.Update(ctx, evaluators.UpdateRequest{Evaluator: testID("ev-1")})
			},
			check: func(t *testing.T, got any, err error) {
				if !errors.Is(err, evaluators.ErrNoUpdateFields) {
					t.Fatalf("want ErrNoUpdateFields, got %v", err)
				}
			},
		},
		{
			name: "Delete",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Evaluators.Delete(ctx, evaluators.DeleteRequest{Evaluator: testID("ev-1")})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "ListVersions",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluator_versions":[{"id":"ver-1","type":"TEMPLATE"}],"pagination":{"has_more":false}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.ListVersions(ctx, evaluators.ListVersionsRequest{Evaluator: testID("ev-1")})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if resp := got.(*evaluators.ListEvaluatorVersions); len(resp.EvaluatorVersions) != 1 {
					t.Errorf("expected 1 version, got %d", len(resp.EvaluatorVersions))
				}
			},
		},
		{
			name: "CreateVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					TemplateConfig wireTemplateConfig `json:"template_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				wantChoices := map[string]float64{"good": 1, "bad": 0}
				if got := body.TemplateConfig.ClassificationChoices; !reflect.DeepEqual(got, wantChoices) {
					t.Errorf("classification_choices: want %v, got %v", wantChoices, got)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ver-2","evaluator_id":"ev-1","type":"TEMPLATE"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateVersion(ctx, evaluators.CreateVersionRequest{
					Evaluator: testID("ev-1"),
					Version: evaluators.VersionConfig{
						CommitMessage: "v2",
						Template: &evaluators.TemplateConfigInput{
							Name:                  "score",
							Template:              "{{input}}",
							ClassificationChoices: &map[string]float32{"good": 1, "bad": 0},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				ver := got.(*evaluators.EvaluatorVersion)
				decoded, err := ver.ValueByDiscriminator()
				if err != nil {
					t.Fatalf("decode version: %v", err)
				}
				tmpl, ok := decoded.(evaluators.EvaluatorVersionTemplate)
				if !ok {
					t.Fatal("expected template variant")
				}
				if tmpl.Id != "ver-2" {
					t.Errorf("unexpected version id: %s", tmpl.Id)
				}
			},
		},
		{
			name: "CreateVersion_Remote",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireCreateVersion
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.RemoteConfig.IntegrationId != "integ-2" {
					t.Errorf("remote_config.integration_id: want integ-2, got %q", body.RemoteConfig.IntegrationId)
				}
				if body.CommitMessage != "remote-v2" {
					t.Errorf("commit_message: want remote-v2, got %q", body.CommitMessage)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ver-r2","evaluator_id":"ev-5","type":"REMOTE","remote_config":{"integration_id":"integ-2"}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateVersion(ctx, evaluators.CreateVersionRequest{
					Evaluator: testID("ev-5"),
					Version: evaluators.VersionConfig{
						CommitMessage: "remote-v2",
						Remote:        &evaluators.RemoteConfigInput{IntegrationId: "integ-2"},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				ver := got.(*evaluators.EvaluatorVersion)
				decoded, err := ver.ValueByDiscriminator()
				if err != nil {
					t.Fatalf("decode version: %v", err)
				}
				remote, ok := decoded.(evaluators.EvaluatorVersionRemote)
				if !ok {
					t.Fatalf("expected remote variant, got %T", decoded)
				}
				if remote.Id != "ver-r2" {
					t.Errorf("unexpected version id: %s", remote.Id)
				}
				if remote.RemoteConfig.IntegrationId == nil || *remote.RemoteConfig.IntegrationId != "integ-2" {
					t.Errorf("remote_config.integration_id: want integ-2, got %v", remote.RemoteConfig.IntegrationId)
				}
			},
		},
		{
			name: "GetVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ver-1","evaluator_id":"ev-1","type":"TEMPLATE"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.GetVersion(ctx, evaluators.GetVersionRequest{VersionID: "ver-1"})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				ver := got.(*evaluators.EvaluatorVersion)
				decoded, err := ver.ValueByDiscriminator()
				if err != nil {
					t.Fatalf("decode version: %v", err)
				}
				tmpl, ok := decoded.(evaluators.EvaluatorVersionTemplate)
				if !ok {
					t.Fatal("expected template variant")
				}
				if tmpl.Id != "ver-1" || tmpl.EvaluatorId != "ev-1" {
					t.Errorf("unexpected version: id=%s evaluator_id=%s", tmpl.Id, tmpl.EvaluatorId)
				}
			},
		},
		{
			name: "CreateTemplateEvaluator",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "TEMPLATE" {
					t.Errorf("body type: want TEMPLATE, got %q", body.Type)
				}
				if body.Version.CommitMessage != "tmpl-v1" {
					t.Errorf("commit_message: want tmpl-v1, got %q", body.Version.CommitMessage)
				}
				wantChoices := map[string]float64{"good": 1, "bad": 0}
				if got := body.Version.TemplateConfig.ClassificationChoices; !reflect.DeepEqual(got, wantChoices) {
					t.Errorf("classification_choices: want %v, got %v", wantChoices, got)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-10","name":"tmpl-eval"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateTemplateEvaluator(ctx, evaluators.CreateTemplateEvaluatorRequest{
					Space:         testID("sp-1"),
					Name:          "tmpl-eval",
					CommitMessage: "tmpl-v1",
					Config: evaluators.TemplateConfigInput{
						Name:                  "score",
						Template:              "{{input}}",
						ClassificationChoices: &map[string]float32{"good": 1, "bad": 0},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-10" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name: "CreateCodeEvaluator",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "CODE" {
					t.Errorf("body type: want CODE, got %q", body.Type)
				}
				if body.Version.CodeConfig.Type != "MANAGED" {
					t.Errorf("code_config type: want MANAGED, got %q", body.Version.CodeConfig.Type)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-11","name":"code-eval-2"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateCodeEvaluator(ctx, evaluators.CreateCodeEvaluatorRequest{
					Space:         testID("sp-1"),
					Name:          "code-eval-2",
					CommitMessage: "code-v1",
					Config: evaluators.CodeConfig{
						Managed: &evaluators.ManagedCodeConfig{
							Name:             "hallucination",
							ManagedEvaluator: "hallucination",
							Variables:        []string{"input"},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-11" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name: "CreateRemoteEvaluator",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireEvaluatorCreate
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "REMOTE" {
					t.Errorf("body type: want REMOTE, got %q", body.Type)
				}
				if body.Version.RemoteConfig.IntegrationId != "integ-9" {
					t.Errorf("remote_config.integration_id: want integ-9, got %q", body.Version.RemoteConfig.IntegrationId)
				}
				if body.Version.CommitMessage != "remote-v1" {
					t.Errorf("commit_message: want remote-v1, got %q", body.Version.CommitMessage)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-12","name":"remote-eval-2","type":"REMOTE","version":{"id":"ver-r9","type":"REMOTE","remote_config":{"integration_id":"integ-9"}}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateRemoteEvaluator(ctx, evaluators.CreateRemoteEvaluatorRequest{
					Space:         testID("sp-1"),
					Name:          "remote-eval-2",
					CommitMessage: "remote-v1",
					IntegrationID: "integ-9",
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ev := got.(*evaluators.EvaluatorWithVersion); ev.Id != "ev-12" {
					t.Errorf("unexpected id: %s", ev.Id)
				}
			},
		},
		{
			name: "CreateTemplateVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					CommitMessage  string             `json:"commit_message"`
					TemplateConfig wireTemplateConfig `json:"template_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.CommitMessage != "tmpl-v2" {
					t.Errorf("commit_message: want tmpl-v2, got %q", body.CommitMessage)
				}
				wantChoices := map[string]float64{"pass": 1, "fail": 0}
				if got := body.TemplateConfig.ClassificationChoices; !reflect.DeepEqual(got, wantChoices) {
					t.Errorf("classification_choices: want %v, got %v", wantChoices, got)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ver-t2","evaluator_id":"ev-1","type":"TEMPLATE"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateTemplateVersion(ctx, evaluators.CreateTemplateVersionRequest{
					Evaluator:     testID("ev-1"),
					CommitMessage: "tmpl-v2",
					Config: evaluators.TemplateConfigInput{
						Name:                  "score",
						Template:              "{{input}} v2",
						ClassificationChoices: &map[string]float32{"pass": 1, "fail": 0},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ver := got.(*evaluators.EvaluatorVersion); ver == nil {
					t.Fatal("expected non-nil version")
				}
			},
		},
		{
			name: "CreateCodeVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					CommitMessage string `json:"commit_message"`
					CodeConfig    struct {
						Type string `json:"type"`
					} `json:"code_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.CommitMessage != "code-v2" {
					t.Errorf("commit_message: want code-v2, got %q", body.CommitMessage)
				}
				if body.CodeConfig.Type != "CUSTOM" {
					t.Errorf("code_config type: want CUSTOM, got %q", body.CodeConfig.Type)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ver-c2","evaluator_id":"ev-3","type":"CODE"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateCodeVersion(ctx, evaluators.CreateCodeVersionRequest{
					Evaluator:     testID("ev-3"),
					CommitMessage: "code-v2",
					Config: evaluators.CodeConfig{
						Custom: &evaluators.CustomCodeConfig{
							Name:      "my-custom",
							Code:      "class Eval:\n    def evaluate(self, **kwargs):\n        return 1",
							Variables: []string{"input"},
						},
					},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if ver := got.(*evaluators.EvaluatorVersion); ver == nil {
					t.Fatal("expected non-nil version")
				}
			},
		},
		{
			name: "CreateRemoteVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireCreateVersion
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.RemoteConfig.IntegrationId != "integ-10" {
					t.Errorf("remote_config.integration_id: want integ-10, got %q", body.RemoteConfig.IntegrationId)
				}
				if body.CommitMessage != "remote-v3" {
					t.Errorf("commit_message: want remote-v3, got %q", body.CommitMessage)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ver-r3","evaluator_id":"ev-12","type":"REMOTE","remote_config":{"integration_id":"integ-10"}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateRemoteVersion(ctx, evaluators.CreateRemoteVersionRequest{
					Evaluator:     testID("ev-12"),
					CommitMessage: "remote-v3",
					IntegrationID: "integ-10",
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				ver := got.(*evaluators.EvaluatorVersion)
				decoded, err := ver.ValueByDiscriminator()
				if err != nil {
					t.Fatalf("decode version: %v", err)
				}
				remote, ok := decoded.(evaluators.EvaluatorVersionRemote)
				if !ok {
					t.Fatalf("expected remote variant, got %T", decoded)
				}
				if remote.RemoteConfig.IntegrationId == nil || *remote.RemoteConfig.IntegrationId != "integ-10" {
					t.Errorf("remote_config.integration_id: want integ-10, got %v", remote.RemoteConfig.IntegrationId)
				}
			},
		},
		{
			name: "DeleteVersions",
			handler: func(w http.ResponseWriter, r *http.Request) {
				evID := testID("ev-1")
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE, got %s", r.Method)
				}
				if r.URL.Path != "/v2/evaluators/"+evID+"/versions" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				var body wireDeleteVersions
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if len(body.VersionIds) != 2 || body.VersionIds[0] != "ver-1" || body.VersionIds[1] != "ver-2" {
					t.Errorf("unexpected version_ids: %v", body.VersionIds)
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(evaluators.DeleteEvaluatorVersions{
					Completed:            true,
					DeletedVersionIds:    []string{"ver-1", "ver-2"},
					NotDeletedVersionIds: []string{},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.DeleteVersions(ctx, evaluators.DeleteVersionsRequest{
					Evaluator:  testID("ev-1"),
					VersionIDs: []string{"ver-1", "ver-2"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*evaluators.DeleteEvaluatorVersions)
				if !resp.Completed {
					t.Errorf("expected Completed=true on full success, got false")
				}
				if len(resp.DeletedVersionIds) != 2 {
					t.Errorf("expected 2 deleted ids, got %v", resp.DeletedVersionIds)
				}
				if len(resp.NotDeletedVersionIds) != 0 {
					t.Errorf("expected empty NotDeletedVersionIds, got %v", resp.NotDeletedVersionIds)
				}
			},
		},
		{
			name: "DeleteVersions_Partial",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(evaluators.DeleteEvaluatorVersions{
					Completed:            true,
					DeletedVersionIds:    []string{"ver-1"},
					NotDeletedVersionIds: []string{"ver-2"},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.DeleteVersions(ctx, evaluators.DeleteVersionsRequest{
					Evaluator:  testID("ev-1"),
					VersionIDs: []string{"ver-1", "ver-2"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				resp := got.(*evaluators.DeleteEvaluatorVersions)
				if !resp.Completed {
					t.Errorf("expected Completed=true, got false")
				}
				if len(resp.NotDeletedVersionIds) != 1 || resp.NotDeletedVersionIds[0] != "ver-2" {
					t.Errorf("unexpected NotDeletedVersionIds: %v", resp.NotDeletedVersionIds)
				}
			},
		},
		{
			name: "DeleteVersions_ServerError",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"title":"invalid version"}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.DeleteVersions(ctx, evaluators.DeleteVersionsRequest{
					Evaluator:  testID("ev-1"),
					VersionIDs: []string{"ver-1"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				var bre *arize.BadRequestError
				if !errors.As(err, &bre) {
					t.Fatalf("expected *BadRequestError, got %T: %v", err, err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.handler)
			got, err := tt.invoke(context.Background(), client)
			tt.check(t, got, err)
		})
	}
}

const decisionJudgeVersionJSON = `{"id":"ver-dj1","evaluator_id":"ev-dj","type":"DECISION_JUDGE","decision_judge_config":{"ai_integration_id":"int-1","model_name":"gpt-6-luna","state_template":"{input}","data_granularity":"SPAN","questions":[{"name":"resolved","type":"BOOLEAN","instructions":"Resolved?","threshold":0.7},{"name":"tone","type":"CHOICE","instructions":"Tone?","criteria":{"options":{"friendly":"Warm","rude":"Dismissive"}}},{"name":"helpfulness","type":"SCORE","instructions":"Helpful?","criteria":{"levels":["Low","High"]},"direction":"MAXIMIZE"}]}}`

func decisionJudgeConfig() evaluators.DecisionJudgeConfigInput {
	trueMeans := "Resolved"
	threshold := 0.7
	maximize := evaluators.OptimizationDirection("MAXIMIZE")
	return evaluators.DecisionJudgeConfigInput{
		AIIntegrationID: "int-1",
		ModelName:       "gpt-6-luna",
		StateTemplate:   "{input}",
		Questions: []evaluators.DecisionJudgeQuestionInput{
			{Boolean: &evaluators.DecisionJudgeBooleanQuestionInput{
				Name:         "resolved",
				Instructions: "Resolved?",
				Criteria:     &evaluators.DecisionJudgeBooleanCriteriaInput{TrueMeans: &trueMeans},
				Threshold:    &threshold,
			}},
			{Choice: &evaluators.DecisionJudgeChoiceQuestionInput{
				Name:         "tone",
				Instructions: "Tone?",
				Criteria: evaluators.DecisionJudgeChoiceCriteriaInput{
					Options: map[string]string{"friendly": "Warm", "rude": "Dismissive"},
				},
			}},
			{Score: &evaluators.DecisionJudgeScoreQuestionInput{
				Name:         "helpfulness",
				Instructions: "Helpful?",
				Criteria:     evaluators.DecisionJudgeScoreCriteriaInput{Levels: []string{"Low", "High"}},
				Direction:    &maximize,
			}},
		},
	}
}

// wireDecisionJudgeConfig mirrors the decision_judge_config wire shape.
type wireDecisionJudgeConfig struct {
	AiIntegrationId string           `json:"ai_integration_id"`
	ModelName       string           `json:"model_name"`
	StateTemplate   string           `json:"state_template"`
	Questions       []map[string]any `json:"questions"`
	DataGranularity *string          `json:"data_granularity"`
}

func checkDecisionJudgeWire(t *testing.T, cfg wireDecisionJudgeConfig) {
	t.Helper()
	if cfg.AiIntegrationId != "int-1" || cfg.ModelName != "gpt-6-luna" || cfg.StateTemplate != "{input}" {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if cfg.DataGranularity != nil {
		t.Errorf("data_granularity must not be sent, got %q", *cfg.DataGranularity)
	}
	want := []map[string]any{
		{"name": "resolved", "type": "BOOLEAN", "instructions": "Resolved?", "criteria": map[string]any{"true_means": "Resolved"}, "threshold": 0.7},
		{"name": "tone", "type": "CHOICE", "instructions": "Tone?", "criteria": map[string]any{"options": map[string]any{"friendly": "Warm", "rude": "Dismissive"}}},
		{"name": "helpfulness", "type": "SCORE", "instructions": "Helpful?", "criteria": map[string]any{"levels": []any{"Low", "High"}}, "direction": "MAXIMIZE"},
	}
	if !reflect.DeepEqual(cfg.Questions, want) {
		t.Errorf("questions:\n got %#v\nwant %#v", cfg.Questions, want)
	}
}

func checkDecisionJudgeVersion(t *testing.T, ver *evaluators.EvaluatorVersion) {
	t.Helper()
	decoded, err := ver.ValueByDiscriminator()
	if err != nil {
		t.Fatalf("decode version: %v", err)
	}
	dj, ok := decoded.(evaluators.EvaluatorVersionDecisionJudge)
	if !ok {
		t.Fatalf("expected Decision Judge variant, got %T", decoded)
	}
	questions := dj.DecisionJudgeConfig.Questions
	if len(questions) != 3 {
		t.Fatalf("want 3 questions, got %d", len(questions))
	}
	b, err := questions[0].AsDecisionJudgeBooleanQuestion()
	if err != nil {
		t.Fatalf("decode boolean question: %v", err)
	}
	if b.Threshold == nil || *b.Threshold != 0.7 {
		t.Errorf("threshold: got %v, want 0.7", b.Threshold)
	}
	q, err := questions[2].ValueByDiscriminator()
	if err != nil {
		t.Fatalf("decode question: %v", err)
	}
	score, ok := q.(evaluators.DecisionJudgeScoreQuestion)
	if !ok {
		t.Fatalf("expected score question, got %T", q)
	}
	if !reflect.DeepEqual(score.Criteria.Levels, []string{"Low", "High"}) {
		t.Errorf("levels: got %v", score.Criteria.Levels)
	}
}

func TestDecisionJudgeEvaluators(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
		check   func(t *testing.T, got any, err error)
	}{
		{
			name: "List_TypeFilter",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != "DECISION_JUDGE" {
					t.Errorf("type query: want DECISION_JUDGE, got %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluators":[],"pagination":{"has_more":false}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.List(ctx, evaluators.ListRequest{Type: evaluators.EvaluatorTypeDecisionJudge})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "List_NoTypeByDefault",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("type") {
					t.Errorf("type query must be absent, got %q", r.URL.Query().Get("type"))
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"evaluators":[],"pagination":{"has_more":false}}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.List(ctx, evaluators.ListRequest{})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "CreateDecisionJudgeEvaluator",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Type        string `json:"type"`
					Description string `json:"description"`
					Version     struct {
						CommitMessage       string                  `json:"commit_message"`
						DecisionJudgeConfig wireDecisionJudgeConfig `json:"decision_judge_config"`
					} `json:"version"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "DECISION_JUDGE" {
					t.Errorf("type: want DECISION_JUDGE, got %q", body.Type)
				}
				if body.Description != "Checks replies" || body.Version.CommitMessage != "v1" {
					t.Errorf("unexpected envelope: %+v", body)
				}
				checkDecisionJudgeWire(t, body.Version.DecisionJudgeConfig)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-dj","name":"support reply","type":"DECISION_JUDGE","version":` + decisionJudgeVersionJSON + `}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateDecisionJudgeEvaluator(ctx, evaluators.CreateDecisionJudgeEvaluatorRequest{
					Space:         testID("sp-1"),
					Name:          "support reply",
					Description:   "Checks replies",
					CommitMessage: "v1",
					Config:        decisionJudgeConfig(),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				ev := got.(*evaluators.EvaluatorWithVersion)
				if ev.Type != evaluators.EvaluatorTypeDecisionJudge {
					t.Errorf("type: got %q", ev.Type)
				}
				checkDecisionJudgeVersion(t, &ev.Version)
			},
		},
		{
			name: "Create_DecisionJudgeVersionConfig",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Type string `json:"type"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.Type != "DECISION_JUDGE" {
					t.Errorf("type: want DECISION_JUDGE, got %q", body.Type)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"ev-dj","name":"support reply","type":"DECISION_JUDGE","version":` + decisionJudgeVersionJSON + `}`))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				cfg := decisionJudgeConfig()
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space:   testID("sp-1"),
					Name:    "support reply",
					Version: evaluators.VersionConfig{CommitMessage: "v1", DecisionJudge: &cfg},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "Create_DecisionJudgeConflictsWithRemote",
			handler: func(w http.ResponseWriter, r *http.Request) {
				t.Error("server must not be called")
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				cfg := decisionJudgeConfig()
				return c.Evaluators.Create(ctx, evaluators.CreateRequest{
					Space: testID("sp-1"),
					Name:  "x",
					Version: evaluators.VersionConfig{
						CommitMessage: "v1",
						DecisionJudge: &cfg,
						Remote:        &evaluators.RemoteConfigInput{IntegrationId: "i"},
					},
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, evaluators.ErrConflictingVersionConfig) {
					t.Fatalf("want ErrConflictingVersionConfig, got %v", err)
				}
			},
		},
		{
			name: "CreateDecisionJudgeEvaluator_EmptyQuestion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				t.Error("server must not be called")
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				cfg := decisionJudgeConfig()
				cfg.Questions = append(cfg.Questions, evaluators.DecisionJudgeQuestionInput{})
				return c.Evaluators.CreateDecisionJudgeEvaluator(ctx, evaluators.CreateDecisionJudgeEvaluatorRequest{
					Space: testID("sp-1"), Name: "x", CommitMessage: "v1", Config: cfg,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, evaluators.ErrInvalidDecisionJudgeQuestion) {
					t.Fatalf("want ErrInvalidDecisionJudgeQuestion, got %v", err)
				}
			},
		},
		{
			name: "CreateDecisionJudgeVersion_TwoVariantsInOneQuestion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				t.Error("server must not be called")
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				cfg := decisionJudgeConfig()
				cfg.Questions[0].Score = cfg.Questions[2].Score
				return c.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
					Evaluator: testID("ev-dj"), CommitMessage: "v2", Config: cfg,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if !errors.Is(err, evaluators.ErrInvalidDecisionJudgeQuestion) {
					t.Fatalf("want ErrInvalidDecisionJudgeQuestion, got %v", err)
				}
			},
		},
		{
			name: "CreateDecisionJudgeVersion",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					CommitMessage       string                  `json:"commit_message"`
					DecisionJudgeConfig wireDecisionJudgeConfig `json:"decision_judge_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.CommitMessage != "v2" {
					t.Errorf("commit_message: want v2, got %q", body.CommitMessage)
				}
				checkDecisionJudgeWire(t, body.DecisionJudgeConfig)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(decisionJudgeVersionJSON))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
					Evaluator:     testID("ev-dj"),
					CommitMessage: "v2",
					Config:        decisionJudgeConfig(),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				checkDecisionJudgeVersion(t, got.(*evaluators.EvaluatorVersion))
			},
		},
		{
			name: "CreateDecisionJudgeVersion_ResolvesNameAmongDecisionJudge",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					if got := r.URL.Query().Get("type"); got != "DECISION_JUDGE" {
						t.Errorf("lookup type: want DECISION_JUDGE, got %q", got)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"evaluators":[{"id":"` + testID("ev-dj") + `","name":"support reply"}],"pagination":{"has_more":false}}`))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(decisionJudgeVersionJSON))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
					Evaluator:     "support reply",
					Space:         testID("sp-1"),
					CommitMessage: "v2",
					Config:        decisionJudgeConfig(),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "CreateDecisionJudgeVersion_RoundTripKeepsThreshold",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet {
					_, _ = w.Write([]byte(decisionJudgeVersionJSON))
					return
				}
				var body struct {
					DecisionJudgeConfig wireDecisionJudgeConfig `json:"decision_judge_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if got := body.DecisionJudgeConfig.Questions[0]["threshold"]; got != 0.7 {
					t.Errorf("threshold: got %v, want 0.7", got)
				}
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(decisionJudgeVersionJSON))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				read, err := c.Evaluators.GetVersion(ctx, evaluators.GetVersionRequest{VersionID: "ver-dj1"})
				if err != nil {
					return nil, err
				}
				v, err := read.AsEvaluatorVersionDecisionJudge()
				if err != nil {
					return nil, err
				}
				cfg, err := evaluators.DecisionJudgeConfigToInput(v.DecisionJudgeConfig)
				if err != nil {
					return nil, err
				}
				return c.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
					Evaluator:     testID("ev-dj"),
					CommitMessage: "v2",
					Config:        cfg,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "GetVersion_DecisionJudge",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(decisionJudgeVersionJSON))
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Evaluators.GetVersion(ctx, evaluators.GetVersionRequest{VersionID: "ver-dj1"})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatal(err)
				}
				checkDecisionJudgeVersion(t, got.(*evaluators.EvaluatorVersion))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, tt.handler)
			got, err := tt.invoke(context.Background(), client)
			tt.check(t, got, err)
		})
	}
}

func TestDecisionJudgeConfigToInput(t *testing.T) {
	const read = `{
		"ai_integration_id": "TGxtSW50ZWdyYXRpb246Nzpp",
		"model_name": "gpt-6-luna",
		"state_template": "User asked: {input}",
		"data_granularity": "SPAN",
		"questions": [
			{"type": "BOOLEAN", "name": "leaks pii", "instructions": "Any PII?", "criteria": {"true_means": "PII", "false_means": "No PII"}, "threshold": 0.8},
			{"type": "BOOLEAN", "name": "on topic", "instructions": "On topic?"},
			{"type": "CHOICE", "name": "tone", "instructions": "Tone?", "criteria": {"options": {"calm": "Calm", "rude": "Rude"}}},
			{"type": "SCORE", "name": "helpfulness", "instructions": "Helpful?", "criteria": {"levels": ["Low", "High"]}, "direction": "MINIMIZE"}
		]
	}`
	var cfg evaluators.DecisionJudgeConfig
	if err := json.Unmarshal([]byte(read), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	in, err := evaluators.DecisionJudgeConfigToInput(cfg)
	if err != nil {
		t.Fatalf("DecisionJudgeConfigToInput: %v", err)
	}

	if in.AIIntegrationID != cfg.AiIntegrationId || in.ModelName != "gpt-6-luna" || in.StateTemplate != "User asked: {input}" {
		t.Fatalf("config fields not copied: %+v", in)
	}
	if len(in.Questions) != 4 {
		t.Fatalf("got %d questions, want 4", len(in.Questions))
	}
	b := in.Questions[0].Boolean
	if b == nil || b.Name != "leaks pii" || b.Criteria == nil || *b.Criteria.TrueMeans != "PII" || *b.Criteria.FalseMeans != "No PII" || b.Threshold == nil || *b.Threshold != 0.8 {
		t.Fatalf("boolean question: %+v", in.Questions[0])
	}
	if b := in.Questions[1].Boolean; b == nil || b.Criteria != nil || b.Threshold != nil {
		t.Fatalf("boolean question without criteria: %+v", in.Questions[1])
	}
	c := in.Questions[2].Choice
	if c == nil || !reflect.DeepEqual(c.Criteria.Options, map[string]string{"calm": "Calm", "rude": "Rude"}) {
		t.Fatalf("choice question: %+v", in.Questions[2])
	}
	s := in.Questions[3].Score
	if s == nil || !reflect.DeepEqual(s.Criteria.Levels, []string{"Low", "High"}) || s.Direction == nil || string(*s.Direction) != "MINIMIZE" {
		t.Fatalf("score question: %+v", in.Questions[3])
	}

}
