// Package alignment measures how closely an evaluator's labels match human
// annotations on a dataset. These endpoints are alpha and may change without
// notice.
package alignment

import (
	"context"
	"fmt"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/optfields"
	"github.com/Arize-ai/client-go-v2/arize/internal/prerelease"
)

// Client provides access to the Arize Alignment API.
type Client struct {
	gen *generated.ClientWithResponses
}

// New constructs a Client from a generated ClientWithResponses.
func New(gen *generated.ClientWithResponses) *Client {
	return &Client{gen: gen}
}

// ListTasks lists the alignment tasks defined on one dataset, most recently
// created first. A 404 means the dataset does not exist or is not visible to
// the caller.
func (c *Client) ListTasks(ctx context.Context, req ListTasksRequest) (*ListAlignmentTasks, error) {
	prerelease.Warn("alignment.list_tasks", prerelease.Alpha)

	params := &generated.ListAlignmentTasksParams{
		DatasetId: req.DatasetID,
		Limit:     optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor:    optfields.PtrIfSet(req.Cursor),
	}
	resp, err := c.gen.ListAlignmentTasksWithResponse(ctx, params)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// CreateTask creates an alignment task, or returns the existing one for the
// same columns.
//
// Creating a task is an upsert on the (dataset, judge label column,
// annotation column, alignment function) tuple; the name does not affect
// identity. Passing a new name for an existing tuple returns the existing
// task with its original name rather than renaming it.
func (c *Client) CreateTask(ctx context.Context, req CreateTaskRequest) (*AlignmentTask, error) {
	prerelease.Warn("alignment.create_task", prerelease.Alpha)

	body := generated.CreateAlignmentTaskJSONRequestBody{
		DatasetId:         req.DatasetID,
		Name:              req.Name,
		JudgeLabelColumn:  req.JudgeLabelColumn,
		AnnotationColumn:  req.AnnotationColumn,
		AlignmentFunction: optfields.PtrIfSet(req.AlignmentFunction),
	}
	resp, err := c.gen.CreateAlignmentTaskWithResponse(ctx, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	switch {
	case resp.JSON201 != nil:
		return resp.JSON201, nil
	case resp.JSON200 != nil:
		return resp.JSON200, nil
	default:
		return nil, fmt.Errorf("alignment: CreateTask: unexpected empty body (status %d)", resp.StatusCode())
	}
}

// GetTask returns one alignment task by ID.
func (c *Client) GetTask(ctx context.Context, req GetTaskRequest) (*AlignmentTask, error) {
	prerelease.Warn("alignment.get_task", prerelease.Alpha)

	resp, err := c.gen.GetAlignmentTaskWithResponse(ctx, req.AlignmentTaskID)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// CreateRun scores one evaluator version against the human annotations.
// Scoring is synchronous: the returned run already carries its Score and
// ComparableRowCount. See AlignmentRun for how to read them.
//
// A FAILED run always has a null Score, a null ComparableRowCount and a
// FailedReason. It is still a successfully created run, not a request error,
// so CreateRun returns it with a nil error; check Status on every returned
// run.
func (c *Client) CreateRun(ctx context.Context, req CreateRunRequest) (*AlignmentRun, error) {
	prerelease.Warn("alignment.create_run", prerelease.Alpha)

	body := generated.CreateAlignmentRunJSONRequestBody{
		EvaluatorVersionId: req.EvaluatorVersionID,
		DatasetVersionId:   req.DatasetVersionID,
		PredictedEntity:    req.PredictedEntity,
	}
	resp, err := c.gen.CreateAlignmentRunWithResponse(ctx, req.AlignmentTaskID, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// ListRuns lists the alignment runs recorded against one alignment task, most
// recently created first. See AlignmentRun for how to read Score and
// ComparableRowCount.
func (c *Client) ListRuns(ctx context.Context, req ListRunsRequest) (*ListAlignmentRuns, error) {
	prerelease.Warn("alignment.list_runs", prerelease.Alpha)

	params := &generated.ListAlignmentRunsParams{
		EvaluatorId: optfields.PtrIfSet(req.EvaluatorID),
		Limit:       optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor:      optfields.PtrIfSet(req.Cursor),
	}
	resp, err := c.gen.ListAlignmentRunsWithResponse(ctx, req.AlignmentTaskID, params)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}
