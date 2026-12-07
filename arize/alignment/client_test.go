package alignment_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/alignment"
)

const (
	taskID             = "QWxpZ25tZW50VGFzazox"
	datasetID          = "RGF0YXNldDox"
	datasetVersionID   = "RGF0YXNldFZlcnNpb246MQ=="
	evaluatorID        = "RXZhbHVhdG9yOjE="
	evaluatorVersionID = "RXZhbHVhdG9yVmVyc2lvbjox"
)

const taskJSON = `{
	"id": "QWxpZ25tZW50VGFzazox",
	"created_at": "2026-01-01T00:00:00Z",
	"updated_at": "2026-01-01T00:00:00Z",
	"name": "Hallucination judge alignment",
	"dataset_id": "RGF0YXNldDox",
	"judge_label_column": "eval.hallucination.label",
	"annotation_column": "annotation.hallucination.label",
	"alignment_function": "EXACT_MATCH"
}`

func runJSON(status, score, comparableRowCount, failedReason, predictedEntity string) string {
	return `{
		"id": "QWxpZ25tZW50UnVuOjE=",
		"created_at": "2026-01-01T00:00:00Z",
		"updated_at": "2026-01-01T00:00:00Z",
		"alignment_task_id": "QWxpZ25tZW50VGFzazox",
		"evaluator_version_id": "RXZhbHVhdG9yVmVyc2lvbjox",
		"dataset_version_id": "RGF0YXNldFZlcnNpb246MQ==",
		"predicted_entity": ` + predictedEntity + `,
		"status": "` + status + `",
		"score": ` + score + `,
		"comparable_row_count": ` + comparableRowCount + `,
		"failed_reason": ` + failedReason + `
	}`
}

const datasetVersionEntity = `{"id": "RGF0YXNldFZlcnNpb246MQ==", "entity_type": "DATASET_VERSION"}`

type wireCreateTask struct {
	DatasetID         string  `json:"dataset_id"`
	Name              string  `json:"name"`
	JudgeLabelColumn  string  `json:"judge_label_column"`
	AnnotationColumn  string  `json:"annotation_column"`
	AlignmentFunction *string `json:"alignment_function"`
}

type wirePredictedEntity struct {
	ID         string `json:"id"`
	EntityType string `json:"entity_type"`
}

type wireCreateRun struct {
	EvaluatorVersionID string              `json:"evaluator_version_id"`
	DatasetVersionID   string              `json:"dataset_version_id"`
	PredictedEntity    wirePredictedEntity `json:"predicted_entity"`
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *arize.Client {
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

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func writeProblem(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"status":%d,"title":%q}`, status, http.StatusText(status))
}

func createRun(ctx context.Context, c *arize.Client) (*alignment.AlignmentRun, error) {
	return c.Alignment.CreateRun(ctx, alignment.CreateRunRequest{
		AlignmentTaskID:    taskID,
		EvaluatorVersionID: evaluatorVersionID,
		DatasetVersionID:   datasetVersionID,
		PredictedEntity: alignment.AlignmentPredictedEntity{
			Id:         datasetVersionID,
			EntityType: alignment.AlignmentPredictedEntityTypeDatasetVersion,
		},
	})
}

func TestAlignmentTasks(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		invoke  func(ctx context.Context, c *arize.Client) (any, error)
		check   func(t *testing.T, got any, err error)
	}{
		{
			name: "ListTasks success with default limit",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/alignment-tasks" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if got := q.Get("dataset_id"); got != datasetID {
					t.Errorf("dataset_id: want %s, got %q", datasetID, got)
				}
				if got := q.Get("limit"); got != "50" {
					t.Errorf("limit: want 50, got %q", got)
				}
				if q.Has("cursor") {
					t.Errorf("cursor: want absent, got %q", q.Get("cursor"))
				}
				writeJSON(w, http.StatusOK, `{"alignment_tasks":[`+taskJSON+`],"pagination":{"has_more":false}}`)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Alignment.ListTasks(ctx, alignment.ListTasksRequest{DatasetID: datasetID})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				list := got.(*alignment.ListAlignmentTasks)
				if len(list.AlignmentTasks) != 1 || list.AlignmentTasks[0].Id != taskID {
					t.Errorf("unexpected tasks: %+v", list.AlignmentTasks)
				}
				if list.AlignmentTasks[0].AlignmentFunction != alignment.AlignmentFunctionExactMatch {
					t.Errorf("alignment_function: got %q", list.AlignmentTasks[0].AlignmentFunction)
				}
			},
		},
		{
			name: "ListTasks forwards limit and cursor",
			handler: func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if got := q.Get("limit"); got != "5" {
					t.Errorf("limit: want 5, got %q", got)
				}
				if got := q.Get("cursor"); got != "abc" {
					t.Errorf("cursor: want abc, got %q", got)
				}
				writeJSON(w, http.StatusOK, `{"alignment_tasks":[],"pagination":{"has_more":true,"next_cursor":"next"}}`)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Alignment.ListTasks(ctx, alignment.ListTasksRequest{DatasetID: datasetID, Limit: 5, Cursor: "abc"})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				list := got.(*alignment.ListAlignmentTasks)
				if list.Pagination.NextCursor == nil || *list.Pagination.NextCursor != "next" {
					t.Errorf("next_cursor: got %v", list.Pagination.NextCursor)
				}
			},
		},
		{
			name: "CreateTask created omits unset alignment function",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v2/alignment-tasks" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var body wireCreateTask
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				want := wireCreateTask{
					DatasetID:        datasetID,
					Name:             "Hallucination judge alignment",
					JudgeLabelColumn: "eval.hallucination.label",
					AnnotationColumn: "annotation.hallucination.label",
				}
				if body.AlignmentFunction != nil {
					t.Errorf("alignment_function: want absent, got %q", *body.AlignmentFunction)
				}
				body.AlignmentFunction = nil
				if body != want {
					t.Errorf("body: want %+v, got %+v", want, body)
				}
				writeJSON(w, http.StatusCreated, taskJSON)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Alignment.CreateTask(ctx, alignment.CreateTaskRequest{
					DatasetID:        datasetID,
					Name:             "Hallucination judge alignment",
					JudgeLabelColumn: "eval.hallucination.label",
					AnnotationColumn: "annotation.hallucination.label",
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if task := got.(*alignment.AlignmentTask); task == nil || task.Id != taskID {
					t.Errorf("unexpected task: %+v", task)
				}
			},
		},
		{
			name: "CreateTask existing keeps original name",
			handler: func(w http.ResponseWriter, r *http.Request) {
				var body wireCreateTask
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				if body.AlignmentFunction == nil || *body.AlignmentFunction != "EXACT_MATCH" {
					t.Errorf("alignment_function: want EXACT_MATCH, got %v", body.AlignmentFunction)
				}
				writeJSON(w, http.StatusOK, taskJSON)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Alignment.CreateTask(ctx, alignment.CreateTaskRequest{
					DatasetID:         datasetID,
					Name:              "A different name",
					JudgeLabelColumn:  "eval.hallucination.label",
					AnnotationColumn:  "annotation.hallucination.label",
					AlignmentFunction: alignment.AlignmentFunctionExactMatch,
				})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				task := got.(*alignment.AlignmentTask)
				if task == nil || task.Name != "Hallucination judge alignment" {
					t.Errorf("want existing task with original name, got %+v", task)
				}
			},
		},
		{
			name: "GetTask success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/alignment-tasks/"+taskID {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				writeJSON(w, http.StatusOK, taskJSON)
			},
			invoke: func(ctx context.Context, c *arize.Client) (any, error) {
				return c.Alignment.GetTask(ctx, alignment.GetTaskRequest{AlignmentTaskID: taskID})
			},
			check: func(t *testing.T, got any, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				task := got.(*alignment.AlignmentTask)
				if task.JudgeLabelColumn != "eval.hallucination.label" || task.AnnotationColumn != "annotation.hallucination.label" {
					t.Errorf("unexpected columns: %+v", task)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, tt.handler)
			got, err := tt.invoke(context.Background(), c)
			tt.check(t, got, err)
		})
	}
}

func TestAlignmentCreateRun(t *testing.T) {
	tests := []struct {
		name  string
		reply string
		check func(t *testing.T, run *alignment.AlignmentRun)
	}{
		{
			name:  "scored run",
			reply: runJSON("COMPLETED", "0.75", "40", "null", datasetVersionEntity),
			check: func(t *testing.T, run *alignment.AlignmentRun) {
				if run.Status != alignment.AlignmentRunStatusCompleted {
					t.Errorf("status: got %q", run.Status)
				}
				if run.Score == nil || *run.Score != 0.75 {
					t.Errorf("score: want 0.75, got %v", run.Score)
				}
				if run.ComparableRowCount == nil || *run.ComparableRowCount != 40 {
					t.Errorf("comparable_row_count: want 40, got %v", run.ComparableRowCount)
				}
				if run.FailedReason != nil {
					t.Errorf("failed_reason: want nil, got %q", *run.FailedReason)
				}
				if run.PredictedEntity == nil || run.PredictedEntity.EntityType != alignment.AlignmentPredictedEntityTypeDatasetVersion {
					t.Errorf("predicted_entity: got %+v", run.PredictedEntity)
				}
			},
		},
		{
			name:  "zero score stays a non-nil zero",
			reply: runJSON("COMPLETED", "0", "12", "null", datasetVersionEntity),
			check: func(t *testing.T, run *alignment.AlignmentRun) {
				if run.Score == nil || *run.Score != 0 {
					t.Errorf("score: want non-nil 0, got %v", run.Score)
				}
				if run.ComparableRowCount == nil || *run.ComparableRowCount != 12 {
					t.Errorf("comparable_row_count: want 12, got %v", run.ComparableRowCount)
				}
			},
		},
		{
			name:  "null score stays nil",
			reply: runJSON("COMPLETED", "null", "0", "null", datasetVersionEntity),
			check: func(t *testing.T, run *alignment.AlignmentRun) {
				if run.Score != nil {
					t.Errorf("score: want nil, got %v", *run.Score)
				}
				if run.ComparableRowCount == nil || *run.ComparableRowCount != 0 {
					t.Errorf("comparable_row_count: want non-nil 0, got %v", run.ComparableRowCount)
				}
			},
		},
		{
			name:  "failed run is returned without error",
			reply: runJSON("FAILED", "null", "null", `"Column eval.hallucination.label not found"`, datasetVersionEntity),
			check: func(t *testing.T, run *alignment.AlignmentRun) {
				if run.Status != alignment.AlignmentRunStatusFailed {
					t.Errorf("status: want FAILED, got %q", run.Status)
				}
				if run.Score != nil {
					t.Errorf("score: want nil, got %v", *run.Score)
				}
				if run.ComparableRowCount != nil {
					t.Errorf("comparable_row_count: want nil, got %v", *run.ComparableRowCount)
				}
				if run.FailedReason == nil || *run.FailedReason != "Column eval.hallucination.label not found" {
					t.Errorf("failed_reason: got %v", run.FailedReason)
				}
				if run.PredictedEntity == nil {
					t.Error("predicted_entity: want recorded on failed run")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v2/alignment-tasks/"+taskID+"/runs" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var body wireCreateRun
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode body: %v", err)
				}
				want := wireCreateRun{
					EvaluatorVersionID: evaluatorVersionID,
					DatasetVersionID:   datasetVersionID,
					PredictedEntity:    wirePredictedEntity{ID: datasetVersionID, EntityType: "DATASET_VERSION"},
				}
				if body != want {
					t.Errorf("body: want %+v, got %+v", want, body)
				}
				writeJSON(w, http.StatusCreated, tt.reply)
			})
			run, err := createRun(context.Background(), c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tt.check(t, run)
		})
	}
}

func TestAlignmentErrors(t *testing.T) {
	createTask := func(ctx context.Context, c *arize.Client) error {
		_, err := c.Alignment.CreateTask(ctx, alignment.CreateTaskRequest{
			DatasetID:        datasetID,
			Name:             "Hallucination judge alignment",
			JudgeLabelColumn: "eval.hallucination.label",
			AnnotationColumn: "annotation.hallucination.label",
		})
		return err
	}
	tests := []struct {
		name   string
		status int
		invoke func(ctx context.Context, c *arize.Client) error
		check  func(t *testing.T, err error)
	}{
		{
			name:   "ListTasks not found",
			status: http.StatusNotFound,
			invoke: func(ctx context.Context, c *arize.Client) error {
				_, err := c.Alignment.ListTasks(ctx, alignment.ListTasksRequest{DatasetID: datasetID})
				return err
			},
			check: wantNotFound,
		},
		{
			name:   "GetTask not found",
			status: http.StatusNotFound,
			invoke: func(ctx context.Context, c *arize.Client) error {
				_, err := c.Alignment.GetTask(ctx, alignment.GetTaskRequest{AlignmentTaskID: taskID})
				return err
			},
			check: wantNotFound,
		},
		{
			name:   "ListRuns not found",
			status: http.StatusNotFound,
			invoke: func(ctx context.Context, c *arize.Client) error {
				_, err := c.Alignment.ListRuns(ctx, alignment.ListRunsRequest{AlignmentTaskID: taskID})
				return err
			},
			check: wantNotFound,
		},
		{
			name:   "CreateTask unprocessable",
			status: http.StatusUnprocessableEntity,
			invoke: createTask,
			check:  wantUnprocessable,
		},
		{
			name:   "CreateRun unprocessable",
			status: http.StatusUnprocessableEntity,
			invoke: func(ctx context.Context, c *arize.Client) error {
				_, err := createRun(ctx, c)
				return err
			},
			check: wantUnprocessable,
		},
		{
			name:   "CreateTask unexpected empty success",
			status: http.StatusNoContent,
			invoke: createTask,
			check: func(t *testing.T, err error) {
				var apiErr *arize.APIError
				if err == nil || errors.As(err, &apiErr) {
					t.Fatalf("want non-API error for empty body, got %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				if tt.status == http.StatusNoContent {
					w.WriteHeader(tt.status)
					return
				}
				writeProblem(w, tt.status)
			})
			tt.check(t, tt.invoke(context.Background(), c))
		})
	}
}

func wantNotFound(t *testing.T, err error) {
	t.Helper()
	var nfe *arize.NotFoundError
	if !errors.As(err, &nfe) {
		t.Fatalf("want NotFoundError, got %v", err)
	}
}

func wantUnprocessable(t *testing.T, err error) {
	t.Helper()
	var ue *arize.UnprocessableEntityError
	if !errors.As(err, &ue) {
		t.Fatalf("want UnprocessableEntityError, got %v", err)
	}
}

func TestAlignmentListRuns(t *testing.T) {
	tests := []struct {
		name    string
		req     alignment.ListRunsRequest
		handler http.HandlerFunc
		check   func(t *testing.T, list *alignment.ListAlignmentRuns)
	}{
		{
			name: "default limit without filter",
			req:  alignment.ListRunsRequest{AlignmentTaskID: taskID},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v2/alignment-tasks/"+taskID+"/runs" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if got := q.Get("limit"); got != "50" {
					t.Errorf("limit: want 50, got %q", got)
				}
				if q.Has("evaluator_id") {
					t.Errorf("evaluator_id: want absent, got %q", q.Get("evaluator_id"))
				}
				writeJSON(w, http.StatusOK, `{"alignment_runs":[`+runJSON("COMPLETED", "0.75", "40", "null", datasetVersionEntity)+`],"pagination":{"has_more":false}}`)
			},
			check: func(t *testing.T, list *alignment.ListAlignmentRuns) {
				if len(list.AlignmentRuns) != 1 || list.AlignmentRuns[0].Score == nil || *list.AlignmentRuns[0].Score != 0.75 {
					t.Errorf("unexpected runs: %+v", list.AlignmentRuns)
				}
			},
		},
		{
			name: "forwards evaluator id, limit and cursor",
			req:  alignment.ListRunsRequest{AlignmentTaskID: taskID, EvaluatorID: evaluatorID, Limit: 10, Cursor: "abc"},
			handler: func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if got := q.Get("evaluator_id"); got != evaluatorID {
					t.Errorf("evaluator_id: want %s, got %q", evaluatorID, got)
				}
				if got := q.Get("limit"); got != "10" {
					t.Errorf("limit: want 10, got %q", got)
				}
				if got := q.Get("cursor"); got != "abc" {
					t.Errorf("cursor: want abc, got %q", got)
				}
				writeJSON(w, http.StatusOK, `{"alignment_runs":[],"pagination":{"has_more":false}}`)
			},
			check: func(t *testing.T, list *alignment.ListAlignmentRuns) {
				if len(list.AlignmentRuns) != 0 {
					t.Errorf("want no runs, got %d", len(list.AlignmentRuns))
				}
			},
		},
		{
			name: "preserves nullable fields per run",
			req:  alignment.ListRunsRequest{AlignmentTaskID: taskID},
			handler: func(w http.ResponseWriter, _ *http.Request) {
				runs := []string{
					runJSON("COMPLETED", "0", "8", "null", datasetVersionEntity),
					runJSON("COMPLETED", "null", "0", "null", datasetVersionEntity),
					runJSON("FAILED", "null", "null", `"Scoring failed"`, datasetVersionEntity),
					runJSON("COMPLETED", "0.5", "4", "null", "null"),
				}
				writeJSON(w, http.StatusOK, `{"alignment_runs":[`+strings.Join(runs, ",")+`],"pagination":{"has_more":false}}`)
			},
			check: func(t *testing.T, list *alignment.ListAlignmentRuns) {
				runs := list.AlignmentRuns
				if len(runs) != 4 {
					t.Fatalf("want 4 runs, got %d", len(runs))
				}
				if runs[0].Score == nil || *runs[0].Score != 0 {
					t.Errorf("run 0 score: want non-nil 0, got %v", runs[0].Score)
				}
				if runs[1].Score != nil {
					t.Errorf("run 1 score: want nil, got %v", *runs[1].Score)
				}
				if runs[1].ComparableRowCount == nil || *runs[1].ComparableRowCount != 0 {
					t.Errorf("run 1 comparable_row_count: want non-nil 0, got %v", runs[1].ComparableRowCount)
				}
				if runs[2].Status != alignment.AlignmentRunStatusFailed || runs[2].Score != nil || runs[2].ComparableRowCount != nil {
					t.Errorf("run 2: want FAILED with nil score and count, got %+v", runs[2])
				}
				if runs[2].FailedReason == nil || *runs[2].FailedReason != "Scoring failed" {
					t.Errorf("run 2 failed_reason: got %v", runs[2].FailedReason)
				}
				if runs[3].PredictedEntity != nil {
					t.Errorf("run 3 predicted_entity: want nil, got %+v", runs[3].PredictedEntity)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, tt.handler)
			list, err := c.Alignment.ListRuns(context.Background(), tt.req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tt.check(t, list)
		})
	}
}
