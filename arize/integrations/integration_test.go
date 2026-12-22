//go:build integration

package integrations_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/integrations"
)

// Run with -tags integration and ARIZE_API_HOST and ARIZE_API_KEY for a disposable
// non-production Enterprise account. For an HTTP port-forward, set ARIZE_API_SCHEME=http.
func TestEvaluatorIntegrationLifecycle(t *testing.T) {
	host := os.Getenv("ARIZE_API_HOST")
	if host == "" || os.Getenv("ARIZE_API_KEY") == "" {
		t.Skip("set ARIZE_API_HOST and ARIZE_API_KEY for a non-production Enterprise account")
	}
	client, err := arize.NewClient(arize.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if client.Config().APIHost != host {
		t.Fatal("the resolved API host differs from ARIZE_API_HOST")
	}

	ctx := t.Context()
	name := fmt.Sprintf("go-sdk-itest-evaluator-%d", time.Now().UnixNano())
	c := client.Integrations
	created, err := c.CreateEvaluator(ctx, integrations.CreateEvaluatorRequest{
		Name:        name,
		Endpoint:    "https://example.com/evaluate",
		InputSchema: map[string]any{"type": "object"},
		Headers:     map[string]string{"X-Test": "integration-test"},
	})
	if err != nil {
		t.Fatalf("create evaluator: %v", err)
	}
	evaluatorType := integrations.IntegrationTypeEvaluator
	remaining := name
	t.Cleanup(func() {
		if remaining != "" {
			err := c.Delete(context.Background(), integrations.DeleteRequest{Integration: remaining, Type: evaluatorType})
			var missing *arize.NotFoundError
			if err != nil && !errors.As(err, &missing) {
				t.Errorf("clean up %q: %v", remaining, err)
			}
		}
	})
	evaluator := func(it *integrations.Integration, err error) integrations.EvaluatorIntegration {
		t.Helper()
		if err != nil || it == nil {
			t.Fatalf("evaluator response = %v, err = %v", it, err)
		}
		ev, err := it.AsEvaluatorIntegration()
		if err != nil || ev.Type != "EVALUATOR" || ev.Id == "" {
			t.Fatalf("expected evaluator with ID, got type %q, id %q, err %v", ev.Type, ev.Id, err)
		}
		return ev
	}
	ev := evaluator(created, nil)
	remaining = ev.Id
	if ev.Config.HasHeaders == nil || !*ev.Config.HasHeaders {
		t.Fatal("created evaluator did not report configured headers")
	}

	page, err := c.List(ctx, integrations.ListRequest{Name: name, Type: evaluatorType})
	if err != nil || page == nil || len(page.Integrations) != 1 {
		t.Fatalf("explicit evaluator list = %+v, err = %v", page, err)
	}
	if listed := evaluator(&page.Integrations[0], nil); listed.Id != ev.Id {
		t.Fatalf("listed ID = %q, want %q", listed.Id, ev.Id)
	}
	page, err = c.List(ctx, integrations.ListRequest{Name: name})
	if err != nil || page == nil || len(page.Integrations) != 0 {
		t.Fatalf("default list should omit evaluator, got %+v, err = %v", page, err)
	}
	fetched := evaluator(c.Get(ctx, integrations.GetRequest{Integration: name, Type: evaluatorType}))
	if fetched.Id != ev.Id {
		t.Fatalf("get by name returned %q, want %q", fetched.Id, ev.Id)
	}
	updated := evaluator(c.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{
		Integration: name, Headers: &map[string]string{},
	}))
	if updated.Id != ev.Id || updated.Config.HasHeaders == nil || *updated.Config.HasHeaders {
		t.Fatal("updated evaluator did not report cleared headers")
	}
	if err := c.Delete(ctx, integrations.DeleteRequest{Integration: name, Type: evaluatorType}); err != nil {
		t.Fatalf("delete evaluator: %v", err)
	}
	_, err = c.Get(ctx, integrations.GetRequest{Integration: ev.Id})
	var missing *arize.NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("get after delete = %v, want NotFoundError", err)
	}
	remaining = ""
}
