package resolve_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/resolve"
)

// b64 produces the encoded form of "Type:1:" + suffix — the shape of real
// Arize unique identifiers.
func b64(suffix string) string {
	return base64.StdEncoding.EncodeToString([]byte("Resource:1:" + suffix))
}

func TestIsResourceID(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "empty string", in: "", want: false},
		{name: "plain name", in: "my-dataset", want: false},
		{name: "production name", in: "production", want: false},
		{name: "valid base64 id abc", in: b64("abc"), want: true},
		{name: "valid base64 id xyz123", in: b64("xyz123"), want: true},
		{name: "invalid base64", in: "!!!notbase64!!!", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve.IsResourceID(tt.in); got != tt.want {
				t.Errorf("IsResourceID(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestResourceNotFoundError_Format(t *testing.T) {
	e := &resolve.ResourceNotFoundError{
		ResourceType: "dataset",
		Name:         "missing",
		Available:    []string{"a", "b", "c"},
	}
	msg := e.Error()

	tests := []struct {
		name string
		want string
	}{
		{"includes resource type", "dataset"},
		{"includes quoted name", `"missing"`},
		{"includes Available header", "Available"},
		{"includes items", "a, b, c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(msg, tt.want) {
				t.Errorf("Error() %q missing %q", msg, tt.want)
			}
		})
	}
}

func TestResourceNotFoundError_WithHint(t *testing.T) {
	e := &resolve.ResourceNotFoundError{
		ResourceType: "dataset",
		Name:         "missing",
		Hint:         "Provide 'space'.",
	}
	if !strings.Contains(e.Error(), "Provide 'space'.") {
		t.Errorf("hint missing from %q", e.Error())
	}
}

// newTestGen wraps an httptest server in a generated client, returning both.
func newTestGen(t *testing.T, h http.HandlerFunc) *generated.ClientWithResponses {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	gen, err := generated.NewClientWithResponses("http://" + srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("NewClientWithResponses: %v", err)
	}
	return gen
}

func TestFind_NameWithoutSpace_Errors(t *testing.T) {
	tests := []struct {
		name             string
		invoke           func(ctx context.Context, gen *generated.ClientWithResponses) (string, error)
		wantHintContains string
	}{
		{
			name: "FindDatasetID requires space name",
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindDatasetID(ctx, gen, "my-dataset", "")
			},
			wantHintContains: "space",
		},
		{
			name: "FindExperimentID requires space name via dataset",
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindExperimentID(ctx, gen, "exp", "ds-by-name", "")
			},
			wantHintContains: "space",
		},
		{
			name: "FindWebhookID requires organization",
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindWebhookID(ctx, gen, "my-hook", "")
			},
			wantHintContains: "organization",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
				t.Error("server should not be called when space is missing")
				w.WriteHeader(500)
			})
			_, err := tt.invoke(context.Background(), gen)
			var rnfe *resolve.ResourceNotFoundError
			if !errors.As(err, &rnfe) {
				t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
			}
			if !strings.Contains(rnfe.Hint, tt.wantHintContains) {
				t.Errorf("hint should contain %q, got %q", tt.wantHintContains, rnfe.Hint)
			}
		})
	}
}

func TestAmbiguousNameError_Format(t *testing.T) {
	e := &resolve.AmbiguousNameError{
		ResourceType: "space",
		Name:         "shared-space",
		MatchingIDs:  []string{"id1", "id2"},
	}
	msg := e.Error()

	tests := []struct {
		name string
		want string
	}{
		{"includes resource type", "space"},
		{"includes quoted name", `"shared-space"`},
		{"includes disambiguation hint", "ID"},
		{"includes matching IDs", "id1, id2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(msg, tt.want) {
				t.Errorf("Error() %q missing %q", msg, tt.want)
			}
		})
	}
}

func TestFindSpaceID(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) *generated.ClientWithResponses
		input   string
		wantID  string
		wantErr func(t *testing.T, err error)
	}{
		{
			name:  "passes through resource ID",
			input: b64("sp-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				called := false
				gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					called = true
					w.WriteHeader(500)
				})
				t.Cleanup(func() {
					if called {
						t.Error("server should not have been hit when input is an ID")
					}
				})
				return gen
			},
			wantID:  b64("sp-1"),
			wantErr: nil,
		},
		{
			name:  "resolves by name",
			input: "my-space",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				spID := b64("sp-real")
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"spaces":[{"id":"` + spID + `","name":"my-space","created_at":"2026-01-01T00:00:00Z"}],"pagination":{"has_more":false}}`))
				})
			},
			wantID:  b64("sp-real"),
			wantErr: nil,
		},
		{
			name:  "not found returns ResourceNotFoundError",
			input: "missing",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"spaces":[],"pagination":{"has_more":false}}`))
				})
			},
			wantID: "",
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var rnfe *resolve.ResourceNotFoundError
				if !errors.As(err, &rnfe) {
					t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
				}
				if rnfe.Name != "missing" {
					t.Errorf("Name: want missing, got %q", rnfe.Name)
				}
			},
		},
		{
			name:  "ambiguous name returns AmbiguousNameError",
			input: "shared-space",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				id1, id2 := b64("sp-a"), b64("sp-b")
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"spaces":[` +
						`{"id":"` + id1 + `","name":"shared-space","created_at":"2026-01-01T00:00:00Z"},` +
						`{"id":"` + id2 + `","name":"shared-space","created_at":"2026-01-01T00:00:00Z"}` +
						`],"pagination":{"has_more":false}}`))
				})
			},
			wantID: "",
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var ane *resolve.AmbiguousNameError
				if !errors.As(err, &ane) {
					t.Fatalf("want *AmbiguousNameError, got %T: %v", err, err)
				}
				if ane.Name != "shared-space" {
					t.Errorf("Name: want shared-space, got %q", ane.Name)
				}
				if len(ane.MatchingIDs) != 2 {
					t.Errorf("MatchingIDs: want 2, got %d: %v", len(ane.MatchingIDs), ane.MatchingIDs)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := tt.setup(t)
			got, err := resolve.FindSpaceID(context.Background(), gen, tt.input)
			if tt.wantErr != nil {
				tt.wantErr(t, err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantID {
				t.Errorf("want %q, got %q", tt.wantID, got)
			}
		})
	}
}

func TestFindDatasetID(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) *generated.ClientWithResponses
		input   string
		space   string
		wantID  string
		wantErr func(t *testing.T, err error)
	}{
		{
			name:  "passes through resource ID",
			input: b64("ds-1"),
			space: "",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				called := false
				gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					called = true
					w.WriteHeader(500)
				})
				t.Cleanup(func() {
					if called {
						t.Error("server should not have been hit when input is an ID")
					}
				})
				return gen
			},
			wantID:  b64("ds-1"),
			wantErr: nil,
		},
		{
			name:  "resolves by name",
			input: "my-dataset",
			space: "demo",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				dsID := b64("ds-real")
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					if got := r.URL.Query().Get("name"); got != "my-dataset" {
						t.Errorf("name query: want my-dataset, got %q", got)
					}
					if got := r.URL.Query().Get("space_name"); got != "demo" {
						t.Errorf("space_name query: want demo, got %q", got)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"datasets":[{"id":"` + dsID + `","name":"my-dataset","space_id":"sp","created_at":"2026-01-01T00:00:00Z"}],"pagination":{"has_more":false}}`))
				})
			},
			wantID:  b64("ds-real"),
			wantErr: nil,
		},
		{
			name:  "not found returns error with available names",
			input: "missing",
			space: "demo",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"datasets":[{"id":"` + b64("ds-other") + `","name":"other","space_id":"sp","created_at":"2026-01-01T00:00:00Z"}],"pagination":{"has_more":false}}`))
				})
			},
			wantID: "",
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var rnfe *resolve.ResourceNotFoundError
				if !errors.As(err, &rnfe) {
					t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
				}
				if rnfe.Name != "missing" {
					t.Errorf("Name: want missing, got %q", rnfe.Name)
				}
				if len(rnfe.Available) != 1 || rnfe.Available[0] != "other" {
					t.Errorf("Available: want [other], got %v", rnfe.Available)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := tt.setup(t)
			got, err := resolve.FindDatasetID(context.Background(), gen, tt.input, tt.space)
			if tt.wantErr != nil {
				tt.wantErr(t, err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantID {
				t.Errorf("want %q, got %q", tt.wantID, got)
			}
		})
	}
}

func TestFindUserID(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) *generated.ClientWithResponses
		input   string
		wantID  string
		wantErr func(t *testing.T, err error)
	}{
		{
			name:  "passes through resource ID without hitting the server",
			input: b64("usr-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				called := false
				gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					called = true
					w.WriteHeader(500)
				})
				t.Cleanup(func() {
					if called {
						t.Error("server should not have been hit when input is an ID")
					}
				})
				return gen
			},
			wantID: b64("usr-1"),
		},
		{
			name:  "resolves by email (case-insensitive exact match)",
			input: "Alice@Example.com",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				uid := b64("usr-real")
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					if got := r.URL.Query().Get("email"); got != "Alice@Example.com" {
						t.Errorf("email query = %q, want Alice@Example.com", got)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"users":[{"id":"` + uid + `","name":"Alice","email":"alice@example.com","created_at":"2026-01-01T00:00:00Z","status":"ACTIVE","is_developer":true,"role":{"type":"PREDEFINED","name":"MEMBER"}}],"pagination":{"has_more":false}}`))
				})
			},
			wantID: b64("usr-real"),
		},
		{
			name:  "no email match returns ResourceNotFoundError",
			input: "missing@example.com",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"users":[],"pagination":{"has_more":false}}`))
				})
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var rnfe *resolve.ResourceNotFoundError
				if !errors.As(err, &rnfe) {
					t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
				}
				if rnfe.ResourceType != "user" {
					t.Errorf("ResourceType: want user, got %q", rnfe.ResourceType)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := tt.setup(t)
			got, err := resolve.FindUserID(context.Background(), gen, tt.input)
			if tt.wantErr != nil {
				tt.wantErr(t, err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantID {
				t.Errorf("FindUserID = %q, want %q", got, tt.wantID)
			}
		})
	}
}

func TestFindWebhookID(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(t *testing.T) *generated.ClientWithResponses
		input        string
		organization string
		wantID       string
		wantErr      func(t *testing.T, err error)
	}{
		{
			name:  "passes through resource ID",
			input: b64("wh-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					t.Errorf("server should not have been hit when input is an ID: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(500)
				})
			},
			wantID: b64("wh-1"),
		},
		{
			name:         "resolves by name with organization ID",
			input:        "my-hook",
			organization: b64("org-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/v2/webhooks" {
						t.Errorf("path: want /v2/webhooks, got %s", r.URL.Path)
					}
					if got := r.URL.Query().Get("name"); got != "my-hook" {
						t.Errorf("name query: want my-hook, got %q", got)
					}
					if got := r.URL.Query().Get("org_id"); got != b64("org-1") {
						t.Errorf("org_id query: want %q, got %q", b64("org-1"), got)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"webhooks":[{"id":"` + b64("wh-real") + `","name":"my-hook"},{"id":"` + b64("wh-sub") + `","name":"my-hook-2"}],"pagination":{"has_more":false}}`))
				})
			},
			wantID: b64("wh-real"),
		},
		{
			name:         "resolves organization name before listing",
			input:        "my-hook",
			organization: "acme",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					switch r.URL.Path {
					case "/v2/organizations":
						_, _ = w.Write([]byte(`{"organizations":[{"id":"` + b64("org-acme") + `","name":"acme"}],"pagination":{"has_more":false}}`))
					case "/v2/webhooks":
						if got := r.URL.Query().Get("org_id"); got != b64("org-acme") {
							t.Errorf("org_id query: want %q, got %q", b64("org-acme"), got)
						}
						_, _ = w.Write([]byte(`{"webhooks":[{"id":"` + b64("wh-real") + `","name":"my-hook"}],"pagination":{"has_more":false}}`))
					default:
						t.Errorf("unexpected path %s", r.URL.Path)
						w.WriteHeader(500)
					}
				})
			},
			wantID: b64("wh-real"),
		},
		{
			name:         "follows pagination to a later page",
			input:        "my-hook",
			organization: b64("org-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					if r.URL.Query().Get("cursor") == "" {
						_, _ = w.Write([]byte(`{"webhooks":[{"id":"` + b64("wh-a") + `","name":"my-hook-a"}],"pagination":{"has_more":true,"next_cursor":"page2"}}`))
						return
					}
					_, _ = w.Write([]byte(`{"webhooks":[{"id":"` + b64("wh-real") + `","name":"my-hook"}],"pagination":{"has_more":false}}`))
				})
			},
			wantID: b64("wh-real"),
		},
		{
			name:         "not found returns error with available names",
			input:        "missing",
			organization: b64("org-1"),
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"webhooks":[{"id":"` + b64("wh-other") + `","name":"missing-prod"}],"pagination":{"has_more":false}}`))
				})
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var rnfe *resolve.ResourceNotFoundError
				if !errors.As(err, &rnfe) {
					t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
				}
				if rnfe.ResourceType != "webhook" {
					t.Errorf("ResourceType: want webhook, got %q", rnfe.ResourceType)
				}
				if rnfe.Name != "missing" {
					t.Errorf("Name: want missing, got %q", rnfe.Name)
				}
				if len(rnfe.Available) != 1 || rnfe.Available[0] != "missing-prod" {
					t.Errorf("Available: want [missing-prod], got %v", rnfe.Available)
				}
			},
		},
		{
			name:         "unknown organization name surfaces organization not found",
			input:        "my-hook",
			organization: "ghost",
			setup: func(t *testing.T) *generated.ClientWithResponses {
				t.Helper()
				return newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/v2/organizations" {
						t.Errorf("unexpected path %s", r.URL.Path)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"organizations":[],"pagination":{"has_more":false}}`))
				})
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				var rnfe *resolve.ResourceNotFoundError
				if !errors.As(err, &rnfe) {
					t.Fatalf("want *ResourceNotFoundError, got %T: %v", err, err)
				}
				if rnfe.ResourceType != "organization" {
					t.Errorf("ResourceType: want organization, got %q", rnfe.ResourceType)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := tt.setup(t)
			got, err := resolve.FindWebhookID(context.Background(), gen, tt.input, tt.organization)
			if tt.wantErr != nil {
				tt.wantErr(t, err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantID {
				t.Errorf("want %q, got %q", tt.wantID, got)
			}
		})
	}
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func TestFindEvaluatorID_RetriesDecisionJudgeOnMiss(t *testing.T) {
	var types []string
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		typ := r.URL.Query().Get("type")
		types = append(types, typ)
		if typ == "DECISION_JUDGE" {
			writeJSON(w, `{"evaluators":[{"id":"ev-dj","name":"judge"}],"pagination":{"has_more":false}}`)
			return
		}
		writeJSON(w, `{"evaluators":[{"id":"ev-1","name":"other"}],"pagination":{"has_more":false}}`)
	})

	id, err := resolve.FindEvaluatorID(context.Background(), gen, "judge", "my-space")
	if err != nil {
		t.Fatal(err)
	}
	if id != "ev-dj" {
		t.Errorf("id: want ev-dj, got %q", id)
	}
	if want := []string{"", "DECISION_JUDGE"}; !reflect.DeepEqual(types, want) {
		t.Errorf("lookups: want %v, got %v", want, types)
	}
}

func TestFindEvaluatorID_NotFoundListsEachNameOnce(t *testing.T) {
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"evaluators":[{"id":"ev-1","name":"other"}],"pagination":{"has_more":false}}`)
	})

	_, err := resolve.FindEvaluatorID(context.Background(), gen, "missing", "my-space")
	var nf *resolve.ResourceNotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("want resolve.ResourceNotFoundError, got %v", err)
	}
	if !reflect.DeepEqual(nf.Available, []string{"other"}) {
		t.Errorf("available: got %v", nf.Available)
	}
}

func TestFindEvaluatorIDOfType_SingleScopedLookup(t *testing.T) {
	calls := 0
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if got := r.URL.Query().Get("type"); got != "DECISION_JUDGE" {
			t.Errorf("type: want DECISION_JUDGE, got %q", got)
		}
		writeJSON(w, `{"evaluators":[],"pagination":{"has_more":false}}`)
	})

	_, err := resolve.FindEvaluatorIDOfType(context.Background(), gen, "judge", "my-space", generated.EvaluatorTypeDECISIONJUDGE)
	var nf *resolve.ResourceNotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("want resolve.ResourceNotFoundError, got %v", err)
	}
	if calls != 1 {
		t.Errorf("calls: want 1, got %d", calls)
	}
}

func TestFindAIIntegrationID_RetriesDecisionJudgeProvidersOnMiss(t *testing.T) {
	var providers []string
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("provider")
		providers = append(providers, p)
		if p == "PERPLEXITY" {
			writeJSON(w, `{"ai_integrations":[{"id":"ai-pplx","name":"pplx"}],"pagination":{"has_more":false}}`)
			return
		}
		writeJSON(w, `{"ai_integrations":[],"pagination":{"has_more":false}}`)
	})

	id, err := resolve.FindAIIntegrationID(context.Background(), gen, "pplx", "my-space")
	if err != nil {
		t.Fatal(err)
	}
	if id != "ai-pplx" {
		t.Errorf("id: want ai-pplx, got %q", id)
	}
	if want := []string{"", "TYPE_SAFE_AI", "PERPLEXITY"}; !reflect.DeepEqual(providers, want) {
		t.Errorf("lookups: want %v, got %v", want, providers)
	}
}

func TestFindIntegrationID_LLMRetriesDecisionJudgeProvidersOnMiss(t *testing.T) {
	var providers []string
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("provider")
		providers = append(providers, p)
		if p == "CLOUDFLARE" {
			writeJSON(w, `{"integrations":[{"type":"LLM","id":"int-cf","name":"cf","config":{"provider":"CLOUDFLARE","has_api_key":true,"account_id":"0123456789abcdef0123456789abcdef"}}],"pagination":{"has_more":false}}`)
			return
		}
		writeJSON(w, `{"integrations":[],"pagination":{"has_more":false}}`)
	})

	id, err := resolve.FindIntegrationID(context.Background(), gen, "cf", "", generated.IntegrationTypeLLM)
	if err != nil {
		t.Fatal(err)
	}
	if id != "int-cf" {
		t.Errorf("id: want int-cf, got %q", id)
	}
	if want := []string{"", "TYPE_SAFE_AI", "PERPLEXITY", "CLOUDFLARE"}; !reflect.DeepEqual(providers, want) {
		t.Errorf("lookups: want %v, got %v", want, providers)
	}
}

func TestFindIntegrationID_LLMResolvesAzureByName(t *testing.T) {
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("provider") == "AZURE_OPEN_AI" && q.Get("name") == "my-azure" && q.Get("space_name") == "my-space" {
			writeJSON(w, `{"integrations":[{"type":"LLM","id":"azure-id","name":"my-azure","config":{"provider":"AZURE_OPEN_AI","base_url":"https://example.com","has_api_key":true,"header_names":[],"model_names":["team-gpt"],"is_default_models_enabled":false,"is_function_calling_enabled":true}}],"pagination":{"has_more":false}}`)
			return
		}
		writeJSON(w, `{"integrations":[],"pagination":{"has_more":false}}`)
	})

	id, err := resolve.FindIntegrationID(context.Background(), gen, "my-azure", "my-space", generated.IntegrationTypeLLM)
	if err != nil {
		t.Fatal(err)
	}
	if id != "azure-id" {
		t.Errorf("id: want azure-id, got %q", id)
	}
}

func TestFindIntegrationID_AgentDoesNotRetry(t *testing.T) {
	calls := 0
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		writeJSON(w, `{"integrations":[],"pagination":{"has_more":false}}`)
	})

	_, err := resolve.FindIntegrationID(context.Background(), gen, "agent", "", generated.IntegrationTypeAGENT)
	var nf *resolve.ResourceNotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("want resolve.ResourceNotFoundError, got %v", err)
	}
	if calls != 1 {
		t.Errorf("calls: want 1, got %d", calls)
	}
}

func writeProblem(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"status":%d,"title":"rejected","detail":"unknown filter value"}`, status)
}

func TestFind_FallbackRejectedByOlderServer_NotFound(t *testing.T) {
	tests := []struct {
		name   string
		param  string
		empty  string
		invoke func(ctx context.Context, gen *generated.ClientWithResponses) (string, error)
	}{
		{
			name:  "evaluator",
			param: "type",
			empty: `{"evaluators":[{"id":"ev-1","name":"other"}],"pagination":{"has_more":false}}`,
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindEvaluatorID(ctx, gen, "missing", "my-space")
			},
		},
		{
			name:  "AI integration",
			param: "provider",
			empty: `{"ai_integrations":[],"pagination":{"has_more":false}}`,
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindAIIntegrationID(ctx, gen, "missing", "my-space")
			},
		},
		{
			name:  "integration",
			param: "provider",
			empty: `{"integrations":[],"pagination":{"has_more":false}}`,
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindIntegrationID(ctx, gen, "missing", "", generated.IntegrationTypeLLM)
			},
		},
		{
			name:  "task",
			param: "type",
			empty: `{"tasks":[],"pagination":{"has_more":false}}`,
			invoke: func(ctx context.Context, gen *generated.ClientWithResponses) (string, error) {
				return resolve.FindTaskID(ctx, gen, "missing", "my-space")
			},
		},
	}
	for _, tt := range tests {
		for _, status := range []int{http.StatusBadRequest, http.StatusUnprocessableEntity} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, status), func(t *testing.T) {
				gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Query().Get(tt.param) != "" {
						writeProblem(w, status)
						return
					}
					writeJSON(w, tt.empty)
				})

				_, err := tt.invoke(context.Background(), gen)
				var nf *resolve.ResourceNotFoundError
				if !errors.As(err, &nf) {
					t.Fatalf("want resolve.ResourceNotFoundError, got %v", err)
				}
			})
		}
	}
}

func TestFindTaskID_FallbackServerErrorPropagates(t *testing.T) {
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("type") != "" {
			writeProblem(w, http.StatusInternalServerError)
			return
		}
		writeJSON(w, `{"tasks":[],"pagination":{"has_more":false}}`)
	})

	_, err := resolve.FindTaskID(context.Background(), gen, "missing", "my-space")
	var nf *resolve.ResourceNotFoundError
	if err == nil || errors.As(err, &nf) {
		t.Fatalf("want the server error, got %v", err)
	}
}

func TestFindEvaluatorID_DefaultListBadRequestPropagates(t *testing.T) {
	gen := newTestGen(t, func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusBadRequest)
	})

	_, err := resolve.FindEvaluatorID(context.Background(), gen, "missing", "my-space")
	var nf *resolve.ResourceNotFoundError
	if err == nil || errors.As(err, &nf) {
		t.Fatalf("want the bad request error, got %v", err)
	}
}
