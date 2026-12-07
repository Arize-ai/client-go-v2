package alignment

import "github.com/Arize-ai/client-go-v2/arize/internal/generated"

type (
	// AlignmentTask names a dataset, a judge label column, an annotation
	// column and an alignment function. The dataset, the two columns and the
	// alignment function identify the task; the name does not affect
	// identity.
	AlignmentTask = generated.AlignmentTask

	// AlignmentRun is one score computed with an alignment task for one
	// evaluator version over one dataset version.
	//
	// Score is the fraction of comparable rows on which the evaluator's label
	// and the human annotation agreed, from 0 to 1.
	//
	// A null Score means no row had both a judge label and a human
	// annotation, so nothing was measured. A null Score is not the same as 0:
	// 0 means rows were compared and none agreed. Never treat a null Score as
	// 0. Read Score together with ComparableRowCount: a high Score over a
	// small ComparableRowCount is not meaningful.
	//
	// A FAILED run always has a null Score, a null ComparableRowCount and a
	// FailedReason. It is still a successfully created run, not a request
	// error.
	//
	// Runs are immutable; scoring again creates a new run. Scores are
	// comparable only within one alignment task; a different column pair is
	// a different scale.
	//
	// PredictedEntity is required on create and may be null on reads for
	// older runs that did not record it.
	//
	// In Go, null is a nil pointer: Score, ComparableRowCount, FailedReason
	// and PredictedEntity are pointers so that nil stays distinct from a zero
	// value.
	AlignmentRun = generated.AlignmentRun

	// AlignmentPredictedEntity names the experiment or dataset version that
	// produced the judge labels being scored.
	AlignmentPredictedEntity = generated.AlignmentPredictedEntity

	// AlignmentPredictedEntityType is the kind of entity that produced the
	// judge labels.
	AlignmentPredictedEntityType = generated.AlignmentPredictedEntityType

	// AlignmentFunction is how an alignment task compares a judge label to a
	// human annotation.
	AlignmentFunction = generated.AlignmentFunction

	// AlignmentRunStatus is the status of an alignment run.
	AlignmentRunStatus = generated.TaskRunStatus

	// ListAlignmentTasks is a page of alignment tasks.
	ListAlignmentTasks = generated.ListAlignmentTasksResponse

	// ListAlignmentRuns is a page of alignment runs.
	ListAlignmentRuns = generated.ListAlignmentRunsResponse
)

const (
	AlignmentFunctionExactMatch AlignmentFunction = generated.AlignmentFunctionEXACTMATCH

	AlignmentPredictedEntityTypeDatasetVersion AlignmentPredictedEntityType = generated.AlignmentPredictedEntityTypeDATASETVERSION
	AlignmentPredictedEntityTypeExperiment     AlignmentPredictedEntityType = generated.AlignmentPredictedEntityTypeEXPERIMENT

	AlignmentRunStatusPending          AlignmentRunStatus = generated.TaskRunStatusPENDING
	AlignmentRunStatusRunning          AlignmentRunStatus = generated.TaskRunStatusRUNNING
	AlignmentRunStatusCompleted        AlignmentRunStatus = generated.TaskRunStatusCOMPLETED
	AlignmentRunStatusFailed           AlignmentRunStatus = generated.TaskRunStatusFAILED
	AlignmentRunStatusCancelled        AlignmentRunStatus = generated.TaskRunStatusCANCELLED
	AlignmentRunStatusPartialCompleted AlignmentRunStatus = generated.TaskRunStatusPARTIALCOMPLETED
)

// ListTasksRequest is the request shape for Client.ListTasks.
type ListTasksRequest struct {
	// DatasetID is the ID of the dataset whose alignment tasks to list.
	// Required.
	DatasetID string
	// Limit is the optional maximum number of items to return. When zero, the
	// SDK applies a default of 50.
	Limit int
	// Cursor is the optional opaque pagination cursor returned from a previous
	// response. When empty, results start from the first page.
	Cursor string
}

// CreateTaskRequest describes an alignment task to create or reuse.
//
// Creating a task is an upsert on the (dataset, judge label column,
// annotation column, alignment function) tuple; the name does not affect
// identity. Passing a new name for an existing tuple returns the existing
// task with its original name rather than renaming it.
type CreateTaskRequest struct {
	// DatasetID is the ID of the dataset that contains the labels and
	// annotations. Required.
	DatasetID string
	// Name is the alignment task's name (1-255 characters). Required. Used
	// only when a new task is created.
	Name string
	// JudgeLabelColumn is the dataset column holding the evaluator's labels,
	// e.g. "eval.hallucination.label" for labels already on the dataset, or
	// "output.label" for labels an experiment produces. Required.
	JudgeLabelColumn string
	// AnnotationColumn is the dataset column holding the human annotations to
	// compare against. Required.
	AnnotationColumn string
	// AlignmentFunction is optional. When the zero value, the server uses
	// AlignmentFunctionExactMatch.
	AlignmentFunction AlignmentFunction
}

// GetTaskRequest identifies the alignment task to fetch.
type GetTaskRequest struct {
	// AlignmentTaskID is the ID of the alignment task. Required.
	AlignmentTaskID string
}

// CreateRunRequest describes an alignment run to score.
type CreateRunRequest struct {
	// AlignmentTaskID is the ID of the alignment task that defines the column
	// pair and alignment function. Required.
	AlignmentTaskID string
	// EvaluatorVersionID is the ID of the evaluator version to score. The
	// caller needs update access to the evaluator that owns it. Required.
	EvaluatorVersionID string
	// DatasetVersionID is the ID of the dataset version to score over. Must
	// belong to the alignment task's dataset. Required.
	DatasetVersionID string
	// PredictedEntity is the experiment or dataset version that produced the
	// judge labels. Required.
	PredictedEntity AlignmentPredictedEntity
}

// ListRunsRequest is the request shape for Client.ListRuns.
type ListRunsRequest struct {
	// AlignmentTaskID is the ID of the alignment task whose runs to list.
	// Required.
	AlignmentTaskID string
	// EvaluatorID, when non-empty, filters to runs that scored a version of
	// this evaluator. Keep EvaluatorID identical across a pagination
	// sequence: a cursor records only a position, so changing the filter
	// mid-sequence silently returns the new filter's results.
	EvaluatorID string
	// Limit is the optional maximum number of items to return. When zero, the
	// SDK applies a default of 50.
	Limit int
	// Cursor is the optional opaque pagination cursor returned from a previous
	// response. When empty, results start from the first page.
	Cursor string
}
