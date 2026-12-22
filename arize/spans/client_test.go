package spans_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/spans"
)

func projectID(suffix string) string {
	return base64.StdEncoding.EncodeToString([]byte("Project:1:" + suffix))
}

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *arize.Client) {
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
	return srv, client
}

// wireSpansList mirrors the JSON shape the API receives for spans.List request
// bodies. Tests use it so they can decode request bodies without importing
// internal/generated.
type wireSpansList struct {
	ProjectId            string     `json:"project_id"`
	StartTime            *time.Time `json:"start_time,omitempty"`
	EndTime              *time.Time `json:"end_time,omitempty"`
	Filter               *string    `json:"filter,omitempty"`
	IncludedColumns      *[]string  `json:"included_columns,omitempty"`
	ExcludedColumns      *[]string  `json:"excluded_columns,omitempty"`
	TruncateStringLength *int       `json:"truncate_string_length,omitempty"`
}

// wireDeleteSpans mirrors the JSON shape the API receives for spans.DeleteByIDs
// and spans.DeleteByTimeRange request bodies.
type wireDeleteSpans struct {
	DeleteBy  string     `json:"delete_by"`
	ProjectId string     `json:"project_id"`
	SpanIds   []string   `json:"span_ids"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
}

// wireAnnotateSpans mirrors the JSON shape the API receives for
// spans.Annotate request bodies.
type wireAnnotateSpans struct {
	ProjectId   string               `json:"project_id"`
	Annotations []wireAnnotateRecord `json:"annotations"`
	StartTime   *time.Time           `json:"start_time,omitempty"`
	EndTime     *time.Time           `json:"end_time,omitempty"`
	Granularity *string              `json:"granularity,omitempty"`
}

type wireAnnotateRecord struct {
	RecordId string                `json:"record_id"`
	Values   []wireAnnotationInput `json:"values"`
}

type wireAnnotationInput struct {
	Name  string   `json:"name"`
	Label *string  `json:"label,omitempty"`
	Score *float64 `json:"score,omitempty"`
	Text  *string  `json:"text,omitempty"`
}

func TestSpans(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
		check   func(t *testing.T, got any, err error)
	}{
		{
			name: "List",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("expected POST, got %s", r.Method)
				}
				var body wireSpansList
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.ProjectId != projectID("proj-1") {
					t.Errorf("body project_id: want %q, got %q", projectID("proj-1"), body.ProjectId)
				}
				if body.Filter == nil || *body.Filter != "status_code = 'ERROR'" {
					t.Errorf("body filter: %v", body.Filter)
				}
				if body.IncludedColumns == nil || len(*body.IncludedColumns) != 1 || (*body.IncludedColumns)[0] != "attributes.llm.model_name" {
					t.Errorf("body included_columns: %v", body.IncludedColumns)
				}
				if body.TruncateStringLength != nil {
					t.Errorf("body truncate_string_length: want nil, got %v", body.TruncateStringLength)
				}
				if r.URL.Query().Get("limit") != "25" {
					t.Errorf("query limit: %q", r.URL.Query().Get("limit"))
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(spans.ListSpans{
					Spans:      []spans.Span{},
					Pagination: arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.List(ctx, spans.ListRequest{
					Project:         projectID("proj-1"),
					Filter:          "status_code = 'ERROR'",
					IncludedColumns: []string{"attributes.llm.model_name"},
					Limit:           25,
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got == nil {
					t.Error("expected non-nil response")
				}
			},
		},
		{
			name: "List_TruncateStringLength",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireSpansList
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.TruncateStringLength == nil || *body.TruncateStringLength != 200 {
					t.Errorf("body truncate_string_length: want 200, got %v", body.TruncateStringLength)
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(spans.ListSpans{
					Spans:      []spans.Span{},
					Pagination: arize.PaginationMetadata{HasMore: false},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.List(ctx, spans.ListRequest{
					Project:              projectID("proj-1"),
					TruncateStringLength: 200,
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got == nil {
					t.Error("expected non-nil response")
				}
			},
		},
		{
			name: "List_NotFound",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(404)
				json.NewEncoder(w).Encode(map[string]any{"title": "not found", "status": 404})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.List(ctx, spans.ListRequest{Project: projectID("nonexistent")})
			},
			check: func(t *testing.T, got any, err error) {
				var nfe *arize.NotFoundError
				if !errors.As(err, &nfe) {
					t.Errorf("expected *NotFoundError, got %T: %v", err, err)
				}
			},
		},
		{
			name: "DeleteByIDs",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE, got %s", r.Method)
				}
				var body wireDeleteSpans
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.DeleteBy != "SPAN_IDS" {
					t.Errorf("body delete_by: want SPAN_IDS, got %q", body.DeleteBy)
				}
				if body.ProjectId != projectID("proj-1") {
					t.Errorf("body project_id: want %q, got %q", projectID("proj-1"), body.ProjectId)
				}
				if len(body.SpanIds) != 2 || body.SpanIds[0] != "span-1" || body.SpanIds[1] != "span-old" {
					t.Errorf("body span_ids: %v", body.SpanIds)
				}
				if body.StartTime != nil || body.EndTime != nil {
					t.Errorf("body start_time/end_time: want unset, got %v/%v", body.StartTime, body.EndTime)
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(spans.DeleteSpans{
					Completed:                true,
					DeletedSpanIds:           []string{"span-1"},
					NotDeletedSpanIds:        []string{},
					QueuedForDeletionSpanIds: &[]string{"span-old"},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.DeleteByIDs(ctx, spans.DeleteByIDsRequest{
					Project: projectID("proj-1"),
					SpanIDs: []string{"span-1", "span-old"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				result, ok := got.(*spans.DeleteSpans)
				if !ok || result == nil {
					t.Fatalf("expected *DeleteSpans, got %T", got)
				}
				if !result.Completed {
					t.Errorf("expected Completed=true on full success, got false")
				}
				if len(result.DeletedSpanIds) != 1 || result.DeletedSpanIds[0] != "span-1" {
					t.Errorf("unexpected DeletedSpanIds: %v", result.DeletedSpanIds)
				}
				if len(result.NotDeletedSpanIds) != 0 {
					t.Errorf("expected empty NotDeletedSpanIds, got %v", result.NotDeletedSpanIds)
				}
				if result.QueuedForDeletionSpanIds == nil || len(*result.QueuedForDeletionSpanIds) != 1 || (*result.QueuedForDeletionSpanIds)[0] != "span-old" {
					t.Errorf("unexpected QueuedForDeletionSpanIds: %v", result.QueuedForDeletionSpanIds)
				}
			},
		},
		{
			name: "DeleteByTimeRange",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireDeleteSpans
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.DeleteBy != "TIME_RANGE" {
					t.Errorf("body delete_by: want TIME_RANGE, got %q", body.DeleteBy)
				}
				if body.ProjectId != projectID("proj-1") {
					t.Errorf("body project_id: want %q, got %q", projectID("proj-1"), body.ProjectId)
				}
				if body.SpanIds != nil {
					t.Errorf("body span_ids: want unset, got %v", body.SpanIds)
				}
				wantStart := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
				wantEnd := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)
				if body.StartTime == nil || !body.StartTime.Equal(wantStart) {
					t.Errorf("body start_time: want %v, got %v", wantStart, body.StartTime)
				}
				if body.EndTime == nil || !body.EndTime.Equal(wantEnd) {
					t.Errorf("body end_time: want %v, got %v", wantEnd, body.EndTime)
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(spans.DeleteSpans{
					Completed:         true,
					DeletedSpanIds:    []string{},
					NotDeletedSpanIds: []string{},
					DeletedIntervals:  &[]spans.DeletedSpanInterval{{StartTime: wantStart, EndTime: wantEnd}},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				est := time.FixedZone("EST", -5*60*60)
				return c.Spans.DeleteByTimeRange(ctx, spans.DeleteByTimeRangeRequest{
					Project: projectID("proj-1"),
					Start:   time.Date(2025, 12, 31, 19, 0, 0, 0, est),
					End:     time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				result, ok := got.(*spans.DeleteSpans)
				if !ok || result == nil {
					t.Fatalf("expected *DeleteSpans, got %T", got)
				}
				if result.DeletedIntervals == nil || len(*result.DeletedIntervals) != 1 {
					t.Fatalf("unexpected DeletedIntervals: %v", result.DeletedIntervals)
				}
				if result.QueuedForDeletionSpanIds != nil {
					t.Errorf("QueuedForDeletionSpanIds: want nil, got %v", *result.QueuedForDeletionSpanIds)
				}
			},
		},
		{
			name: "DeleteByIDs_NoSpanIDs",
			handler: func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("expected no request, got %s %s", r.Method, r.URL.Path)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.DeleteByIDs(ctx, spans.DeleteByIDsRequest{
					Project: projectID("proj-1"),
				})
			},
			check: func(t *testing.T, got any, err error) {
				if !errors.Is(err, spans.ErrNoSpanIDs) {
					t.Errorf("expected ErrNoSpanIDs, got %v", err)
				}
			},
		},
		{
			name: "DeleteByIDs_Incomplete",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(spans.DeleteSpans{
					Completed:         false,
					DeletedSpanIds:    []string{"span-1"},
					NotDeletedSpanIds: []string{"span-2"},
				})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.DeleteByIDs(ctx, spans.DeleteByIDsRequest{
					Project: projectID("proj-1"),
					SpanIDs: []string{"span-1", "span-2"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				result, ok := got.(*spans.DeleteSpans)
				if !ok || result == nil {
					t.Fatalf("expected *DeleteSpans, got %T", got)
				}
				if result.Completed {
					t.Errorf("expected Completed=false on incomplete, got true")
				}
				if len(result.DeletedSpanIds) != 1 || result.DeletedSpanIds[0] != "span-1" {
					t.Errorf("unexpected DeletedSpanIds: %v", result.DeletedSpanIds)
				}
				if len(result.NotDeletedSpanIds) != 1 || result.NotDeletedSpanIds[0] != "span-2" {
					t.Errorf("unexpected NotDeletedSpanIds: %v", result.NotDeletedSpanIds)
				}
			},
		},
		{
			name: "DeleteByIDs_NotFound",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(404)
				json.NewEncoder(w).Encode(map[string]any{"title": "not found", "status": 404})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Spans.DeleteByIDs(ctx, spans.DeleteByIDsRequest{
					Project: projectID("nonexistent"),
					SpanIDs: []string{"span-1"},
				})
			},
			check: func(t *testing.T, got any, err error) {
				var nfe *arize.NotFoundError
				if !errors.As(err, &nfe) {
					t.Errorf("expected *NotFoundError, got %T: %v", err, err)
				}
			},
		},
		{
			name: "Annotate",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("expected POST, got %s", r.Method)
				}
				var body wireAnnotateSpans
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.ProjectId != projectID("proj-1") {
					t.Errorf("body project_id: want %q, got %q", projectID("proj-1"), body.ProjectId)
				}
				if len(body.Annotations) != 1 || body.Annotations[0].RecordId != "span-1" {
					t.Errorf("body annotations: %+v", body.Annotations)
				}
				if len(body.Annotations[0].Values) != 1 || body.Annotations[0].Values[0].Name != "Correctness" {
					t.Errorf("body annotation values: %+v", body.Annotations[0].Values)
				}
				if body.Annotations[0].Values[0].Label == nil || *body.Annotations[0].Values[0].Label != "correct" {
					t.Errorf("body annotation label: %v", body.Annotations[0].Values[0].Label)
				}
				if body.StartTime == nil {
					t.Errorf("expected start_time to be forwarded")
				}
				if body.EndTime == nil {
					t.Errorf("expected end_time to be forwarded")
				}
				w.WriteHeader(202)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				label := "correct"
				return nil, c.Spans.Annotate(ctx, spans.AnnotateRequest{
					Project: projectID("proj-1"),
					Annotations: []spans.AnnotateRecordInput{
						{
							RecordId: "span-1",
							Values: []spans.AnnotationInput{
								{Name: "Correctness", Label: &label},
							},
						},
					},
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					End:   time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Annotate_DefaultWindow",
			handler: func(w http.ResponseWriter, r *http.Request) {
				// When Start/End/Granularity are zero the SDK must omit them
				// so the server applies its defaults (31-day lookup window,
				// SPAN granularity).
				var body wireAnnotateSpans
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.StartTime != nil {
					t.Errorf("expected start_time omitted, got %v", body.StartTime)
				}
				if body.EndTime != nil {
					t.Errorf("expected end_time omitted, got %v", body.EndTime)
				}
				if body.Granularity != nil {
					t.Errorf("expected granularity omitted, got %v", *body.Granularity)
				}
				w.WriteHeader(202)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Spans.Annotate(ctx, spans.AnnotateRequest{
					Project: projectID("proj-1"),
					Annotations: []spans.AnnotateRecordInput{
						{RecordId: "span-1", Values: []spans.AnnotationInput{{Name: "Correctness"}}},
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
			name: "Annotate_SessionGranularity",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireAnnotateSpans
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if len(body.Annotations) != 1 || body.Annotations[0].RecordId != "session-1" {
					t.Errorf("body annotations: %+v", body.Annotations)
				}
				if body.Granularity == nil || *body.Granularity != "SESSION" {
					t.Errorf("body granularity: %v", body.Granularity)
				}
				w.WriteHeader(202)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Spans.Annotate(ctx, spans.AnnotateRequest{
					Project: projectID("proj-1"),
					Annotations: []spans.AnnotateRecordInput{
						{RecordId: "session-1", Values: []spans.AnnotationInput{{Name: "Correctness"}}},
					},
					Granularity: spans.GranularitySESSION,
				})
			},
			check: func(t *testing.T, _ any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			},
		},
		{
			name: "Annotate_NotFound",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(404)
				json.NewEncoder(w).Encode(map[string]any{"title": "not found", "status": 404})
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return nil, c.Spans.Annotate(ctx, spans.AnnotateRequest{
					Project: projectID("proj-1"),
					Annotations: []spans.AnnotateRecordInput{
						{RecordId: "missing-span", Values: []spans.AnnotationInput{{Name: "Correctness"}}},
					},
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
			_, client := newTestServer(t, tt.handler)
			got, err := tt.invoke(context.Background(), client)
			tt.check(t, got, err)
		})
	}
}

func TestDeleteByTimeRangeInvalidDays(t *testing.T) {
	jan1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	jan8 := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		req  spans.DeleteByTimeRangeRequest
	}{
		{name: "MissingEnd", req: spans.DeleteByTimeRangeRequest{Start: jan1}},
		{name: "MissingStart", req: spans.DeleteByTimeRangeRequest{End: jan8}},
		{name: "MissingBoth", req: spans.DeleteByTimeRangeRequest{}},
		{name: "StartNotMidnight", req: spans.DeleteByTimeRangeRequest{Start: jan1.Add(time.Hour), End: jan8}},
		{name: "StartOneNanosecondPastMidnight", req: spans.DeleteByTimeRangeRequest{Start: jan1.Add(time.Nanosecond), End: jan8}},
		{name: "EndNotMidnightUTC", req: spans.DeleteByTimeRangeRequest{Start: jan1, End: time.Date(2026, 1, 8, 0, 0, 0, 0, time.FixedZone("EST", -5*60*60))}},
		{name: "StartEqualsEnd", req: spans.DeleteByTimeRangeRequest{Start: jan1, End: jan1}},
		{name: "StartAfterEnd", req: spans.DeleteByTimeRangeRequest{Start: jan8, End: jan1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("expected no request, got %s %s", r.Method, r.URL.Path)
			})
			tt.req.Project = projectID("proj-1")
			_, err := client.Spans.DeleteByTimeRange(context.Background(), tt.req)
			if !errors.Is(err, spans.ErrInvalidDeleteDays) {
				t.Errorf("expected ErrInvalidDeleteDays, got %v", err)
			}
		})
	}
}

func TestListExcludedColumns(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body wireSpansList
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.ExcludedColumns == nil || len(*body.ExcludedColumns) != 1 || (*body.ExcludedColumns)[0] != "attributes.embedding.vectors" {
			t.Errorf("body excluded_columns: %v", body.ExcludedColumns)
		}
		if body.IncludedColumns != nil {
			t.Errorf("body included_columns: want nil, got %v", body.IncludedColumns)
		}
		if body.TruncateStringLength != nil {
			t.Errorf("body truncate_string_length: want nil, got %v", body.TruncateStringLength)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(spans.ListSpans{
			Spans:      []spans.Span{},
			Pagination: arize.PaginationMetadata{HasMore: false},
		})
	})

	_, err := client.Spans.List(context.Background(), spans.ListRequest{
		Project:         projectID("proj-1"),
		ExcludedColumns: []string{"attributes.embedding.vectors"},
	})
	if err != nil {
		t.Fatalf("list spans: %v", err)
	}
}
