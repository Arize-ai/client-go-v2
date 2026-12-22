<p align="center">
  <a href="https://arize.com/ax">
    <img src="https://storage.googleapis.com/arize-assets/arize-logo-white.jpg" width="600" />
  </a>
  <br/>
  <a target="_blank" href="https://pkg.go.dev/github.com/Arize-ai/client-go-v2">
    <img src="https://pkg.go.dev/badge/github.com/Arize-ai/client-go-v2.svg" alt="Go Reference">
  </a>
  <a target="_blank" href="https://pkg.go.dev/github.com/Arize-ai/client-go-v2">
    <img src="https://img.shields.io/github/go-mod/go-version/Arize-ai/client-go-v2?label=go">
  </a>
  <a target="_blank" href="https://arize-ai.slack.com/join/shared_invite/zt-2w57bhem8-hq24MB6u7yE_ZF_ilOYSBw#/shared-invite/email">
    <img src="https://img.shields.io/badge/slack-@arize-blue.svg?logo=slack">
  </a>
</p>

---

# Table of Contents <!-- omit in toc -->

- [Overview](#overview)
- [Status](#status)
- [Installation](#installation)
  - [Migrating from the Legacy Go Client](#migrating-from-the-legacy-go-client)
- [Usage](#usage)
  - [Constructing a Client](#constructing-a-client)
  - [Regions](#regions)
  - [Endpoint Overrides](#endpoint-overrides)
  - [Client Certificates (mTLS)](#client-certificates-mtls)
  - [Error Handling](#error-handling)
  - [Operations on Spaces](#operations-on-spaces)
    - [List Spaces](#list-spaces)
    - [Get a Space](#get-a-space)
    - [Create a Space](#create-a-space)
    - [Update a Space](#update-a-space)
    - [Delete a Space](#delete-a-space)
    - [Add a Space Member](#add-a-space-member)
    - [Remove a Space Member](#remove-a-space-member)
  - [Operations on Projects](#operations-on-projects)
    - [List Projects](#list-projects)
    - [Get a Project](#get-a-project)
    - [Create a Project](#create-a-project)
    - [Update a Project](#update-a-project)
    - [Delete a Project](#delete-a-project)
  - [Operations on Spans](#operations-on-spans)
    - [List Spans](#list-spans)
    - [Delete Spans by ID](#delete-spans-by-id)
    - [Delete Spans by Time Range](#delete-spans-by-time-range)
    - [Annotate Spans](#annotate-spans)
  - [Operations on Traces](#operations-on-traces)
    - [List Traces](#list-traces)
  - [Operations on Datasets](#operations-on-datasets)
    - [List Datasets](#list-datasets)
    - [Get a Dataset](#get-a-dataset)
    - [Create a Dataset](#create-a-dataset)
    - [Update a Dataset](#update-a-dataset)
    - [Delete a Dataset](#delete-a-dataset)
    - [List Examples](#list-examples)
    - [Append Examples](#append-examples)
    - [Update Examples](#update-examples)
    - [Delete Examples](#delete-examples)
    - [Annotate Examples](#annotate-examples)
  - [Operations on Experiments](#operations-on-experiments)
    - [List Experiments](#list-experiments)
    - [Get an Experiment](#get-an-experiment)
    - [Create an Experiment](#create-an-experiment)
    - [Delete an Experiment](#delete-an-experiment)
    - [List Runs](#list-runs)
    - [Append Runs](#append-runs)
  - [Operations on Prompts](#operations-on-prompts)
    - [List Prompts](#list-prompts)
    - [Get a Prompt](#get-a-prompt)
    - [Create a Prompt](#create-a-prompt)
    - [Update a Prompt](#update-a-prompt)
    - [Delete a Prompt](#delete-a-prompt)
    - [List Versions](#list-versions)
    - [Create a Version](#create-a-version)
    - [Get a Version](#get-a-version)
    - [Get a Version by Label](#get-a-version-by-label)
    - [Set Version Labels](#set-version-labels)
    - [Delete a Version Label](#delete-a-version-label)
  - [Operations on Evaluators](#operations-on-evaluators)
    - [List Evaluators](#list-evaluators)
    - [List Evaluator Templates](#list-evaluator-templates)
    - [Get an Evaluator](#get-an-evaluator)
    - [Create a Template Evaluator](#create-a-template-evaluator)
    - [Create a Code Evaluator](#create-a-code-evaluator)
    - [Create a Remote Evaluator](#create-a-remote-evaluator)
    - [Create a Decision Judge Evaluator](#create-a-decision-judge-evaluator)
    - [Update an Evaluator](#update-an-evaluator)
    - [Delete an Evaluator](#delete-an-evaluator)
    - [List Versions](#list-versions-1)
    - [Create a Template Version](#create-a-template-version)
    - [Create a Code Version](#create-a-code-version)
    - [Create a Remote Version](#create-a-remote-version)
    - [Create a Decision Judge Version](#create-a-decision-judge-version)
    - [Get a Version](#get-a-version-1)
    - [Delete Versions](#delete-versions)
  - [Operations on Annotation Configs](#operations-on-annotation-configs)
    - [List Annotation Configs](#list-annotation-configs)
    - [Get an Annotation Config](#get-an-annotation-config)
    - [Create an Annotation Config](#create-an-annotation-config)
    - [Update an Annotation Config](#update-an-annotation-config)
    - [Delete an Annotation Config](#delete-an-annotation-config)
  - [Operations on Integrations](#operations-on-integrations)
    - [List Integrations](#list-integrations)
    - [Get an Integration](#get-an-integration)
    - [Test a Saved LLM Integration](#test-a-saved-llm-integration)
    - [Create an LLM Integration](#create-an-llm-integration)
    - [Create a Decision Judge Integration](#create-a-decision-judge-integration)
    - [Create an Agent Integration](#create-an-agent-integration)
    - [Manage a Remote Evaluator Integration](#manage-a-remote-evaluator-integration)
    - [Update an Integration](#update-an-integration)
    - [Delete an Integration](#delete-an-integration)
  - [Operations on Organizations](#operations-on-organizations)
    - [List Organizations](#list-organizations)
    - [Get an Organization](#get-an-organization)
    - [Create an Organization](#create-an-organization)
    - [Update an Organization](#update-an-organization)
    - [Delete an Organization](#delete-an-organization)
    - [Add a User](#add-a-user)
    - [Remove a User](#remove-a-user)
  - [Operations on Roles](#operations-on-roles)
    - [List Roles](#list-roles)
    - [Get a Role](#get-a-role)
    - [Create a Role](#create-a-role)
    - [Update a Role](#update-a-role)
    - [Delete a Role](#delete-a-role)
  - [Operations on Role Bindings](#operations-on-role-bindings)
    - [Get a Role Binding](#get-a-role-binding)
    - [Create a Role Binding](#create-a-role-binding)
    - [Update a Role Binding](#update-a-role-binding)
    - [Delete a Role Binding](#delete-a-role-binding)
  - [Operations on API Keys](#operations-on-api-keys)
    - [List API Keys](#list-api-keys)
    - [Create an API Key](#create-an-api-key)
    - [Create a Service Key](#create-a-service-key)
    - [Refresh an API Key](#refresh-an-api-key)
    - [Revoke an API Key](#revoke-an-api-key)
  - [Operations on Resource Restrictions](#operations-on-resource-restrictions)
    - [List Resource Restrictions](#list-resource-restrictions)
    - [Restrict a Resource](#restrict-a-resource)
    - [Unrestrict a Resource](#unrestrict-a-resource)
  - [Operations on Annotation Queues](#operations-on-annotation-queues)
    - [List Annotation Queues](#list-annotation-queues)
    - [Get an Annotation Queue](#get-an-annotation-queue)
    - [Create an Annotation Queue](#create-an-annotation-queue)
    - [Add Records to a Queue](#add-records-to-a-queue)
    - [Annotate a Record](#annotate-a-record)
    - [Update an Annotation Queue](#update-an-annotation-queue)
    - [Delete an Annotation Queue](#delete-an-annotation-queue)
  - [Operations on Users](#operations-on-users)
    - [List Users](#list-users)
    - [Get a User](#get-a-user)
    - [Create a User](#create-a-user)
    - [Update a User](#update-a-user)
    - [Delete a User](#delete-a-user)
    - [Bulk Delete Users](#bulk-delete-users)
    - [Resend an Invitation](#resend-an-invitation)
    - [Reset a Password](#reset-a-password)
  - [Operations on Tasks](#operations-on-tasks)
    - [List Tasks](#list-tasks)
    - [Get a Task](#get-a-task)
    - [Create an Evaluation Task](#create-an-evaluation-task)
    - [Create a Decision Judge Evaluation Task](#create-a-decision-judge-evaluation-task)
    - [Create a Run-Experiment Task](#create-a-run-experiment-task)
    - [Update a Task](#update-a-task)
    - [Delete a Task](#delete-a-task)
    - [Trigger a Run](#trigger-a-run)
    - [List Task Runs](#list-task-runs)
    - [Get a Run](#get-a-run)
    - [Cancel a Run](#cancel-a-run)
    - [Wait for a Run](#wait-for-a-run)
- [SDK Configuration](#sdk-configuration)
  - [Environment Variables](#environment-variables)
  - [TLS Verification](#tls-verification)
  - [HTTP Timeout](#http-timeout)
  - [Local Directory and Caching](#local-directory-and-caching)
- [Community](#community)

# Overview

A helper package to interact with Arize AI APIs from Go.

Arize is an AI engineering platform. It helps engineers develop, evaluate, and observe AI applications and agents.

Arize has both Enterprise and OSS products to support this goal:

- [Arize AX](https://arize.com/) — an enterprise AI engineering platform from development to production, with an embedded AI Copilot
- [Phoenix](https://github.com/Arize-ai/phoenix) — a lightweight, open-source project for tracing, prompt engineering, and evaluation
- [OpenInference](https://github.com/Arize-ai/openinference) — an open-source instrumentation package to trace LLM applications across models and frameworks

We log over 1 trillion inferences and spans, 10 million evaluation runs, and 2 million OSS downloads every month.

# Status

> **Pre-release (`v0.x.y`).** The public API surface is unstable and may change without notice until the first `v1.0.0` release. Calls to alpha and beta endpoints log a one-time pre-release warning.

The Go SDK v2 currently exposes the following surface area:

- **Client construction** with environment-aware configuration, region resolution, and on-prem endpoint overrides.
- **Typed HTTP errors** matchable via `errors.As` (`BadRequestError`, `UnauthorizedError`, `NotFoundError`, …).
- Resource subclients on `*arize.Client`:
  - **Spaces** — list, get, create, update, delete, and manage memberships.
  - **Projects** — list, get, create, update, delete.
  - **Spans** — list, delete, and annotate spans.
  - **Traces** — list traces (a trace is returned when any of its spans matches the filter).
  - **Datasets** — list, get, create, update, delete, and manage examples.
  - **Experiments** — list, get, create, delete, and list their runs.
  - **Prompts** — list, get, create, update, delete, and manage versions and labels.
  - **Evaluators** — list, get, create, update, delete, and manage versions.
  - **Annotation Configs** — list, get, create, delete.
  - **Integrations** — list, get, create, update, delete, and test saved LLM integrations.
  - **Organizations** — list, get, create, update, delete, and manage memberships.
  - **Roles** & **Role Bindings** — manage RBAC roles and their bindings.
  - **API Keys** — list, create, create service keys, refresh, revoke.
  - **Resource Restrictions** — list, restrict, and unrestrict access to Arize resources.
  - **Annotation Queues** — list, get, create, update, delete, add records, and annotate.
  - **Users** — list, get, create, update, delete, bulk delete, resend invitations, and reset passwords.
  - **Tasks** — list, get, create, update, delete, and trigger, list, poll, and cancel their runs.

Additional resource domains will be added incrementally.

Runnable, end-to-end programs for every subclient live in [`examples/`](./examples).

# Installation

```bash
go get github.com/Arize-ai/client-go-v2@latest
```

Module path:

```
github.com/Arize-ai/client-go-v2
```

Package documentation is available at [pkg.go.dev/github.com/Arize-ai/client-go-v2](https://pkg.go.dev/github.com/Arize-ai/client-go-v2).

## Migrating from the Legacy Go Client

The legacy `client_golang` package lives at [Arize-ai/client-go-v1](https://github.com/Arize-ai/client-go-v1). It is in maintenance mode — new feature work targets `v2`. The v2 surface is REST-based and intentionally diverges from v1; treat the move as a port rather than a drop-in upgrade.

# Usage

## Constructing a Client

The client reads its API key from `Config.APIKey` or the `ARIZE_API_KEY` environment variable. All other fields fall back to environment variables and then to documented defaults during `Resolve()`.

```go
package main

import (
    "context"
    "log"

    "github.com/Arize-ai/client-go-v2/arize"
)

func main() {
    client, err := arize.NewClient(arize.Config{
        APIKey: "<your-api-key>", // or set ARIZE_API_KEY
    })
    if err != nil {
        log.Fatal(err)
    }

    _ = context.Background()
    _ = client
}
```

`NewClient` resolves the config (applies env vars and defaults), validates it, and returns an error if anything is missing or inconsistent. Common sentinel errors:

```go
if errors.Is(err, arize.ErrMissingAPIKey)             { /* APIKey unset */ }
if errors.Is(err, arize.ErrMultipleEndpointOverrides) { /* Region + SingleHost + BaseDomain conflict */ }
```

## Regions

Set `Config.Region` (or the `ARIZE_REGION` env var) to route the client at a specific Arize deployment region. Known regions:

| Public constant | Value | Identifier alias |
| --- | --- | --- |
| `RegionUS` | `us-central-1a` | `RegionUSCentral` |
| `RegionEU` | `eu-west-1a` | `RegionEUWest` |
| `RegionCA` | `ca-central-1a` | `RegionCACentral` |

`Config.Region` and `ARIZE_REGION` also accept `US`, `EU`, and `CA` without case sensitivity. The default uses the normal US GCP deployment. Choose the region where your account is hosted. The unfinished AWS US East deployment is not supported; `us-east-1b` and `us-east-1` are rejected.

```go
client, err := arize.NewClient(arize.Config{
    APIKey: "<your-api-key>",
    Region: arize.RegionEU,
})
```

To inspect the endpoints a region resolves to without constructing a client:

```go
endpoints, ok := arize.RegionEndpointsFor(arize.RegionEUWest)
// endpoints.APIHost == "api.eu-west-1a.arize.com"
```

## Endpoint Overrides

For on-prem deployments, use **one** of the following override fields. Setting more than one returns `arize.ErrMultipleEndpointOverrides` from `Validate()`.

```go
// 1. Base domain — derives api.<domain>, otlp.<domain>, flight.<domain>
client, _ := arize.NewClient(arize.Config{
    APIKey:     "<your-api-key>",
    BaseDomain: "arize.example.com",
})

// 2. Single host — points API, OTLP, and Flight at the same host
client, _ = arize.NewClient(arize.Config{
    APIKey:     "<your-api-key>",
    SingleHost: "arize.internal",
    SinglePort: 8443, // optional; rewrites FlightPort
})

// 3. Explicit per-component host/scheme
client, _ = arize.NewClient(arize.Config{
    APIKey:    "<your-api-key>",
    APIHost:   "arize.internal:8080",
    APIScheme: "http",
})
```

## Client Certificates (mTLS)

If your Arize endpoint sits behind an ingress that requires mutual TLS, give the client a PEM certificate file and its PEM private key file. Set both fields, or both env vars. Setting only one returns `arize.ErrIncompleteClientCert`.

```go
client, err := arize.NewClient(arize.Config{
    APIKey:     "<your-api-key>",
    BaseDomain: "arize.example.com",
    ClientCert: "/etc/arize/client.crt", // or ARIZE_CLIENT_CERT
    ClientKey:  "/etc/arize/client.key", // or ARIZE_CLIENT_KEY
    SSLCACert:  "/etc/arize/ca.crt",     // optional: CA that signed the server certificate
})
```

- Both values are **file paths**, not PEM content. The certificate file may include the intermediate chain.
- The private key must be unencrypted. Encrypted keys return an error.
- The client logs a warning if the key file is accessible by group or others. Use `chmod 600`.
- When neither field is set, the client does not present a certificate.

## Error Handling

All HTTP errors implement `error` and embed `arize.APIError`. Match on a specific status class with `errors.As`:

```go
import "errors"

err := client.ResourceRestrictions.Unrestrict(ctx, resourcerestrictions.UnrestrictRequest{ResourceID: "nonexistent"})

var nfe *arize.NotFoundError
if errors.As(err, &nfe) {
    // HTTP 404 — handle the missing-resource case
}

var apiErr *arize.APIError
if errors.As(err, &apiErr) {
    // Any HTTP error — read apiErr.StatusCode, apiErr.Body, etc.
}
```

Available typed errors: `BadRequestError`, `UnauthorizedError`, `ForbiddenError`, `NotFoundError`, `ConflictError`, `RateLimitError`, `ServerError`. Compare with `errors.Is` / `errors.As`, never with `==` — wrapping with `fmt.Errorf("...: %w", err)` breaks direct comparison.

Every method takes `(ctx context.Context, req XRequest)` — path identifiers, body fields, and query
params all live on `req`. Fields named for a bare resource (`Space`, `Project`, `Organization`, …) accept
**either a name or an ID**; the SDK resolves them internally. ID-only fields use the `<Resource>ID` suffix.
The snippets below assume `ctx` and `client` are in scope and the matching subclient package is imported
(e.g. `import "github.com/Arize-ai/client-go-v2/arize/spaces"`). Each subclient has a full runnable
program in [`examples/`](./examples).

## Operations on Spaces

Use `client.Spaces` to manage spaces (containers for projects, datasets, …) and their
memberships. `Organization` accepts a name or ID.

Space responses from list, get, create, and update include `OrganizationId`,
the ID of the parent organization, when the server supports this field.
Older server versions may omit it.

A full runnable example lives in [`examples/spaces`](./examples/spaces).

### List Spaces

```go
resp, err := client.Spaces.List(ctx, spaces.ListRequest{
    Organization: "<org-id-or-name>",
    Limit:        25,
})
```

Omit `Organization` to list accessible spaces from all organizations. The SDK
sends the resolved organization ID as the REST query parameter `org_id`.

### Get a Space

```go
space, err := client.Spaces.Get(ctx, spaces.GetRequest{Space: "<space-id-or-name>"})
```

### Create a Space

```go
space, err := client.Spaces.Create(ctx, spaces.CreateRequest{
    Name:         "my-space",
    Organization: "<org-id-or-name>", // accepts a name or ID
    Description:  "optional",
    IsPrivate:    true, // omit or set false for a public space (default)
})
```

Private spaces are visible only to their members and account/org/space admins.
A warning is logged when `IsPrivate: true` to remind you to add members before
the space becomes inaccessible to other users.

### Update a Space

Patch semantics: nil fields are preserved.

```go
newName := "renamed-space"
isPrivate := false // set to true to make the space private
space, err := client.Spaces.Update(ctx, spaces.UpdateRequest{
    Space:     "<space-id-or-name>",
    Name:      &newName,
    IsPrivate: &isPrivate, // nil preserves the current visibility
})
```

### Delete a Space

Irreversible — removes all child resources.

```go
err := client.Spaces.Delete(ctx, spaces.DeleteRequest{Space: "<space-id>"})
```

### Add a Space Member

Build the role with `AssignPredefinedRole` or `AssignCustomRole`.

```go
m, err := client.Spaces.AddUser(ctx, spaces.AddUserRequest{
    Space: "<space-id>", UserID: "<user-id>",
    Role:  spaces.AssignPredefinedRole(spaces.UserSpaceRoleMember),
})
```

### List Space Members

```go
page, err := client.Spaces.ListUsers(ctx, spaces.ListUsersRequest{Space: "<space-id>"})
```

Pages can be shorter than the requested limit; follow `Pagination.HasMore` and
`Pagination.NextCursor` to fetch all results.
Results are ordered by creation time, oldest first, with user ID as a tiebreaker.
The opaque pagination cursor tracks both values.

### Remove a Space Member

```go
err := client.Spaces.RemoveUser(ctx, spaces.RemoveUserRequest{Space: "<space-id>", UserID: "<user-id>"})
```

## Operations on Projects

Use `client.Projects` to manage projects, which are namespaces for organizing tracing
data. `Space` is required when `Project` is a name.

A full runnable example lives in [`examples/projects`](./examples/projects).

### List Projects

```go
resp, err := client.Projects.List(ctx, projects.ListRequest{
    Space:       "<space-id-or-name>", // optional filter
    Name:        "prod",               // optional substring filter
    Limit:       50,
    ProjectType: projects.ProjectTypeHarness, // optional type filter
})
```

### Get a Project

```go
proj, err := client.Projects.Get(ctx, projects.GetRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>", // required when Project is a name
})
```

### Create a Project

```go
proj, err := client.Projects.Create(ctx, projects.CreateRequest{
    Name:  "my-project", // must be unique within the space
    Space: "<space-id-or-name>",
})
```

### Update a Project

```go
proj, err := client.Projects.Update(ctx, projects.UpdateRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>",
    Name:    "renamed-project",
})
```

### Delete a Project

```go
err := client.Projects.Delete(ctx, projects.DeleteRequest{Project: "<project-id-or-name>", Space: "<space-id-or-name>"})
```

## Operations on Spans

Use `client.Spans` to list, delete, and annotate spans. `List` is a POST under the hood
(the filter DSL can be too large for a query string), so its body fields (project,
time range, filter) and query params (limit, cursor) are flattened into one
`ListRequest`.

A full runnable example lives in [`examples/spans`](./examples/spans).

### List Spans

Name-or-ID `Project`, optional time range, filter DSL, and column projection.
Set either `IncludedColumns` to return only selected columns, or
`ExcludedColumns` to omit selected columns. The two fields are mutually
exclusive. Fixed span fields are always returned. Set `TruncateStringLength`
to shorten long string values inside each span's `attributes` object. Strings
longer than the limit are cut and end with `…`, which counts toward the limit.
Only `attributes` string values are affected; span IDs, names, status,
timestamps, annotations, evaluations, and events are not truncated.

```go
resp, err := client.Spans.List(ctx, spans.ListRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>", // required when Project is a name
    End:     time.Now(),
    Filter:  "status_code = 'ERROR'",
    IncludedColumns: []string{
        "attributes.llm.model_name",
        "eval.hallucination.score",
    },
    Limit:   50,
})
```

To return most columns but skip a large column, use `ExcludedColumns` instead:

```go
resp, err := client.Spans.List(ctx, spans.ListRequest{
    Project:              "<project-id-or-name>",
    Space:                "<space-id-or-name>",
    ExcludedColumns:      []string{"attributes.embedding.vectors"},
    TruncateStringLength: 200,
})
```

### Delete Spans by ID

`DeleteByIDs` permanently deletes up to 5000 spans from the last two years by ID.
Spans from the last 30 days are deleted during the call. Older spans are
queued, and a daily background run deletes them; retrying queued IDs does not
speed this up. When `Completed` is true, each requested ID is in exactly one of
`DeletedSpanIds`, `QueuedForDeletionSpanIds` or `NotDeletedSpanIds`. If
`Completed` is false, retry, or send fewer IDs per request.

```go
resp, err := client.Spans.DeleteByIDs(ctx, spans.DeleteByIDsRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>",
    SpanIDs: []string{"span-1", "span-2"},
})
```

### Delete Spans by Time Range

`DeleteByTimeRange` permanently deletes every span in whole UTC days. Set
`Start` and `End` to exactly 00:00 UTC. `Start` is inclusive and `End` is
exclusive, so the example below deletes January 1 through January 7. Days are
counted by when Arize received each span, not when it started, and spans
received after the delete are kept. The range cannot include the last 7 days, and you need
permission to delete the project. The response lists the deleted range in
`DeletedIntervals`. This cannot be undone.

```go
resp, err := client.Spans.DeleteByTimeRange(ctx, spans.DeleteByTimeRangeRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>",
    Start:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
    End:     time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC),
})
```

### Annotate Spans

Up to 1000 records per call (100 for `GranularitySESSION`); re-submitting the same config name overwrites (no duplicates).

`Granularity` selects what each `RecordId` identifies: a span (`GranularitySPAN`, the default), a trace's root span (`GranularityTRACE`), or a session (`GranularitySESSION`, written to the root span of the session's earliest trace).

```go
err := client.Spans.Annotate(ctx, spans.AnnotateRequest{
    Project:     "<project-id-or-name>",
    Space:       "<space-id-or-name>",
    Annotations: []spans.AnnotateRecordInput{ /* RecordId + AnnotationInput values */ },
    Granularity: spans.GranularitySESSION, // optional; defaults to GranularitySPAN
})
```

## Operations on Traces

Use `client.Traces` to manage traces. `Space` is required when `Project` is a name.

A full runnable example lives in [`examples/traces`](./examples/traces).

### List Traces

Name-or-ID `Project`, optional time range and filter DSL, opaque cursor pagination.

```go
resp, err := client.Traces.List(ctx, traces.ListRequest{
    Project: "<project-id-or-name>",
    Space:   "<space-id-or-name>", // required when Project is a name
    End:     time.Now(),
    Filter:  "status_code = 'ERROR'",
    Limit:   50,
})
```

## Operations on Datasets

Use `client.Datasets` to manage datasets and their examples. `Space` is required when
`Dataset` is a name. Each example is an arbitrary set of user-defined fields.

A full runnable example lives in [`examples/datasets`](./examples/datasets).

### List Datasets

```go
resp, err := client.Datasets.List(ctx, datasets.ListRequest{Space: "<space-id-or-name>", Limit: 25})
```

### Get a Dataset

```go
ds, err := client.Datasets.Get(ctx, datasets.GetRequest{Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>"})
```

### Create a Dataset

At least one example is required (empty returns `datasets.ErrNoExamples`).

```go
ds, err := client.Datasets.Create(ctx, datasets.CreateRequest{
    Name:  "my-dataset",
    Space: "<space-id-or-name>",
    Examples: []datasets.CreateDatasetExampleInput{
        {"input": "What is Arize?", "output": "An AI observability platform."},
    },
})
```

### Update a Dataset

```go
ds, err := client.Datasets.Update(ctx, datasets.UpdateRequest{Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>", Name: "renamed"})
```

### Delete a Dataset

```go
err := client.Datasets.Delete(ctx, datasets.DeleteRequest{Dataset: "<dataset-id>"})
```

### List Examples

Lists the examples of a dataset. `Filter` is an optional SQL-like expression over example fields for complex queries.

```go
ex, err := client.Datasets.ListExamples(ctx, datasets.ListExamplesRequest{Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>", Limit: 50})

ex, err = client.Datasets.ListExamples(ctx, datasets.ListExamplesRequest{
    Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>",
    Filter: "input = 'What is Arize?'",
    Limit:  50,
})
```

### Append Examples

Appends to the latest dataset version.

```go
ins, err := client.Datasets.AppendExamples(ctx, datasets.AppendExamplesRequest{
    Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>",
    Examples: []datasets.CreateDatasetExampleInput{{"input": "q", "output": "a"}},
})
```

### Update Examples

Updates existing examples by ID. Set `NewVersion` to capture the update as a
new dataset version; leave it empty to update the selected version in place.

```go
example := datasets.UpdateDatasetExampleInput{Id: "<example-id>"}
example.Set("input", "updated")

resp, err := client.Datasets.UpdateExamples(ctx, datasets.UpdateDatasetExamplesRequest{
    Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>",
    DatasetVersionID: "<dataset-version-id>",
    Examples:         []datasets.UpdateDatasetExampleInput{example},
    NewVersion:       "v2",
})
```

### Delete Examples

Removes examples from a specific dataset version. The delete is partial-tolerant:
the result reports `DeletedExampleIds` and `NotDeletedExampleIds`, and a false
`Completed` means the full request should be retried (the operation is idempotent).

```go
resp, err := client.Datasets.DeleteExamples(ctx, datasets.DeleteExamplesRequest{
    Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>",
    DatasetVersionID: "<dataset-version-id>",
    ExampleIDs:       []string{"<example-id>"},
})
```

### Annotate Examples

```go
err := client.Datasets.AnnotateExamples(ctx, datasets.AnnotateExamplesRequest{
    Dataset: "<dataset-id-or-name>", Space: "<space-id-or-name>",
    Annotations: []datasets.AnnotateRecordInput{ /* RecordId + AnnotationInput values */ },
})
```

## Operations on Experiments

Use `client.Experiments` to manage experiments — a named set of task runs over a dataset,
optionally carrying evaluator results. `Dataset` is required to create or resolve an
experiment by name; `Space` is required when `Dataset` is itself a name. On `Create`,
each run is a row of user-named columns: `TaskFields` names the example-ID and output
columns, and `EvaluatorColumns` remaps evaluator result columns to the wire format.

A full runnable example lives in [`examples/experiments`](./examples/experiments).

### List Experiments

```go
resp, err := client.Experiments.List(ctx, experiments.ListRequest{
    Dataset: "<dataset-id-or-name>", // optional filter
    Space:   "<space-id-or-name>",   // required when Dataset is a name
    Limit:   25,
})
```

### Get an Experiment

```go
exp, err := client.Experiments.Get(ctx, experiments.GetRequest{
    Experiment: "<experiment-id-or-name>",
    Dataset:    "<dataset-id-or-name>", // required when Experiment is a name
    Space:      "<space-id-or-name>",   // required when Dataset is also a name
})
```

### Create an Experiment

Each run maps your column names to the wire format via `TaskFields` (required) and
`EvaluatorColumns` (optional). Non-string outputs are JSON-encoded automatically.

```go
exp, err := client.Experiments.Create(ctx, experiments.CreateRequest{
    Dataset: "<dataset-id-or-name>",
    Space:   "<space-id-or-name>", // required when Dataset is a name
    Name:    "my-experiment",
    Runs: []map[string]any{
        {"example_id": "ex-1", "answer": "Paris", "relevance_score": 0.9, "relevance_label": "relevant"},
    },
    TaskFields: experiments.TaskFields{ExampleID: "example_id", Output: "answer"},
    EvaluatorColumns: map[string]experiments.EvaluatorFields{
        "relevance": {Score: "relevance_score", Label: "relevance_label"},
    },
})
```

### Delete an Experiment

```go
err := client.Experiments.Delete(ctx, experiments.DeleteRequest{Experiment: "<experiment-id>"})
```

### List Runs

Optionally narrow the results with an SQL-like filter over `id`, `output`, `example_id`, custom run columns, and `eval.<name>.*` / `annotation.<name>.*` fields. Limit defaults to 50 (max 500); page through results with `Cursor` from `Pagination.NextCursor`, keeping `Filter` unchanged between pages.

```go
runs, err := client.Experiments.ListRuns(ctx, experiments.ListRunsRequest{
    Experiment: "<experiment-id-or-name>",
    Dataset:    "<dataset-id-or-name>", // required when Experiment is a name
    Space:      "<space-id-or-name>",   // required when Dataset is also a name
    Limit:      50,
})

filter := "eval.correctness.score < 0.8"
filtered, err := client.Experiments.ListRuns(ctx, experiments.ListRunsRequest{
    Experiment: "<experiment-id-or-name>",
    Dataset:    "<dataset-id-or-name>", // required when Experiment is a name
    Space:      "<space-id-or-name>",   // required when Dataset is also a name
    Filter:     filter,
    Limit:      50,
})
```

### Append Runs

Append between 1 and 1000 new runs to an existing experiment. Each run must include `ExampleId` (the ID of an example from the experiment's dataset) and `Output`; additional user-defined fields go in `AdditionalProperties`. The response includes the updated experiment and the generated run IDs in input order.

```go
result, err := client.Experiments.AppendRuns(ctx, experiments.AppendRunsRequest{
    ExperimentID: "<experiment-id>",
    ExperimentRuns: []experiments.ExperimentRunInput{
        {ExampleId: "example-1", Output: "An AI observability platform."},
        {ExampleId: "example-2", Output: "A unit of work in a trace."},
    },
})
```

## Operations on Prompts

Use `client.Prompts` to manage prompts, their versions, and version labels. `Space` is
required when `Prompt` is a name; version-by-ID and label operations take a strict
`VersionID`.

A full runnable example lives in [`examples/prompts`](./examples/prompts).

### List Prompts

```go
resp, err := client.Prompts.List(ctx, prompts.ListRequest{Limit: 25})
```

### Get a Prompt

`Get` accepts an optional `VersionID` or `Label` to pin a version.

```go
p, err := client.Prompts.Get(ctx, prompts.GetRequest{Prompt: "<prompt-id-or-name>", Space: "<space-id-or-name>"})
```

### Create a Prompt

Created with the initial version.

```go
content := "You are a helpful assistant. Answer: {question}"
p, err := client.Prompts.Create(ctx, prompts.CreateRequest{
    Name:  "my-prompt",
    Space: "<space-id-or-name>",
    Version: prompts.PromptVersionCreate{
        CommitMessage: "initial version",
        Provider:      prompts.LlmProviderOpenAi,
        Messages:      []prompts.LLMMessage{{Role: prompts.MessageRoleSystem, Content: &content}},
    },
})
```

### Update a Prompt

`Description` is a PATCH pointer.

```go
desc := "new description"
p, err := client.Prompts.Update(ctx, prompts.UpdateRequest{Prompt: "<prompt-id-or-name>", Space: "<space-id-or-name>", Description: &desc})
```

### Delete a Prompt

```go
err := client.Prompts.Delete(ctx, prompts.DeleteRequest{Prompt: "<prompt-id>"})
```

### List Versions

```go
versions, err := client.Prompts.ListVersions(ctx, prompts.ListVersionsRequest{Prompt: "<prompt-id-or-name>", Space: "<space-id-or-name>", Limit: 25})
```

### Create a Version

```go
content := "You are a helpful assistant. Answer: {question}"
v, err := client.Prompts.CreateVersion(ctx, prompts.CreateVersionRequest{
    Prompt: "<prompt-id-or-name>", Space: "<space-id-or-name>",
    CommitMessage: "tweak", Provider: prompts.LlmProviderOpenAi,
    Messages: []prompts.LLMMessage{{Role: prompts.MessageRoleSystem, Content: &content}},
})
```

### Get a Version

```go
v, err := client.Prompts.GetVersion(ctx, prompts.GetVersionRequest{VersionID: "<version-id>"})
```

### Get a Version by Label

```go
v, err := client.Prompts.GetVersionByLabel(ctx, prompts.GetVersionByLabelRequest{Prompt: "<prompt-id-or-name>", Space: "<space-id-or-name>", LabelName: "production"})
```

### Set Version Labels

Replaces all labels on a version.

```go
labels, err := client.Prompts.SetVersionLabels(ctx, prompts.SetVersionLabelsRequest{VersionID: "<version-id>", Labels: []string{"production"}})
```

### Delete a Version Label

Removes one label.

```go
err := client.Prompts.DeleteVersionLabel(ctx, prompts.DeleteVersionLabelRequest{VersionID: "<version-id>", LabelName: "production"})
```

## Operations on Evaluators

Use `client.Evaluators` to manage evaluators and their versions. Four evaluator
types are supported: `TEMPLATE` (LLM-based), `CODE` (managed built-in or custom Python),
`REMOTE` (customer-hosted HTTP endpoint via an EVALUATOR integration), and
`DECISION_JUDGE` (typed questions answered by a Decision Judge model). `Space` is
required when `Evaluator` is a name.

A full runnable example lives in [`examples/evaluators`](./examples/evaluators).

### List Evaluators

```go
resp, err := client.Evaluators.List(ctx, evaluators.ListRequest{Limit: 25})
```

Decision Judge evaluators are listed only when `Type` is
`evaluators.EvaluatorTypeDecisionJudge`; without `Type`, every other type is
returned.

```go
judges, err := client.Evaluators.List(ctx, evaluators.ListRequest{Type: evaluators.EvaluatorTypeDecisionJudge})
```

### List Evaluator Templates

Returns the built-in LLM-as-a-judge catalog. It is not paginated. To create an
evaluator from one, map its `ColumnName` to `Config.Name`, and its `Template`,
`ClassificationChoices`, `Direction`, and `DataGranularity` onto the same-named
`Config` fields of `CreateTemplateEvaluator`. When the template's
`DataGranularity` is `nil`, set it to `SPAN` or leave it unset.

```go
resp, err := client.Evaluators.ListTemplates(ctx)
for _, t := range resp.EvaluatorTemplates {
    fmt.Println(t.ColumnName, t.DisplayName)
}
```

### Get an Evaluator

The returned version is a oneOf — read the active variant via `ValueByDiscriminator` and a type switch.

```go
ev, err := client.Evaluators.Get(ctx, evaluators.GetRequest{Evaluator: "<evaluator-id-or-name>", Space: "<space-id-or-name>"})
if v, err := ev.Version.ValueByDiscriminator(); err == nil {
    switch v := v.(type) {
    case evaluators.EvaluatorVersionTemplate:
        _ = v.TemplateConfig.Template
    case evaluators.EvaluatorVersionCode:
        _ = v.CodeConfig
    case evaluators.EvaluatorVersionRemote:
        _ = v.RemoteConfig.IntegrationId
    }
}
```

### Create a Template Evaluator

```go
ev, err := client.Evaluators.CreateTemplateEvaluator(ctx, evaluators.CreateTemplateEvaluatorRequest{
    Name:          "relevance",
    Space:         "<space-id-or-name>",
    CommitMessage: "initial version",
    Config: evaluators.TemplateConfigInput{
        Name:                  "relevance",
        Template:              "Is the answer relevant?\n{{input}}",
        ClassificationChoices: &map[string]float32{"relevant": 1, "irrelevant": 0},
        LlmConfig:             &evaluators.EvaluatorLlmConfigRequest{AiIntegrationId: "<ai-integration-id>", ModelName: "gpt-4o"},
    },
})
```

### Create a Code Evaluator

```go
ev, err := client.Evaluators.CreateCodeEvaluator(ctx, evaluators.CreateCodeEvaluatorRequest{
    Name:          "hallucination",
    Space:         "<space-id-or-name>",
    CommitMessage: "initial version",
    Config: evaluators.CodeConfig{
        Managed: &evaluators.ManagedCodeConfig{
            Name:             "hallucination",
            ManagedEvaluator: "hallucination",
            Variables:        []string{"input", "output", "context"},
        },
    },
})
```

### Create a Remote Evaluator

Create a REMOTE evaluator backed by an existing EVALUATOR integration. Requires an
Enterprise account.

```go
ev, err := client.Evaluators.CreateRemoteEvaluator(ctx, evaluators.CreateRemoteEvaluatorRequest{
    Name:          "my-remote-eval",
    Space:         "<space-id-or-name>",
    CommitMessage: "initial version",
    IntegrationID: "<evaluator-integration-id>",
})
```

### Create a Decision Judge Evaluator

A Decision Judge evaluator asks typed questions about each span and writes one
result per question, named `eval.<evaluator name> <question name>.label` and
`.score`. It runs on spans only, and Decision Judge must be enabled for the
account. `AIIntegrationID` must point at an integration whose provider supports
Decision Judge (for example OpenAI with `gpt-6-luna`, or a
[Decision Judge integration](#create-a-decision-judge-integration)).

Each `DecisionJudgeQuestionInput` sets exactly one of `Boolean`, `Choice`, or
`Score`; the SDK sets the `type` discriminator:

| Variant | Criteria | Notes |
|---------|----------|-------|
| `Boolean` | Optional `TrueMeans` / `FalseMeans` | A yes or no answer. Optional `Threshold` between 0 and 1, exclusive: the answer is `true` when the model's probability of `true` is at least this value. Defaults to `0.5` |
| `Choice` | `Options`: 2 to 255 labels, each mapped to when it applies | One option from a fixed set |
| `Score` | `Levels`: 2 to 10 descriptions, lowest first | Optional `Direction`, defaults to `MAXIMIZE` |

```go
trueMeans, falseMeans := "The reply fully resolves the issue", "The issue is still open after the reply"
maximize := evaluators.OptimizationDirection("MAXIMIZE")

ev, err := client.Evaluators.CreateDecisionJudgeEvaluator(ctx, evaluators.CreateDecisionJudgeEvaluatorRequest{
    Name:          "support reply",
    Space:         "<space-id-or-name>",
    CommitMessage: "initial version",
    Config: evaluators.DecisionJudgeConfigInput{
        AIIntegrationID: "<ai-integration-id>",
        ModelName:       "gpt-6-luna",
        StateTemplate:   `{"input": "{input}", "output": "{output}"}`,
        Questions: []evaluators.DecisionJudgeQuestionInput{
            {Boolean: &evaluators.DecisionJudgeBooleanQuestionInput{
                Name:         "resolved",
                Instructions: "Does the reply resolve the customer's issue?",
                Criteria: &evaluators.DecisionJudgeBooleanCriteriaInput{
                    TrueMeans: &trueMeans, FalseMeans: &falseMeans,
                },
            }},
            {Choice: &evaluators.DecisionJudgeChoiceQuestionInput{
                Name:         "tone",
                Instructions: "What is the tone of the reply?",
                Criteria: evaluators.DecisionJudgeChoiceCriteriaInput{Options: map[string]string{
                    "friendly": "Warm and polite",
                    "neutral":  "Factual with no particular warmth",
                    "rude":     "Dismissive or impolite",
                }},
            }},
            {Score: &evaluators.DecisionJudgeScoreQuestionInput{
                Name:         "helpfulness",
                Instructions: "How helpful is the reply?",
                Criteria: evaluators.DecisionJudgeScoreCriteriaInput{
                    Levels: []string{"Not helpful", "Somewhat helpful", "Very helpful"},
                },
                Direction: &maximize,
            }},
        },
    },
})
```

On reads, each question is a oneOf. Unwrap it with `ValueByDiscriminator` and a
type switch over `DecisionJudgeBooleanQuestion`, `DecisionJudgeChoiceQuestion`,
and `DecisionJudgeScoreQuestion`.

```go
v, _ := ev.Version.ValueByDiscriminator()
if dj, ok := v.(evaluators.EvaluatorVersionDecisionJudge); ok {
    for _, q := range dj.DecisionJudgeConfig.Questions {
        qv, err := q.ValueByDiscriminator()
        if err != nil {
            return err
        }
        switch q := qv.(type) {
        case evaluators.DecisionJudgeBooleanQuestion:
            fmt.Println(q.Name, q.Instructions)
        case evaluators.DecisionJudgeChoiceQuestion:
            fmt.Println(q.Name, q.Criteria.Options)
        case evaluators.DecisionJudgeScoreQuestion:
            fmt.Println(q.Name, q.Criteria.Levels)
        }
    }
}
```

### Update an Evaluator

`Name`/`Description` are PATCH pointers — at least one is required, else `evaluators.ErrNoUpdateFields`.

```go
newName := "renamed-evaluator"
md, err := client.Evaluators.Update(ctx, evaluators.UpdateRequest{Evaluator: "<evaluator-id-or-name>", Space: "<space-id-or-name>", Name: &newName})
```

### Delete an Evaluator

```go
err := client.Evaluators.Delete(ctx, evaluators.DeleteRequest{Evaluator: "<evaluator-id>"})
```

### List Versions

```go
vers, err := client.Evaluators.ListVersions(ctx, evaluators.ListVersionsRequest{Evaluator: "<evaluator-id-or-name>", Space: "<space-id-or-name>", Limit: 25})
```

### Create a Template Version

```go
ver, err := client.Evaluators.CreateTemplateVersion(ctx, evaluators.CreateTemplateVersionRequest{
    Evaluator:     "<evaluator-id-or-name>",
    Space:         "<space-id-or-name>",
    CommitMessage: "tighten rubric",
    Config:        evaluators.TemplateConfigInput{ /* ... */ },
})
```

### Create a Code Version

```go
ver, err := client.Evaluators.CreateCodeVersion(ctx, evaluators.CreateCodeVersionRequest{
    Evaluator:     "<evaluator-id-or-name>",
    Space:         "<space-id-or-name>",
    CommitMessage: "update logic",
    Config: evaluators.CodeConfig{
        Custom: &evaluators.CustomCodeConfig{
            Name:      "my-custom",
            Code:      "class Eval:\n    def evaluate(self, **kwargs):\n        return 1",
            Variables: []string{"input"},
        },
    },
})
```

### Create a Remote Version

```go
ver, err := client.Evaluators.CreateRemoteVersion(ctx, evaluators.CreateRemoteVersionRequest{
    Evaluator:     "<evaluator-id-or-name>",
    Space:         "<space-id-or-name>",
    CommitMessage: "switch endpoint",
    IntegrationID: "<evaluator-integration-id>",
})
```

### Create a Decision Judge Version

The new version replaces the whole configuration, so pass every question it
should ask. A name is looked up among Decision Judge evaluators.

```go
ver, err := client.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
    Evaluator:     "support reply",
    Space:         "<space-id-or-name>",
    CommitMessage: "drop the tone question",
    Config: evaluators.DecisionJudgeConfigInput{
        AIIntegrationID: "<ai-integration-id>",
        ModelName:       "gpt-6-luna",
        StateTemplate:   `{"input": "{input}", "output": "{output}"}`,
        Questions: []evaluators.DecisionJudgeQuestionInput{
            {Boolean: &evaluators.DecisionJudgeBooleanQuestionInput{
                Name: "resolved", Instructions: "Does the reply resolve the customer's issue?",
            }},
        },
    },
})
```

To change one field of an existing version, convert what you read back into
an input with `evaluators.DecisionJudgeConfigToInput`, edit it, and save it:

```go
config, err := evaluators.DecisionJudgeConfigToInput(current.DecisionJudgeConfig)
if err != nil {
    return err
}
config.ModelName = "gpt-6-luna"
ver, err := client.Evaluators.CreateDecisionJudgeVersion(ctx, evaluators.CreateDecisionJudgeVersionRequest{
    Evaluator:     "support reply",
    Space:         "<space-id-or-name>",
    CommitMessage: "same questions, new model",
    Config:        config,
})
```

Here `current` is the `evaluators.EvaluatorVersionDecisionJudge` you read with
`GetVersion` and `AsEvaluatorVersionDecisionJudge`.

### Get a Version

```go
ver, err := client.Evaluators.GetVersion(ctx, evaluators.GetVersionRequest{VersionID: "<version-id>"})
```

### Delete Versions

Removes versions from an evaluator. Versions that exist and belong to that
evaluator are deleted; missing or foreign IDs come back in
`NotDeletedVersionIds`. Re-sending already-deleted IDs is safe. On HTTP 200,
`Completed` is true because the request finished, not because every ID was
found. If a deleted version was pinned to a running online task, that pin is
cleared and the task uses the latest version.

```go
resp, err := client.Evaluators.DeleteVersions(ctx, evaluators.DeleteVersionsRequest{
    Evaluator:  "<evaluator-id-or-name>",
    Space:      "<space-id-or-name>",
    VersionIDs: []string{"<version-id>"},
})
```

## Operations on Annotation Configs

Use `client.AnnotationConfigs` to manage annotation configs. The config type
(`Categorical`, `Continuous`, `Freeform`) selects which fields are required. The
returned `AnnotationConfig` is a discriminated union — read it via
`ValueByDiscriminator` and a type switch over the variant.

A full runnable example lives in [`examples/annotationconfigs`](./examples/annotationconfigs).

### List Annotation Configs

```go
resp, err := client.AnnotationConfigs.List(ctx, annotationconfigs.ListRequest{Space: "<space-id-or-name>", Limit: 25})
```

### Get an Annotation Config

```go
ac, err := client.AnnotationConfigs.Get(ctx, annotationconfigs.GetRequest{AnnotationConfig: "<config-id-or-name>", Space: "<space-id-or-name>"})
if v, err := ac.ValueByDiscriminator(); err == nil {
    if cfg, ok := v.(annotationconfigs.CategoricalAnnotationConfig); ok {
        _ = cfg.Values
    }
}
```

### Create an Annotation Config

Use the type-specific method matching the config you want: `CreateCategorical` (`Values` required), `CreateContinuous` (`MinimumScore`/`MaximumScore` required), or `CreateFreeform` (no extra fields).

```go
score1, score0 := 1.0, 0.0
categorical, err := client.AnnotationConfigs.CreateCategorical(ctx, annotationconfigs.CreateCategoricalRequest{
    Space: "<space-id-or-name>",
    Name:  "quality",
    Values: []annotationconfigs.CategoricalAnnotationValue{
        {Label: "good", Score: &score1},
        {Label: "bad", Score: &score0},
    },
})

continuous, err := client.AnnotationConfigs.CreateContinuous(ctx, annotationconfigs.CreateContinuousRequest{
    Space:        "<space-id-or-name>",
    Name:         "score",
    MinimumScore: 0.0,
    MaximumScore: 1.0,
})

freeform, err := client.AnnotationConfigs.CreateFreeform(ctx, annotationconfigs.CreateFreeformRequest{
    Space: "<space-id-or-name>",
    Name:  "notes",
})
```

### Update an Annotation Config

There is a distinct `Update*` method per annotation config type — `UpdateCategorical`,
`UpdateContinuous`, and `UpdateFreeform`. Leave a patch field nil to preserve its
current value.

```go
name := "quality-v2"
ac, err := client.AnnotationConfigs.UpdateCategorical(ctx, annotationconfigs.UpdateCategoricalRequest{
    AnnotationConfig: "<config-id-or-name>",
    Space:            "<space-id-or-name>",
    Name:             &name,
    Values: &[]annotationconfigs.CategoricalAnnotationValue{
        {Label: "good"},
        {Label: "bad"},
    },
})
```

```go
maxScore := 10.0
ac, err := client.AnnotationConfigs.UpdateContinuous(ctx, annotationconfigs.UpdateContinuousRequest{
    AnnotationConfig: "<config-id-or-name>",
    Space:            "<space-id-or-name>",
    MaximumScore:     &maxScore,
})
```

```go
name := "notes-v2"
ac, err := client.AnnotationConfigs.UpdateFreeform(ctx, annotationconfigs.UpdateFreeformRequest{
    AnnotationConfig: "<config-id-or-name>",
    Space:            "<space-id-or-name>",
    Name:             &name,
})
```

### Delete an Annotation Config

```go
err := client.AnnotationConfigs.Delete(ctx, annotationconfigs.DeleteRequest{AnnotationConfig: "<config-id>"})
```

## Operations on Integrations

Use `client.Integrations` for the polymorphic `/v2/integrations` surface covering
LLM providers, agents, and remote evaluator endpoints.
For `Get` and `Delete`, supply `Type` when resolving a name. Agent and evaluator
integration names share a namespace within the account.

If you use an older SDK with `CreateLLM` or `UpdateLLM`, switch to the
provider-specific methods and request types before upgrading. For OpenAI,
use `CreateOpenAI` with `CreateOpenAIRequest` and `UpdateOpenAI` with
`UpdateOpenAIRequest`.

A full runnable example lives in [`examples/integrations`](./examples/integrations).

### List Integrations

With no `Type` filter the API returns LLM and agent integrations. Set
`Type: integrations.IntegrationTypeEvaluator` to list remote evaluators.
Each item carries its type discriminator.

```go
resp, err := client.Integrations.List(ctx, integrations.ListRequest{Type: integrations.IntegrationTypeLLM, Limit: 25})

all, err := client.Integrations.List(ctx, integrations.ListRequest{})
```

TypeSafe AI, Perplexity, and Cloudflare integrations are used only by Decision
Judge evaluators. They are listed only when `Provider` names them; `Provider`
implies the `LLM` type.

```go
cf, err := client.Integrations.List(ctx, integrations.ListRequest{Provider: integrations.LLMProviderCloudflare})
```

Unfiltered lists omit Azure OpenAI. To list those integrations, set `Provider` to
`integrations.LLMProviderAzureOpenAI`.

### Get an Integration

By ID, or by name plus `Type`.

```go
it, err := client.Integrations.Get(ctx, integrations.GetRequest{
    Integration: "my-openai", Type: integrations.IntegrationTypeLLM,
})
```

### Test a Saved LLM Integration

Use the saved credentials and configuration to send a model request in a space.
Both `Integration` and `Space` accept a name or ID. A completed test returns
the provider's outcome in `Success` and `ErrorMessage`. An API request error,
such as missing permission to run models in the space, returns a Go error.

```go
result, err := client.Integrations.Test(ctx, integrations.TestRequest{
    Integration: "my-openai", Space: "my-space", Model: "gpt-4o",
})
if err != nil {
    return err
}
if !result.Success && result.ErrorMessage != nil {
    fmt.Println(*result.ErrorMessage)
}
```

### Create an LLM Integration

Use the matching `Create<Provider>` method for `OpenAI`, `AzureOpenAI`,
`Anthropic`, `Gemini`, `AWSBedrock`, `Custom`, `VertexAI`, `NvidiaNIM`,
`LiteLLM`, `Fireworks`, `TogetherAi`, `DeepSeek`, `TypeSafeAi`, `Perplexity`
and `Cloudflare`. The SDK supplies the provider discriminator.

For providers that expose `FunctionCallingEnabled` or
`IsDefaultModelsEnabled`, use `integrations.BooleanEnabled` to send
`true` and `integrations.BooleanDisabled` to send `false`. Leave the
field at its zero value to use the server default.

```go
it, err := client.Integrations.CreateOpenAI(ctx, integrations.CreateOpenAIRequest{
    Name:                   "my-openai",
    APIKey:                 "<provider-api-key>",
    FunctionCallingEnabled: integrations.BooleanEnabled,
})
```

Azure OpenAI requires an endpoint URL and at least one deployment name or
`IsDefaultModelsEnabled: integrations.BooleanEnabled`. The API key is optional.

```go
it, err := client.Integrations.CreateAzureOpenAI(ctx, integrations.CreateAzureOpenAIRequest{
    Name:       "my-azure-openai",
    BaseURL:    "https://my-resource.openai.azure.com",
    APIKey:     "<azure-api-key>",
    ModelNames: []string{"my-gpt-4o-deployment"},
})
```

A hosted provider that resolves its own model list needs only the key. Arize
reads the models the key can reach from the Fireworks account, so an
integration created without `ModelNames` still has a selectable model list.

```go
it, err := client.Integrations.CreateFireworks(ctx, integrations.CreateFireworksRequest{
    Name: "my-fireworks",
    APIKey: "<provider-api-key>",
})
```

Together AI resolves its own model list the same way.

```go
it, err := client.Integrations.CreateTogetherAi(ctx, integrations.CreateTogetherAiRequest{
    Name: "my-together-ai",
    APIKey: "<provider-api-key>",
})
```

DeepSeek resolves its own model list the same way.

```go
it, err := client.Integrations.CreateDeepSeek(ctx, integrations.CreateDeepSeekRequest{
    Name: "my-deepseek",
    APIKey: "<provider-api-key>",
})
```

A custom endpoint that requires mTLS takes a client certificate and its
private key in PEM. Arize presents it to the model endpoint, the OAuth token
endpoint, or both, and returns only its metadata on read. Rejected material
returns a `*arize.BadRequestError` whose `Code` says why (for example `EXPIRED` or
`KEY_DOES_NOT_MATCH`).

```go
it, err := client.Integrations.CreateCustom(ctx, integrations.CreateCustomRequest{
    Name:    "my-mtls-endpoint",
    BaseURL: "https://llm.internal.example.com/v1",
    APIKey:  "<endpoint-api-key>",
    ClientCertificate: &integrations.CreateClientCertificateInput{
        CertificatePEM:       certPEM,
        PrivateKeyPEM:        keyPEM,
        ApplyToModelEndpoint: true,
    },
})
```

### Create a Decision Judge Integration

TypeSafe AI, Perplexity, and Cloudflare integrations are used only by
[Decision Judge evaluators](#create-a-decision-judge-evaluator). They take an
API key (and the 32-character `AccountID` for Cloudflare), with no base URL,
headers, or model list. Creating one returns 400 when that provider is not
enabled for the account.

```go
ts, err := client.Integrations.CreateTypeSafeAi(ctx, integrations.CreateTypeSafeAiRequest{
    Name:   "my-type-safe-ai",
    APIKey: "<api-key>",
})

pplx, err := client.Integrations.CreatePerplexity(ctx, integrations.CreatePerplexityRequest{
    Name:   "my-perplexity",
    APIKey: "<api-key>",
})

cf, err := client.Integrations.CreateCloudflare(ctx, integrations.CreateCloudflareRequest{
    Name: "my-cloudflare",
    APIKey: "<cloudflare-api-token>", AccountID: "<32-character-account-id>",
})

// Rotate the token or move to another account. The key cannot be cleared.
newToken, newAccount := "<new-api-token>", "<new-32-character-account-id>"
_, err = client.Integrations.UpdateCloudflare(ctx, integrations.UpdateCloudflareRequest{
    Integration: "my-cloudflare",
    APIKey: &newToken,
    AccountID: &newAccount,
})
```

### Create an Agent Integration

```go
it, err := client.Integrations.CreateAgent(ctx, integrations.CreateAgentRequest{
    Name:     "my-agent",
    Endpoint: "https://agent.example.com/invoke",
    InputSchema: map[string]any{
        "type":       "object",
        "properties": map[string]any{"input": map[string]any{"type": "string"}},
    },
})
```

### Manage a Remote Evaluator Integration

Requires an Enterprise account. Register a public HTTPS endpoint and the Draft-07
object schema for evaluation requests. Header values are write-only. Read `Config.HasHeaders` to check whether
the integration has headers.

```go
it, err := client.Integrations.CreateEvaluator(ctx, integrations.CreateEvaluatorRequest{
    Name: "response-quality", Endpoint: "https://eval.example.com/score",
    InputSchema: map[string]any{"type": "object"},
})
if err != nil {
    return err
}
evaluator, err := it.AsEvaluatorIntegration()
if err != nil {
    return err
}
_, err = client.Integrations.UpdateEvaluator(ctx, integrations.UpdateEvaluatorRequest{
    Integration: evaluator.Id, Headers: &map[string]string{},
})
```

A nil update field preserves its saved value. A pointer to an empty header map
clears all headers, a pointer to an empty description clears the description,
and a pointer to an empty scoping slice restores account-wide visibility.

### Update an Integration

Use a provider-specific method such as `UpdateOpenAI` for LLM integrations.
The method must match the stored provider. Nil patch fields retain their
stored values. For providers with optional API keys (Azure OpenAI, Custom, and
NVIDIA NIM), a pointer to an empty key clears it. For Anthropic and NVIDIA NIM, a pointer
to an empty base URL restores the provider default. Supply a non-blank value
when replacing a required key or URL, Custom OAuth credentials, or Vertex AI
project settings. If you need to identify the provider,
call `Get`, unwrap the LLM integration with `AsLlmIntegration()`, and read
`Config.Discriminator()` before choosing an update method. Use `UpdateAgent`
for agent integrations.

```go
newKey := "<new-key>"
it, err := client.Integrations.UpdateOpenAI(ctx, integrations.UpdateOpenAIRequest{
    Integration: "my-openai",
    APIKey: &newKey,
})
```

`UpdateAzureOpenAI` accepts a new non-blank endpoint. When changing the endpoint,
re-enter or clear stored credentials. Pass a pointer to an empty map in
`Headers` to clear all stored request headers. Keep at least one deployment
name or the default model catalog enabled when updating model settings.

```go
deploymentNames := []string{"my-new-gpt-4o-deployment"}
it, err := client.Integrations.UpdateAzureOpenAI(ctx, integrations.UpdateAzureOpenAIRequest{
    Integration: "my-azure-openai",
    ModelNames:  &deploymentNames,
})
```

Replace a client certificate by sending new PEM material, change only its
scopes by leaving the PEM fields empty, or remove it with
`DeleteClientCertificate`.

```go
it, err := client.Integrations.UpdateCustom(ctx, integrations.UpdateCustomRequest{
    Integration:             "my-mtls-endpoint",
    DeleteClientCertificate: true,
})
```

### Delete an Integration

By ID, or by name plus `Type`. Irreversible.

```go
err := client.Integrations.Delete(ctx, integrations.DeleteRequest{
    Integration: "my-agent", Type: integrations.IntegrationTypeAgent,
})
```

## Operations on Organizations

Use `client.Organizations` to manage organizations and their memberships. `Organization`
accepts a name or ID.

A full runnable example lives in [`examples/organizations`](./examples/organizations).

### List Organizations

```go
resp, err := client.Organizations.List(ctx, organizations.ListRequest{Limit: 25})
```

### Get an Organization

```go
org, err := client.Organizations.Get(ctx, organizations.GetRequest{Organization: "<org-id-or-name>"})
```

### Create an Organization

```go
org, err := client.Organizations.Create(ctx, organizations.CreateRequest{Name: "acme"})
```

### Update an Organization

`Name`/`Description` are PATCH pointers.

```go
newName := "acme-renamed"
org, err := client.Organizations.Update(ctx, organizations.UpdateRequest{Organization: "<org-id-or-name>", Name: &newName})
```

### Delete an Organization

Irreversible.

```go
err := client.Organizations.Delete(ctx, organizations.DeleteRequest{Organization: "<org-id>"})
```

### Add a User

The returned membership's `Role` is a discriminated union — read it via `ValueByDiscriminator` and a type switch.

```go
m, err := client.Organizations.AddUser(ctx, organizations.AddUserRequest{
    Organization: "<org-id>", UserID: "<user-id>",
    Role: organizations.PredefinedOrgRole{Name: organizations.OrganizationRoleMember},
})
```

### Remove a User

```go
err := client.Organizations.RemoveUser(ctx, organizations.RemoveUserRequest{Organization: "<org-id>", UserID: "<user-id>"})
```

## Operations on Roles

Use `client.Roles` to manage RBAC roles. Permissions are referenced through the typed
`roles.Permissions` namespace. `Role` accepts a name or ID.

A full runnable example lives in [`examples/roles`](./examples/roles).

### List Roles

`IsPredefined` is a tri-state filter: `&true` (system roles), `&false` (custom), nil (both).

```go
predefined := true
resp, err := client.Roles.List(ctx, roles.ListRequest{IsPredefined: &predefined, Limit: 25})
```

### Get a Role

```go
role, err := client.Roles.Get(ctx, roles.GetRequest{Role: "<role-id-or-name>"})
```

### Create a Role

```go
role, err := client.Roles.Create(ctx, roles.CreateRequest{
    Name:        "read-only",
    Description: "read-only access to projects",
    Permissions: []roles.Permission{roles.Permissions.ProjectRead, roles.Permissions.ProjectSpanRead},
})
```

### Update a Role

PATCH pointers: nil preserves, non-nil replaces; `&""` clears `Description` (`Name`/`Permissions` cannot be emptied).

```go
desc := ""
role, err := client.Roles.Update(ctx, roles.UpdateRequest{
    Role:        "<role-id>",
    Description: &desc,
    Permissions: &[]roles.Permission{roles.Permissions.ProjectRead, roles.Permissions.DatasetRead},
})
```

### Delete a Role

Predefined roles cannot be deleted (server returns 400).

```go
err := client.Roles.Delete(ctx, roles.DeleteRequest{Role: "<role-id>"})
```

## Operations on Role Bindings

Use `client.RoleBindings` to bind a role to a user on a resource. These take strict IDs
(no name resolution).

A full runnable example lives in [`examples/rolebindings`](./examples/rolebindings).

### Get a Role Binding

```go
rb, err := client.RoleBindings.Get(ctx, rolebindings.GetRequest{RoleBindingID: "<binding-id>"})
```

### Create a Role Binding

```go
rb, err := client.RoleBindings.Create(ctx, rolebindings.CreateRequest{
    ResourceID:   "<space-id>",
    ResourceType: rolebindings.RoleBindingResourceTypeSPACE,
    RoleID:       "<role-id>",
    UserID:       "<user-id>",
})
```

`UserID` is the ID of the user to bind the role to. To bind a **service key**, pass its
bot user's ID instead of your own — it is returned as `BotUser.ID` from
`APIKeys.CreateServiceKey` (see [Create a Service Key](#create-a-service-key) below).

### Update a Role Binding

```go
rb, err := client.RoleBindings.Update(ctx, rolebindings.UpdateRequest{RoleBindingID: "<binding-id>", RoleID: "<new-role-id>"})
```

### Delete a Role Binding

```go
err := client.RoleBindings.Delete(ctx, rolebindings.DeleteRequest{RoleBindingID: "<binding-id>"})
```

## Operations on API Keys

Use `client.APIKeys` to manage API keys. The plaintext key is returned **only** at creation
or refresh — store it immediately, it cannot be retrieved later. `CreateServiceKey`
provisions a bot user with space/org/account roles.

A full runnable example lives in [`examples/apikeys`](./examples/apikeys).

### List API Keys

Filter by key type and status. Each returned `apikeys.APIKey` is a discriminated union — use
`Discriminator()` (or try `AsServiceApiKey()`/`AsUserApiKey()` directly) to read it. A service
key's variant includes `BotUser`, the same bot user detail returned by `CreateServiceKey` — use
`BotUser.Id` as the `UserID` when creating a role binding for that key.

```go
resp, err := client.APIKeys.List(ctx, apikeys.ListRequest{
    KeyType: apikeys.APIKeyTypeUser,
    Status:  apikeys.APIKeyStatusActive,
    Limit:   25,
})
for _, k := range resp.ApiKeys {
    if svc, err := k.AsServiceApiKey(); err == nil {
        fmt.Println(svc.Name, svc.BotUser.Id)
        continue
    }
    user, err := k.AsUserApiKey()
    fmt.Println(user.Name)
}
```

### Create an API Key

`created.Key` holds the only copy of the secret.

```go
created, err := client.APIKeys.Create(ctx, apikeys.CreateRequest{
    Name:      "example-key",
    ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // zero = never expires
})
```

### Create a Service Key

A key bound to a dedicated bot user. An Account Admin key may omit `Orgs` and inherits access to all organizations and spaces. Other roles require organization and space bindings.

```go
svc, err := client.APIKeys.CreateServiceKey(ctx, apikeys.CreateServiceKeyRequest{
    Name: "account-admin",
    AccountRole: apikeys.AssignPredefinedAccountRole(apikeys.AccountRoleAdmin),
})
```

```go
svc, err := client.APIKeys.CreateServiceKey(ctx, apikeys.CreateServiceKeyRequest{
    Name: "ci-bot",
    Orgs: []apikeys.OrgBinding{
        {
            OrgID: "<org-hmac-id>",
            // Role is optional; zero = server applies predefined read-only role.
            // Use AssignPredefinedOrgRole or AssignCustomOrgRole to set explicitly.
            Spaces: []apikeys.SpaceBinding{
                {Space: "<space-name-or-id>", Role: apikeys.AssignPredefinedSpaceRole(apikeys.SpaceRoleMember)},
            },
        },
    },
})
// svc.BotUser.Id — the bot user created for this key
// svc.Key       — the raw key value, returned only once; store it securely
```

### Refresh an API Key

Refresh rotates an existing API key, invalidating the old one and returning a new key value. Use `GracePeriodSeconds` to keep the old key valid for a short overlap period while rolling over clients.

```go
newKey, err := client.APIKeys.Refresh(ctx, apikeys.RefreshRequest{
    APIKeyID:           "<api-key-id>",
    ExpiresAt:          time.Now().Add(90 * 24 * time.Hour), // optional; zero = never expires
    GracePeriodSeconds: 3600, // optional; if not specified, old key is deleted immediately
})
// newKey.ApiKeyValue — the new raw key value (only returned at refresh time)

```

### Revoke an API Key

Revoke sets the key's status to `revoked`, deactivating it immediately. Revoking is
irreversible; revoking an already-revoked key is a no-op and still succeeds.

```go
err := client.APIKeys.Revoke(ctx, apikeys.RevokeRequest{APIKeyID: "<key-id>"})
```

## Operations on Resource Restrictions

Use `client.ResourceRestrictions` to restrict a resource (e.g. a project), preventing
roles bound at higher levels (space, org, account) from granting access. Both
calls take the restricted **resource** ID (e.g. a project ID), not a
restriction-record ID. Only `PROJECT` resources are supported today.

A full runnable example lives in [`examples/resourcerestrictions`](./examples/resourcerestrictions).

### List Resource Restrictions

```go
resp, err := client.ResourceRestrictions.List(ctx, resourcerestrictions.ListRequest{
    Limit: 50, // optional
})
```

### Restrict a Resource

`Restrict` is idempotent — restricting an already-restricted resource returns the existing restriction without error.

```go
rr, err := client.ResourceRestrictions.Restrict(ctx, resourcerestrictions.RestrictRequest{
    ResourceID: "<resource-id>",
})
_ = rr // *ResourceRestriction
```

### Unrestrict a Resource

```go
if err := client.ResourceRestrictions.Unrestrict(ctx, resourcerestrictions.UnrestrictRequest{ResourceID: "<resource-id>"}); err != nil {
    var nfe *arize.NotFoundError
    if errors.As(err, &nfe) {
        // resource restriction already gone
    }
}
```

## Operations on Annotation Queues

Use `client.AnnotationQueues` to manage annotation queues — collections of records
(spans, traces, sessions, or dataset examples) routed to annotators for human
labeling.

A full runnable example lives in [`examples/annotationqueues`](./examples/annotationqueues).

### List Annotation Queues

```go
resp, err := client.AnnotationQueues.List(ctx, annotationqueues.ListRequest{
    Space: "<space-id-or-name>", // optional
    Name:  "eval",               // optional substring filter
    Limit: 50,                   // optional
})
```

### Get an Annotation Queue

```go
queue, err := client.AnnotationQueues.Get(ctx, annotationqueues.GetRequest{
    AnnotationQueue: "<queue-id-or-name>",
    Space:           "<space-id-or-name>", // required when AnnotationQueue is a name
})
```

### Create an Annotation Queue

```go
queue, err := client.AnnotationQueues.Create(ctx, annotationqueues.CreateRequest{
    Space:            "<space-id-or-name>",
    Name:             "my-queue",
    Instructions:     "Rate each response for helpfulness.",      // optional
    AnnotatorEmails:  []annotationqueues.Email{"annotator@example.com"}, // optional
    AssignmentMethod: annotationqueues.AssignmentMethodAll,        // optional
})
```

### Add Records to a Queue

Build a record source with `NewSpanRecordSource`, `NewTraceRecordSource`,
`NewSessionRecordSource`, or `NewExampleRecordSource`, then add up to two sources
per request. A request may resolve up to 500 records, including at most 100
sessions.

```go
src, err := annotationqueues.NewSessionRecordSource(annotationqueues.AnnotationQueueSessionRecordInput{
    ProjectId:  "<project-id>",
    StartTime:  time.Now().Add(-24 * time.Hour),
    EndTime:    time.Now(),
    SessionIds: []string{"<session-id>"},
})
if err != nil {
    // handle error
}
resp, err := client.AnnotationQueues.AddRecords(ctx, annotationqueues.AddRecordsRequest{
    AnnotationQueue: "<queue-id-or-name>",
    Space:           "<space-id-or-name>",
    RecordSources:   []annotationqueues.AnnotationQueueRecordInput{src},
})
```

### Annotate a Record

> **Beta:** annotating and assigning records is a pre-release feature. `Annotate`
> and `Assign` each emit a one-time pre-release warning and their API may change
> in a backward-incompatible way.

`RecordID` is a strict ID (no name resolution) — read it from `ListRecords`.

```go
score := 0.9
result, err := client.AnnotationQueues.Annotate(ctx, annotationqueues.AnnotateRequest{
    AnnotationQueue: "<queue-id-or-name>",
    Space:           "<space-id-or-name>",
    RecordID:        "<record-id>",
    Annotations:     []annotationqueues.AnnotationInput{{Name: "helpfulness", Score: &score}},
})
```

### Update an Annotation Queue

Patch semantics: a `nil` field is left unchanged, a non-nil field replaces the value.

```go
instructions := "Updated instructions."
queue, err := client.AnnotationQueues.Update(ctx, annotationqueues.UpdateRequest{
    AnnotationQueue: "<queue-id-or-name>",
    Space:           "<space-id-or-name>", // required when AnnotationQueue is a name
    Instructions:    &instructions,
})
```

### Delete an Annotation Queue

```go
err := client.AnnotationQueues.Delete(ctx, annotationqueues.DeleteRequest{
    AnnotationQueue: "<queue-id-or-name>",
    Space:           "<space-id-or-name>", // required when AnnotationQueue is a name
})
```

## Operations on Users

Use `client.Users` to manage account users. These take strict user IDs, except `Get`,
whose `User` field accepts a user ID **or** an email address.

> **Beta:** users are a pre-release feature. Every method emits a one-time
> pre-release warning and the API may change in a backward-incompatible way.

A full runnable example lives in [`examples/users`](./examples/users).

### List Users

`Email` is a case-insensitive substring filter; `Status` filters by account state
(active, invited, expired).

```go
resp, err := client.Users.List(ctx, users.ListRequest{
    Status: []users.UserStatus{users.UserStatusActive, users.UserStatusInvited},
    Limit:  25,
})
```

### Get a User

`User` accepts a user ID or an email address (resolved by case-insensitive exact
match; a non-matching email yields a `*ResourceNotFoundError`).

```go
user, err := client.Users.Get(ctx, users.GetRequest{User: "user@example.com"})
```

### Create a User

Build the account-level role with `AssignPredefinedRole` (or `AssignCustomRole`).
`InviteMode` controls whether and how an invitation is sent.

```go
user, err := client.Users.Create(ctx, users.CreateRequest{
    Name:       "Ada Lovelace",
    Email:      "user@example.com",
    Role:       users.AssignPredefinedRole(users.UserRoleMember),
    InviteMode: users.InviteModeEmailLink,
})
```

### Update a User

`Name`/`IsDeveloper` are PATCH pointers: nil preserves the current value, non-nil
sets it. At least one must be non-nil.

```go
newName := "Ada Lovelace"
isDeveloper := true
user, err := client.Users.Update(ctx, users.UpdateRequest{
    UserID:      "<user-id>",
    Name:        &newName,
    IsDeveloper: &isDeveloper,
})
```

### Delete a User

Soft-delete; cascades to org/space memberships, API keys, and role bindings.
Idempotent.

```go
err := client.Users.Delete(ctx, users.DeleteRequest{UserID: "<user-id>"})
```

### Bulk Delete Users

Delete by ID and/or email. Per-user outcomes are returned rather than aborting
the batch: an unresolved email is `DeletionStatusNotFound`, a failed delete is
`DeletionStatusFailed`.

```go
results, err := client.Users.BulkDelete(ctx, users.BulkDeleteRequest{
    UserIDs: []string{"<user-id>"},
    Emails:  []string{"user@example.com"},
})
for _, r := range results {
    // UserID is set for resolved users; Email is set when the user was
    // specified by email (and is the only identifier for not_found).
    fmt.Printf("user=%q email=%q: %s\n", r.UserID, r.Email, r.Status)
}
```

### Resend an Invitation

The target user must still be in the invited state.

```go
err := client.Users.ResendInvitation(ctx, users.ResendInvitationRequest{UserID: "<user-id>"})
```

### Reset a Password

Password-auth users only (not SSO/SAML); the account must be verified.

```go
err := client.Users.ResetPassword(ctx, users.ResetPasswordRequest{UserID: "<user-id>"})
```

## Operations on Tasks

Use `client.Tasks` to manage tasks — automated jobs that evaluate data
(`template_evaluation` / `code_evaluation` / `decision_judge_evaluation`) or
run experiments (`run_experiment`) — and their async runs.

> **Beta:** tasks are a pre-release feature. Every method emits a one-time
> pre-release warning and the API may change in a backward-incompatible way.

A full runnable example lives in [`examples/tasks`](./examples/tasks).

### List Tasks

`Space`, `Project`, and `Dataset` accept a name or ID and filter results;
`Type` filters by task type. Without `Type`, the list leaves out
`RUN_EXPERIMENT` and `DECISION_JUDGE_EVALUATION` tasks; set
`Type: tasks.TaskTypeDecisionJudgeEvaluation` to list Decision Judge
evaluation tasks. Name lookups find them either way.

```go
resp, err := client.Tasks.List(ctx, tasks.ListRequest{
    Space: "demo",
    Type:  tasks.TaskTypeTemplateEvaluation,
    Limit: 25,
})
```

### Get a Task

`Task` accepts a task name or ID; `Space` is required when it is a name.

```go
task, err := client.Tasks.Get(ctx, tasks.GetRequest{Task: "my-task", Space: "demo"})
```

### Create an Evaluation Task

Creates a `template_evaluation` or `code_evaluation` task (set `Type`).
Exactly one of `Project` or `Dataset` must be set; dataset-based tasks
require at least one entry in `ExperimentIDs`, and `SamplingRate` /
`IsContinuous` apply only to project-based tasks.

Each evaluator is either a [SpanEvaluatorInput] (span-granularity) or a
[TraceOrSessionEvaluatorInput] (trace/session-granularity) — supply one type
per entry; they are mutually exclusive.

**Span-granularity task** — uses `QueryFilter` at the task level and
`SpanEvaluatorInput` per evaluator:

```go
task, err := client.Tasks.CreateEvaluationTask(ctx, tasks.CreateEvaluationTaskRequest{
    Name:         "relevance-eval",
    Type:         tasks.TaskTypeTemplateEvaluation,
    Project:      "my-project",
    Space:        "demo",
    QueryFilter:  "span_kind = 'LLM'",
    Evaluators: []tasks.EvaluatorInput{
        tasks.SpanEvaluatorInput{
            EvaluatorID:    "<evaluator-id>",
            ColumnMappings: map[string]string{"input": "attributes.input.value", "output": "attributes.output.value"},
        },
    },
    SamplingRate: 0.5,
})
```

**Trace/session-granularity task (multi-span query)** — uses `QueryFilters`
at the task level and `TraceOrSessionEvaluatorInput` per evaluator:

```go
expr := "A AND B"
task, err := client.Tasks.CreateEvaluationTask(ctx, tasks.CreateEvaluationTaskRequest{
    Name:    "trace-eval",
    Type:    tasks.TaskTypeTemplateEvaluation,
    Project: "my-project",
    Space:   "demo",
    QueryFilters: &tasks.TaskQueryFilters{
        Filters: []tasks.TaskQueryFilter{
            {Id: "A", Filter: "span_kind = 'LLM'"},
            {Id: "B", Filter: "span_kind = 'RETRIEVER'"},
        },
        Expression: &expr,
    },
    Evaluators: []tasks.EvaluatorInput{
        tasks.TraceOrSessionEvaluatorInput{
            EvaluatorID: "<evaluator-id>",
            QueryMappings: []tasks.TaskQueryMapping{
                {VariableName: "input", QueryIds: []string{"A"}, AttributePath: "attributes.input.value"},
                {VariableName: "output", QueryIds: []string{"B"}, AttributePath: "attributes.output.value"},
            },
        },
    },
})
```

### Create a Decision Judge Evaluation Task

Creates a `decision_judge_evaluation` task, which runs Decision Judge
evaluators (see [Create a Decision Judge Evaluator](#create-a-decision-judge-evaluator))
on the spans of a project or on the experiments of a dataset. Set exactly
one of `Project` or `Dataset`. A dataset task needs at least one entry in
`ExperimentIDs`, and does not accept `SamplingRate` or `IsContinuous`. Every
evaluator must be a Decision Judge evaluator. Only the span shape is
supported, so there is no `QueryFilters` field. The server returns 403 when
Decision Judge evaluators are not enabled for the account.

```go
task, err := client.Tasks.CreateDecisionJudgeEvaluationTask(ctx, tasks.CreateDecisionJudgeEvaluationTaskRequest{
    Name:        "support-reply-judge",
    Project:     "my-project",
    Space:       "demo",
    QueryFilter: "span_kind = 'LLM'",
    Evaluators: []tasks.SpanEvaluatorInput{
        {
            EvaluatorID:    "<decision-judge-evaluator-id>",
            ColumnMappings: map[string]string{"input": "attributes.input.value"},
        },
    },
    SamplingRate: 0.5,
    IsContinuous: true,
})

// Dataset target: evaluate the runs of one or more experiments.
datasetTask, err := client.Tasks.CreateDecisionJudgeEvaluationTask(ctx, tasks.CreateDecisionJudgeEvaluationTaskRequest{
    Name:          "support-reply-judge-experiments",
    Dataset:       "my-dataset",
    Space:         "demo",
    ExperimentIDs: []string{"<experiment-id>"},
    Evaluators: []tasks.SpanEvaluatorInput{
        {EvaluatorID: "<decision-judge-evaluator-id>"},
    },
})
```

`Update`, `TriggerRun`, and the run methods work on these tasks as on other
evaluation tasks. `TriggerRun` accepts `ExperimentIDs` only for a dataset task.

### Create a Run-Experiment Task

`RunConfiguration` is a oneOf — populate exactly one variant via
`FromLlmGenerationRunConfig` or `FromTemplateEvaluationRunConfig`.

```go
var rc tasks.RunConfiguration
err := rc.FromTemplateEvaluationRunConfig(tasks.TemplateEvaluationRunConfig{
    AiIntegrationId:    "<ai-integration-id>",
    Template:           "Is the answer relevant?\n{{input}}",
    ProvideExplanation: true,
})

task, err := client.Tasks.CreateRunExperimentTask(ctx, tasks.CreateRunExperimentTaskRequest{
    Name:             "nightly-experiment",
    Dataset:          "my-dataset",
    Space:            "demo",
    RunConfiguration: rc,
})
```

### Update a Task

Patch fields are pointers: nil preserves the current value, non-nil sets it
(a pointer to `""` clears `QueryFilter`). The SDK fetches the task first to
validate the fields against its type — `SamplingRate`, `IsContinuous`,
`QueryFilter`/`QueryFilters`, and `Evaluators` apply only to evaluation tasks;
`RunConfiguration` only to run_experiment tasks. An empty patch returns
`tasks.ErrNoUpdateFields`.

```go
rate := float32(0.25)
task, err := client.Tasks.Update(ctx, tasks.UpdateRequest{
    Task:         "relevance-eval",
    Space:        "demo",
    SamplingRate: &rate,
})
```

To switch a task to the trace/session shape, supply `QueryFilters` and
`TraceOrSessionEvaluatorInput` entries:

```go
expr := "A"
task, err := client.Tasks.Update(ctx, tasks.UpdateRequest{
    Task:  "trace-eval",
    Space: "demo",
    QueryFilters: &tasks.TaskQueryFilters{
        Filters:    []tasks.TaskQueryFilter{{Id: "A", Filter: "span_kind = 'LLM'"}},
        Expression: &expr,
    },
    Evaluators: []tasks.EvaluatorInput{
        tasks.TraceOrSessionEvaluatorInput{
            EvaluatorID: "<evaluator-id>",
            QueryMappings: []tasks.TaskQueryMapping{
                {VariableName: "input", QueryIds: []string{"A"}, AttributePath: "attributes.input.value"},
            },
        },
    },
})
```

### Delete a Task

Irreversible; cascades to the task's runs and configurations.

```go
err := client.Tasks.Delete(ctx, tasks.DeleteRequest{Task: "relevance-eval", Space: "demo"})
```

### Trigger a Run

Starts an async run (returned in `pending` status). The SDK fetches the task
first to validate the fields against its type: evaluation tasks take
`DataStartTime` / `DataEndTime` / `MaxSpans` / `OverrideEvaluations` /
`ExperimentIDs`; run_experiment tasks take `ExperimentName` (required),
`DatasetVersionID`, `ExampleIDs` / `MaxExamples` (mutually exclusive),
`TracingMetadata`, and `EvaluationTaskIDs`.

```go
run, err := client.Tasks.TriggerRun(ctx, tasks.TriggerRunRequest{
    Task:          "relevance-eval",
    Space:         "demo",
    DataStartTime: time.Now().Add(-time.Hour),
    MaxSpans:      1000,
})
```

### List Task Runs

`Status` filters by run state (pending, running, completed, failed, cancelled).

```go
resp, err := client.Tasks.ListRuns(ctx, tasks.ListRunsRequest{
    Task:   "relevance-eval",
    Space:  "demo",
    Status: tasks.TaskRunStatusCompleted,
})
```

### Get a Run

Takes a strict run ID; use it to poll a run triggered by `TriggerRun`.

```go
run, err := client.Tasks.GetRun(ctx, tasks.GetRunRequest{RunID: "<run-id>"})
```

### Cancel a Run

Only valid while the run is pending or running.

```go
run, err := client.Tasks.CancelRun(ctx, tasks.CancelRunRequest{RunID: "<run-id>"})
```

### Wait for a Run

Polls until the run reaches a terminal state (completed, failed,
cancelled, or partial_completed). Defaults: 5s poll interval, 10m timeout; on expiry the error
wraps `tasks.ErrWaitTimeout`.

```go
run, err := client.Tasks.WaitForRun(ctx, tasks.WaitForRunRequest{
    RunID:        "<run-id>",
    PollInterval: 5 * time.Second,
    Timeout:      5 * time.Minute,
})
```

# SDK Configuration

## Environment Variables

Most `Config` fields fall back to an environment variable when unset. Highlights:

| Env var                          | Config field            | Default                |
| -------------------------------- | ----------------------- | ---------------------- |
| `ARIZE_API_KEY`                  | `APIKey`                | _(required)_           |
| `ARIZE_API_HOST`                 | `APIHost`               | `api.arize.com`        |
| `ARIZE_API_SCHEME`               | `APIScheme`             | `https`                |
| `ARIZE_REGION`                   | `Region`                | _(unset)_              |
| `ARIZE_BASE_DOMAIN`              | `BaseDomain`            | _(unset)_              |
| `ARIZE_SINGLE_HOST`              | `SingleHost`            | _(unset)_              |
| `ARIZE_SINGLE_PORT`              | `SinglePort`            | _(unset)_              |
| `ARIZE_REQUEST_VERIFY`           | `InsecureSkipVerify`    | `false` (verified)     |
| `ARIZE_MAX_HTTP_PAYLOAD_SIZE_MB` | `MaxHTTPPayloadSizeMB`  | `8`                    |
| `ARIZE_DIRECTORY`                | `ArizeDirectory`        | `~/.arize`             |
| `ARIZE_ENABLE_CACHING`           | `DisableCaching`        | `true` (caching on)    |
| `ARIZE_MAX_PAST_YEARS`           | `MaxPastYears`          | `5`                    |

Boolean env vars accept `1`, `true`, `yes`, `on` (case-insensitive) as truthy; any other non-empty value is treated as false.

> **Note:** `InsecureSkipVerify` and `DisableCaching` are named for the negative so their Go zero values give the safe default (TLS verification on, caching on). The corresponding env vars (`ARIZE_REQUEST_VERIFY`, `ARIZE_ENABLE_CACHING`) keep the positive name.

## TLS Verification

`InsecureSkipVerify` defaults to `false` — TLS certificates are verified. To opt out (e.g. for testing against a local server with a self-signed cert):

```go
client, _ := arize.NewClient(arize.Config{
    APIKey:             "<your-api-key>",
    InsecureSkipVerify: true, // or set ARIZE_REQUEST_VERIFY=false
})
```

## HTTP Timeout

```go
client, _ := arize.NewClient(arize.Config{
    APIKey:      "<your-api-key>",
    HTTPTimeout: 60 * time.Second, // defaults to 30s
})
```

## Local Directory and Caching

`ArizeDirectory` is reserved for SDK-managed local files (cache, logs). `DisableCaching` is wired through `Config` but caching itself is not yet active in v2 — these knobs exist now to keep call sites stable as features land.

```go
client, _ := arize.NewClient(arize.Config{
    APIKey:         "<your-api-key>",
    ArizeDirectory: "/var/lib/arize",
    DisableCaching: true,
})
```

# Community

Join our community to connect with thousands of AI builders.

- 🌍 Join our [Slack community](https://arize-ai.slack.com/join/shared_invite/zt-11t1vbu4x-xkBIHmOREQnYnYDH1GDfCg?__hstc=259489365.a667dfafcfa0169c8aee4178d115dc81.1733501603539.1733501603539.1733501603539.1&__hssc=259489365.1.1733501603539&__hsfp=3822854628&submissionGuid=381a0676-8f38-437b-96f2-fc10875658df#/shared-invite/email).
- 📚 Read our [documentation](https://docs.arize.com/arize).
- 💡 Ask questions and provide feedback in the _#arize-support_ channel.
- 𝕏 Follow us on [𝕏](https://twitter.com/ArizeAI).
- 🧑‍🏫 Deep dive into everything [Agents](http://arize.com/ai-agents/) and [LLM Evaluations](https://arize.com/llm-evaluation) on Arize's Learning Hubs.

Copyright 2026 Arize AI, Inc. All Rights Reserved.

## SAML identity providers

Requires Enterprise account-admin access. All operations use the authenticated account.

Use `client.SAMLIdentityProviders.List`, `Create`, `Get`, `Update`, `Delete`. Public request and response types are in `arize/samlidentityproviders`.

```go
page, err := client.SAMLIdentityProviders.List(ctx, samlidentityproviders.ListRequest{})
if err != nil { return err }
idp, err := client.SAMLIdentityProviders.Get(ctx, samlidentityproviders.GetRequest{IdentityProviderID: page.Data[0].Id})
```

Supply exactly one metadata source on create or validation. Update pointers preserve omission and explicit false. Setting `UpdateRequest.AllowLoginWithDefaults` to false disables default login and clears all defaults. A non-nil pointer to an empty default field sends null. Disable enforcement before deletion. File-managed configurations are read-only. Users and grants remain after deletion.

### SAML role mappings

Use `client.SAMLIdentityProviders.ListRoleMappings`, `AddRoleMapping`, `UpdateRoleMapping` and `RemoveRoleMapping`. Requests use `IdentityProviderID` and item writes use `MappingID`. Update pointer fields preserve on nil. A non-nil organization pointer with both IDs empty sends null. A role ID without an organization ID returns an error. Empty assignment lists clear those assignments. Removing the last required login or admin mapping fails.

Mapping priority follows configuration order. For custom space roles and project roles, the first matching rule for each resource wins. Built-in space roles use the most permissive matching built-in role. Adding a mapping places it last; updating it preserves its position. Removing and re-adding it moves it to the end and can change effective roles for users who match multiple rules.

For existing users, changes to stored role assignments apply at their next successful SAML login only when `SyncUserRoles` is true. Mapping changes do not revoke current sessions or API keys.

For a mapping PATCH, keep these project-role states distinct. Use an initialized empty slice to clear assignments. A nil slice leaves this mapping unmanaged. With role sync enabled, manual project roles are preserved only when every mapping is unmanaged. A nil pointer leaves the mapping unchanged.

```go
request := samlidentityproviders.UpdateRoleMappingRequest{
    IdentityProviderID: idpID,
    MappingID: mappingID,
}
// Omit project_roles: leave the mapping unchanged.
request.ProjectRoles = nil

// Send project_roles: [] to manage and clear assignments.
clearProjects := []samlidentityproviders.ProjectRole{}
request.ProjectRoles = &clearProjects

// Send project_roles: null to leave this mapping unmanaged.
var unmanagedProjects []samlidentityproviders.ProjectRole
request.ProjectRoles = &unmanagedProjects
```

`AddRoleMapping` accepts the same project-role values through `RoleMappingInput.ProjectRoles`. Omission and null both leave a new mapping unmanaged. An empty array enables management with no project assignments. A zero `OrganizationRole` omits the organization; this has the same effect as null when creating a mapping.
