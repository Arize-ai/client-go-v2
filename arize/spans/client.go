package spans

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/optfields"
	"github.com/Arize-ai/client-go-v2/arize/internal/prerelease"
	"github.com/Arize-ai/client-go-v2/arize/internal/resolve"
)

// Client provides access to the Arize Spans API.
type Client struct {
	gen *generated.ClientWithResponses
}

// New constructs a Client from a generated ClientWithResponses.
func New(gen *generated.ClientWithResponses) *Client {
	return &Client{gen: gen}
}

// List returns a paginated list of spans matching the given filter.
//
// Unlike other List methods in this SDK, spans.List uses POST because the
// filter DSL and projection list can be too large for a query string. Both
// the body fields (project, time range, filter, column projection,
// truncate_string_length) and the query params (limit, cursor) are flattened
// into ListRequest.
//
// req.Project accepts a name or ID; req.Space is required when req.Project is
// a name.
func (c *Client) List(
	ctx context.Context,
	req ListRequest,
) (*ListSpans, error) {
	prerelease.Warn("spans.list", prerelease.Beta)
	projectID, err := resolve.FindProjectID(ctx, c.gen, req.Project, req.Space)
	if err != nil {
		return nil, err
	}
	body := generated.ListSpansRequest{
		ProjectId:            projectID,
		StartTime:            optfields.PtrIfSet(req.Start),
		EndTime:              optfields.PtrIfSet(req.End),
		Filter:               optfields.PtrIfSet(req.Filter),
		IncludedColumns:      optfields.PtrSliceIfSet(req.IncludedColumns),
		ExcludedColumns:      optfields.PtrSliceIfSet(req.ExcludedColumns),
		TruncateStringLength: optfields.PtrIfSet(req.TruncateStringLength),
	}
	params := generated.ListSpansParams{
		Limit:  optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor: optfields.PtrIfSet(req.Cursor),
	}
	resp, err := c.gen.ListSpansWithResponse(ctx, &params, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// ErrNoSpanIDs is returned by DeleteByIDs when SpanIDs is empty.
var ErrNoSpanIDs = errors.New("spans: SpanIDs is required")

// ErrInvalidDeleteDays is returned by DeleteByTimeRange when Start and End
// can't be sent as a whole-day delete.
var ErrInvalidDeleteDays = errors.New("spans: invalid whole-day delete")

// DeleteByIDs permanently deletes spans by ID. It cannot be undone.
//
// Spans from the last 30 days are deleted during the call. Older spans are
// queued, and a daily background run deletes them; retrying queued IDs does
// not speed this up. When Completed is true, each requested ID is in exactly
// one of DeletedSpanIds, QueuedForDeletionSpanIds or NotDeletedSpanIds (not
// found). When Completed is false, some spans may already be deleted: retry,
// or send fewer IDs per request. Deletes are idempotent.
//
// req.Project accepts a name or ID; req.Space is required when req.Project is
// a name.
func (c *Client) DeleteByIDs(
	ctx context.Context,
	req DeleteByIDsRequest,
) (*DeleteSpans, error) {
	prerelease.Warn("spans.delete_by_ids", prerelease.Beta)
	if len(req.SpanIDs) == 0 {
		return nil, ErrNoSpanIDs
	}
	projectID, err := resolve.FindProjectID(ctx, c.gen, req.Project, req.Space)
	if err != nil {
		return nil, err
	}
	var body generated.DeleteSpansRequest
	if err := body.FromDeleteSpansByIdsRequest(generated.DeleteSpansByIdsRequest{
		ProjectId: projectID,
		SpanIds:   req.SpanIDs,
	}); err != nil {
		return nil, err
	}
	return c.deleteSpans(ctx, body)
}

// DeleteByTimeRange permanently deletes every span Arize received for the
// project in whole UTC days, from Start up to End. It cannot be undone.
//
// Days are counted by when Arize received each span, not when it started, and
// spans received after the delete are kept. The range cannot include the last
// 7 days. The response has Completed true, empty DeletedSpanIds and
// NotDeletedSpanIds, a nil QueuedForDeletionSpanIds, and one DeletedIntervals
// entry for the range.
//
// req.Project accepts a name or ID; req.Space is required when req.Project is
// a name.
func (c *Client) DeleteByTimeRange(
	ctx context.Context,
	req DeleteByTimeRangeRequest,
) (*DeleteSpans, error) {
	prerelease.Warn("spans.delete_by_time_range", prerelease.Beta)
	if err := validateDeleteDays(req.Start, req.End); err != nil {
		return nil, err
	}
	projectID, err := resolve.FindProjectID(ctx, c.gen, req.Project, req.Space)
	if err != nil {
		return nil, err
	}
	var body generated.DeleteSpansRequest
	if err := body.FromDeleteSpansByTimeRangeRequest(generated.DeleteSpansByTimeRangeRequest{
		ProjectId: projectID,
		StartTime: req.Start.UTC(),
		EndTime:   req.End.UTC(),
	}); err != nil {
		return nil, err
	}
	return c.deleteSpans(ctx, body)
}

func (c *Client) deleteSpans(ctx context.Context, body generated.DeleteSpansRequest) (*DeleteSpans, error) {
	resp, err := c.gen.DeleteSpansWithResponse(ctx, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

func validateDeleteDays(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("%w: Start and End are both required", ErrInvalidDeleteDays)
	}
	if !isUTCMidnight(start) {
		return fmt.Errorf("%w: Start must be exactly 00:00 UTC", ErrInvalidDeleteDays)
	}
	if !isUTCMidnight(end) {
		return fmt.Errorf("%w: End must be exactly 00:00 UTC", ErrInvalidDeleteDays)
	}
	if !start.Before(end) {
		return fmt.Errorf("%w: Start must be before End", ErrInvalidDeleteDays)
	}
	return nil
}

func isUTCMidnight(t time.Time) bool {
	u := t.UTC()
	return u.Equal(time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC))
}

// Annotate writes human annotations to a batch of records. Annotations are
// upserted by annotation config name per record: resubmitting the same config
// name for the same record overwrites the previous value, so retries do not
// create duplicates.
//
// req.Granularity selects what each record's RecordId identifies:
//
//   - GranularitySPAN (default): RecordId is a span ID.
//   - GranularityTRACE: RecordId must be a trace's root span ID; annotating a
//     non-root span is rejected.
//   - GranularitySESSION: RecordId is a session ID. The annotation is written
//     to the root span of the session's earliest trace found within the
//     lookup window.
//
// Up to 1000 records may be annotated per request for GranularitySPAN and
// GranularityTRACE; up to 100 for GranularitySESSION. Records are looked up
// within the configured time window (defaulting to the last 31 days, or 7
// days for GranularitySESSION). If any record in the batch is not found
// within the window, the entire request is rejected.
//
// The write completes synchronously before the function returns (HTTP 202
// Accepted). Visibility in read queries may lag by a short interval.
//
// req.Project accepts a name or ID; req.Space is required when req.Project is
// a name.
func (c *Client) Annotate(
	ctx context.Context,
	req AnnotateRequest,
) error {
	prerelease.Warn("spans.annotate", prerelease.Beta)
	projectID, err := resolve.FindProjectID(ctx, c.gen, req.Project, req.Space)
	if err != nil {
		return err
	}
	body := generated.AnnotateSpansRequest{
		ProjectId:   projectID,
		Annotations: req.Annotations,
		StartTime:   optfields.PtrIfSet(req.Start),
		EndTime:     optfields.PtrIfSet(req.End),
		Granularity: optfields.PtrIfSet(req.Granularity),
	}
	resp, err := c.gen.AnnotateSpansWithResponse(ctx, body)
	if err != nil {
		return err
	}
	return apierrors.CheckResponse(resp.HTTPResponse, resp.Body)
}
