// Package main demonstrates how to use the alignment subclient of the Arize Go SDK v2.
//
// Run with: ARIZE_API_KEY=<key> go run ./examples/alignment
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/alignment"
)

func main() {
	client, err := arize.NewClient(arize.Config{})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}
	ctx := context.Background()

	// Edit these to match your account before running. All are IDs.
	const (
		datasetID          = "RGF0YXNldDox"
		datasetVersionID   = "RGF0YXNldFZlcnNpb246MQ=="
		evaluatorID        = "RXZhbHVhdG9yOjE="
		evaluatorVersionID = "RXZhbHVhdG9yVmVyc2lvbjox"
	)

	listTasks(ctx, client, datasetID)

	task := createTask(ctx, client, datasetID)
	getTask(ctx, client, task.Id)
	createRun(ctx, client, task.Id, evaluatorVersionID, datasetVersionID)
	listRuns(ctx, client, task.Id, evaluatorID)
}

func listTasks(ctx context.Context, client *arize.Client, datasetID string) {
	resp, err := client.Alignment.ListTasks(ctx, alignment.ListTasksRequest{DatasetID: datasetID, Limit: 25})
	if err != nil {
		log.Fatalf("list alignment tasks: %v", err)
	}
	for _, tk := range resp.AlignmentTasks {
		fmt.Printf("  %s\t%s\t%s vs %s\n", tk.Id, tk.Name, tk.JudgeLabelColumn, tk.AnnotationColumn)
	}
	if resp.Pagination.HasMore {
		fmt.Println("  (more pages — pass NextCursor as Cursor in the next ListTasksRequest)")
	}
}

// createTask is an upsert: calling it again with the same columns returns the
// existing task, keeping its original name.
func createTask(ctx context.Context, client *arize.Client, datasetID string) *alignment.AlignmentTask {
	tk, err := client.Alignment.CreateTask(ctx, alignment.CreateTaskRequest{
		DatasetID:        datasetID,
		Name:             "Hallucination judge alignment",
		JudgeLabelColumn: "eval.hallucination.label",
		AnnotationColumn: "annotation.hallucination.label",
	})
	if err != nil {
		log.Fatalf("create alignment task: %v", err)
	}
	fmt.Printf("alignment task %s (%s)\n", tk.Name, tk.Id)
	return tk
}

func getTask(ctx context.Context, client *arize.Client, taskID string) {
	tk, err := client.Alignment.GetTask(ctx, alignment.GetTaskRequest{AlignmentTaskID: taskID})
	if err != nil {
		var nfe *arize.NotFoundError
		if errors.As(err, &nfe) {
			fmt.Printf("alignment task %q not found\n", taskID)
			return
		}
		log.Fatalf("get alignment task: %v", err)
	}
	fmt.Printf("found alignment task %s (%s)\n", tk.Name, tk.Id)
}

func createRun(ctx context.Context, client *arize.Client, taskID, evaluatorVersionID, datasetVersionID string) {
	run, err := client.Alignment.CreateRun(ctx, alignment.CreateRunRequest{
		AlignmentTaskID:    taskID,
		EvaluatorVersionID: evaluatorVersionID,
		DatasetVersionID:   datasetVersionID,
		PredictedEntity: alignment.AlignmentPredictedEntity{
			Id:         datasetVersionID,
			EntityType: alignment.AlignmentPredictedEntityTypeDatasetVersion,
		},
	})
	if err != nil {
		log.Fatalf("create alignment run: %v", err)
	}
	printRun(run)
}

// listRuns keeps EvaluatorID the same on every page; a cursor does not
// remember the filter.
func listRuns(ctx context.Context, client *arize.Client, taskID, evaluatorID string) {
	req := alignment.ListRunsRequest{AlignmentTaskID: taskID, EvaluatorID: evaluatorID, Limit: 25}
	for {
		resp, err := client.Alignment.ListRuns(ctx, req)
		if err != nil {
			log.Fatalf("list alignment runs: %v", err)
		}
		for i := range resp.AlignmentRuns {
			printRun(&resp.AlignmentRuns[i])
		}
		if !resp.Pagination.HasMore || resp.Pagination.NextCursor == nil {
			return
		}
		req.Cursor = *resp.Pagination.NextCursor
	}
}

func printRun(run *alignment.AlignmentRun) {
	switch {
	case run.Status == alignment.AlignmentRunStatusFailed:
		reason := ""
		if run.FailedReason != nil {
			reason = *run.FailedReason
		}
		fmt.Printf("  run %s failed: %s\n", run.Id, reason)
	case run.Score == nil:
		fmt.Printf("  run %s: no comparable rows\n", run.Id)
	default:
		fmt.Printf("  run %s: score %.2f over %d rows\n", run.Id, *run.Score, *run.ComparableRowCount)
	}
}
