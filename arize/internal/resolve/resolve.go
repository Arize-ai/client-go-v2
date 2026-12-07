// Package resolve implements name-or-ID lookup for Arize resources.
//
// Each FindXID helper accepts a string that is either a base64-encoded resource
// ID or a human-readable name, plus parent context fields (e.g. space) needed
// to disambiguate names. If the input looks like an ID, it is returned as-is.
// Otherwise the helper paginates the appropriate List endpoint with a name +
// parent filter until it finds an exact name match.
//
// Helpers return ResourceNotFoundError when a name cannot be resolved.
package resolve

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
)

// listPageSize is the per-page limit used while resolving names.
const listPageSize = 100

// ResourceNotFoundError is returned when a resource name cannot be resolved
// to an ID. Its zero-allocation Error() format includes the resource type,
// the name that was searched for, optional list of names that were observed,
// and an optional hint about how to recover.
type ResourceNotFoundError struct {
	ResourceType string
	Name         string
	Available    []string
	Hint         string
}

// AmbiguousNameError is returned when a resource name matches more than one
// resource (e.g. a space name shared across different organizations). The
// caller should pass a resource ID instead of the name to disambiguate.
type AmbiguousNameError struct {
	ResourceType string
	Name         string
	MatchingIDs  []string
}

func (e *AmbiguousNameError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Multiple %ss named %q found. ", e.ResourceType, e.Name)
	fmt.Fprintf(&b, "Use a %s ID to disambiguate. ", e.ResourceType)
	fmt.Fprintf(&b, "Matching IDs: %s", strings.Join(e.MatchingIDs, ", "))
	return b.String()
}

func (e *ResourceNotFoundError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %q not found", e.ResourceType, e.Name)
	if len(e.Available) > 0 {
		fmt.Fprintf(&b, ". Available %ss: %s", e.ResourceType, strings.Join(e.Available, ", "))
	}
	if e.Hint != "" {
		fmt.Fprintf(&b, ". %s", e.Hint)
	}
	return b.String()
}

// IsResourceID returns true if value looks like a base64-encoded Arize global
// resource ID (decodes to a string containing a colon). Names that happen to
// be valid base64 of the right shape are extremely unlikely to also decode to
// a string containing a colon.
func IsResourceID(value string) bool {
	if value == "" {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return false
	}
	return strings.Contains(string(decoded), ":")
}

// ResolveSpaceFilter classifies a space input into the space_id / space_name
// query params used by space-scoped list endpoints. When space is empty, both
// returns are nil. When space looks like a resource ID, spaceID is set and
// spaceName is nil. Otherwise spaceName is set (substring filter on the
// server) and spaceID is nil.
//
// Typical call site:
//
//	params.SpaceId, params.SpaceName = resolve.ResolveSpaceFilter(req.Space)
func ResolveSpaceFilter(space string) (spaceID, spaceName *string) {
	if space == "" {
		return nil, nil
	}
	if IsResourceID(space) {
		return &space, nil
	}
	return nil, &space
}

// applySpaceFilter wires a space (passed as either an ID or a name) into the
// space_id / space_name query params used by every space-scoped list call.
type spaceFilter struct {
	spaceID   *string
	spaceName *string
}

func resolveSpaceFilter(space string) spaceFilter {
	id, name := ResolveSpaceFilter(space)
	return spaceFilter{spaceID: id, spaceName: name}
}

// requireParent constructs a ResourceNotFoundError when a name lookup needs a
// parent context (typically space) that the caller didn't provide.
func requireParent(resourceType, name, parent string) error {
	return &ResourceNotFoundError{
		ResourceType: resourceType,
		Name:         name,
		Hint: fmt.Sprintf(
			"Provide '%s' so the %s name can be resolved, or provide the %s ID instead of the name.",
			parent, resourceType, resourceType,
		),
	}
}

// FindSpaceID resolves a space ID or name to a space ID.
//
// Returns AmbiguousNameError if multiple spaces share the same name (e.g.
// across different organizations). Pass a space ID to disambiguate.
func FindSpaceID(ctx context.Context, gen *generated.ClientWithResponses, space string) (string, error) {
	if IsResourceID(space) {
		return space, nil
	}
	var matches []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListSpacesParams{Name: &space, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListSpacesWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, s := range resp.JSON200.Spaces {
			if s.Name == space {
				matches = append(matches, s.Id)
			}
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	if len(matches) > 1 {
		return "", &AmbiguousNameError{ResourceType: "space", Name: space, MatchingIDs: matches}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return "", &ResourceNotFoundError{ResourceType: "space", Name: space}
}

// FindOrganizationID resolves an organization ID or name to an ID.
func FindOrganizationID(ctx context.Context, gen *generated.ClientWithResponses, organization string) (string, error) {
	if IsResourceID(organization) {
		return organization, nil
	}
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListOrganizationsParams{Name: &organization, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListOrganizationsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, o := range resp.JSON200.Organizations {
			if o.Name == organization {
				return o.Id, nil
			}
			available = append(available, o.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "organization", Name: organization, Available: available}
}

// FindRoleID resolves a role ID or name to an ID.
func FindRoleID(ctx context.Context, gen *generated.ClientWithResponses, role string) (string, error) {
	if IsResourceID(role) {
		return role, nil
	}
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListRolesParams{Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListRolesWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, r := range resp.JSON200.Roles {
			if r.Name == role {
				return r.Id, nil
			}
			available = append(available, r.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "role", Name: role, Available: available}
}

// FindProjectID resolves a project ID or name to an ID. Space (ID or name) is
// required when project is a name.
func FindProjectID(ctx context.Context, gen *generated.ClientWithResponses, project, space string) (string, error) {
	if IsResourceID(project) {
		return project, nil
	}
	if space == "" {
		return "", requireParent("project", project, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListProjectsParams{Name: &project, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListProjectsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, pr := range resp.JSON200.Projects {
			if pr.Name == project {
				return pr.Id, nil
			}
			available = append(available, pr.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "project", Name: project, Available: available}
}

// FindDatasetID resolves a dataset ID or name to an ID. Space (ID or name) is
// required when dataset is a name.
func FindDatasetID(ctx context.Context, gen *generated.ClientWithResponses, dataset, space string) (string, error) {
	if IsResourceID(dataset) {
		return dataset, nil
	}
	if space == "" {
		return "", requireParent("dataset", dataset, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListDatasetsParams{Name: &dataset, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListDatasetsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, d := range resp.JSON200.Datasets {
			if d.Name == dataset {
				return d.Id, nil
			}
			available = append(available, d.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "dataset", Name: dataset, Available: available}
}

// FindExperimentID resolves an experiment ID or name to an ID. Either dataset
// or space is required when experiment is a name; space is also required when
// dataset is itself passed as a name.
//
// Scoping the search by dataset finds at most one match, because experiment
// names are unique within a dataset. Scoping by space alone spans both
// experiments associated with a dataset and those without one, and those are
// only unique within their own separate scopes — so a space can hold several
// experiments sharing a name (one per dataset, plus one with no dataset). In
// that case every match is collected and AmbiguousNameError is returned; pass
// dataset or an experiment ID to disambiguate.
func FindExperimentID(ctx context.Context, gen *generated.ClientWithResponses, experiment, dataset, space string) (string, error) {
	if IsResourceID(experiment) {
		return experiment, nil
	}
	if dataset == "" && space == "" {
		return "", &ResourceNotFoundError{
			ResourceType: "experiment",
			Name:         experiment,
			Hint: "Provide 'dataset' or 'space' so the experiment name can be " +
				"resolved, or provide the experiment ID instead of the name.",
		}
	}
	if dataset == "" {
		return findExperimentIDInSpace(ctx, gen, experiment, space)
	}
	if !IsResourceID(dataset) && space == "" {
		return "", &ResourceNotFoundError{
			ResourceType: "experiment",
			Name:         experiment,
			Hint: "Provide 'space' so the dataset name can be resolved, " +
				"which is needed to resolve the experiment name. Alternatively, " +
				"provide the experiment ID, or the dataset ID instead of the name.",
		}
	}
	datasetID, err := FindDatasetID(ctx, gen, dataset, space)
	if err != nil {
		return "", err
	}
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListExperimentsParams{DatasetId: &datasetID, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListExperimentsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, e := range resp.JSON200.Experiments {
			// Unique per dataset, so the first exact match is the only one.
			if e.Name == experiment {
				return e.Id, nil
			}
			available = append(available, e.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "experiment", Name: experiment, Available: available}
}

// findExperimentIDInSpace resolves an experiment name within a space, with no
// dataset to narrow the search. Uniqueness isn't guaranteed at this scope, so
// every page is read and every exact match collected before deciding.
func findExperimentIDInSpace(ctx context.Context, gen *generated.ClientWithResponses, experiment, space string) (string, error) {
	spaceID, err := FindSpaceID(ctx, gen, space)
	if err != nil {
		return "", err
	}
	var available, matches []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListExperimentsParams{SpaceId: &spaceID, Name: &experiment, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListExperimentsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, e := range resp.JSON200.Experiments {
			if e.Name == experiment {
				matches = append(matches, e.Id)
				continue
			}
			available = append(available, e.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	if len(matches) > 1 {
		return "", &AmbiguousNameError{ResourceType: "experiment", Name: experiment, MatchingIDs: matches}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return "", &ResourceNotFoundError{ResourceType: "experiment", Name: experiment, Available: available}
}

// FindPromptID resolves a prompt ID or name to an ID. Space (ID or name) is
// required when prompt is a name.
func FindPromptID(ctx context.Context, gen *generated.ClientWithResponses, prompt, space string) (string, error) {
	if IsResourceID(prompt) {
		return prompt, nil
	}
	if space == "" {
		return "", requireParent("prompt", prompt, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListPromptsParams{Name: &prompt, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListPromptsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, pr := range resp.JSON200.Prompts {
			if pr.Name == prompt {
				return pr.Id, nil
			}
			available = append(available, pr.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "prompt", Name: prompt, Available: available}
}

// FindEvaluatorID resolves an evaluator ID or name to an ID. Space (ID or
// name) is required when evaluator is a name. The default evaluator list
// leaves out Decision Judge evaluators, so a name that is not found there is
// looked up again among Decision Judge evaluators.
func FindEvaluatorID(ctx context.Context, gen *generated.ClientWithResponses, evaluator, space string) (string, error) {
	dj := generated.EvaluatorTypeDECISIONJUDGE
	return findEvaluatorID(ctx, gen, evaluator, space, []*generated.EvaluatorType{nil, &dj})
}

// FindEvaluatorIDOfType resolves an evaluator ID or name to an ID, looking a
// name up only among evaluators of evaluatorType. Space (ID or name) is
// required when evaluator is a name.
func FindEvaluatorIDOfType(ctx context.Context, gen *generated.ClientWithResponses, evaluator, space string, evaluatorType generated.EvaluatorType) (string, error) {
	return findEvaluatorID(ctx, gen, evaluator, space, []*generated.EvaluatorType{&evaluatorType})
}

func findEvaluatorID(ctx context.Context, gen *generated.ClientWithResponses, evaluator, space string, types []*generated.EvaluatorType) (string, error) {
	if IsResourceID(evaluator) {
		return evaluator, nil
	}
	if space == "" {
		return "", requireParent("evaluator", evaluator, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	for i, evaluatorType := range types {
		var cursor string
		for {
			p := &generated.ListEvaluatorsParams{Name: &evaluator, Type: evaluatorType, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
			if cursor != "" {
				p.Cursor = &cursor
			}
			resp, err := gen.ListEvaluatorsWithResponse(ctx, p)
			if err != nil {
				return "", err
			}
			if i > 0 && isUnsupportedFilter(resp.HTTPResponse) {
				break
			}
			if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
				return "", err
			}
			for _, ev := range resp.JSON200.Evaluators {
				if ev.Name == evaluator {
					return ev.Id, nil
				}
				available = appendUnique(available, ev.Name)
			}
			if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
				break
			}
			cursor = *resp.JSON200.Pagination.NextCursor
		}
	}
	return "", &ResourceNotFoundError{ResourceType: "evaluator", Name: evaluator, Available: available}
}

// isUnsupportedFilter reports whether a fallback list call was rejected by a
// server that predates the opt-in type or provider value. Such servers answer
// 400 or 422 instead of an empty page, which for a name lookup means not found.
func isUnsupportedFilter(resp *http.Response) bool {
	return resp != nil && (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity)
}

// appendUnique appends name unless it is already present. A name lookup that
// pages through several filtered lists can see the same name more than once.
func appendUnique(names []string, name string) []string {
	for _, n := range names {
		if n == name {
			return names
		}
	}
	return append(names, name)
}

// FindAnnotationConfigID resolves an annotation config ID or name to an ID.
// Space (ID or name) is required when annotationConfig is a name. Annotation
// configs are returned by the API as a oneof discriminated union; this helper
// re-marshals each entry to extract its base Id/Name fields.
func FindAnnotationConfigID(ctx context.Context, gen *generated.ClientWithResponses, annotationConfig, space string) (string, error) {
	if IsResourceID(annotationConfig) {
		return annotationConfig, nil
	}
	if space == "" {
		return "", requireParent("annotation config", annotationConfig, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListAnnotationConfigsParams{Name: &annotationConfig, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListAnnotationConfigsWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, cfg := range resp.JSON200.AnnotationConfigs {
			id, name, ok := annotationConfigIDAndName(cfg)
			if !ok {
				continue
			}
			if name == annotationConfig {
				return id, nil
			}
			available = append(available, name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "annotation config", Name: annotationConfig, Available: available}
}

// annotationConfigIDAndName extracts (id, name) from a oneof AnnotationConfig
// by re-marshalling to JSON and unmarshalling only the shared id/name fields.
func annotationConfigIDAndName(cfg generated.AnnotationConfig) (string, string, bool) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", "", false
	}
	var base struct {
		Id   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(b, &base); err != nil {
		return "", "", false
	}
	return base.Id, base.Name, true
}

// FindAnnotationQueueID resolves an annotation queue ID or name to an ID.
// Space (ID or name) is required when annotationQueue is a name.
func FindAnnotationQueueID(ctx context.Context, gen *generated.ClientWithResponses, annotationQueue, space string) (string, error) {
	if IsResourceID(annotationQueue) {
		return annotationQueue, nil
	}
	if space == "" {
		return "", requireParent("annotation queue", annotationQueue, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListAnnotationQueuesParams{Name: &annotationQueue, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListAnnotationQueuesWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, q := range resp.JSON200.AnnotationQueues {
			if q.Name == annotationQueue {
				return q.Id, nil
			}
			available = append(available, q.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "annotation queue", Name: annotationQueue, Available: available}
}

// FindAIIntegrationID resolves an AI integration ID or name to an ID. Space
// (ID or name) is required when integration is a name. The default list
// leaves out the Decision-Judge-only providers, so a name that is not found
// there is looked up again for each of those providers.
func FindAIIntegrationID(ctx context.Context, gen *generated.ClientWithResponses, integration, space string) (string, error) {
	if IsResourceID(integration) {
		return integration, nil
	}
	if space == "" {
		return "", requireParent("AI integration", integration, "space")
	}
	sf := resolveSpaceFilter(space)
	providers := []*generated.AiIntegrationProvider{nil}
	for _, p := range []generated.AiIntegrationProvider{
		generated.AiIntegrationProviderTYPESAFEAI,
		generated.AiIntegrationProviderPERPLEXITY,
		generated.AiIntegrationProviderCLOUDFLARE,
	} {
		providers = append(providers, &p)
	}
	var available []string
	limit := listPageSize
	for i, provider := range providers {
		var cursor string
		for {
			p := &generated.ListAiIntegrationsParams{Name: &integration, Provider: provider, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
			if cursor != "" {
				p.Cursor = &cursor
			}
			resp, err := gen.ListAiIntegrationsWithResponse(ctx, p)
			if err != nil {
				return "", err
			}
			if i > 0 && isUnsupportedFilter(resp.HTTPResponse) {
				break
			}
			if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
				return "", err
			}
			for _, ai := range resp.JSON200.AiIntegrations {
				if ai.Name == integration {
					return ai.Id, nil
				}
				available = appendUnique(available, ai.Name)
			}
			if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
				break
			}
			cursor = *resp.JSON200.Pagination.NextCursor
		}
	}
	return "", &ResourceNotFoundError{ResourceType: "AI integration", Name: integration, Available: available}
}

// FindIntegrationID resolves an integration ID or name to an ID for the
// /v2/integrations endpoint. Integration names are unique per (account, type),
// so integrationType is required when integration is a name; it selects which
// backing collection the list endpoint searches. Space (ID or name) is
// optional and, when provided, narrows the search to integrations visible in
// that space. Integrations are returned by the API as a oneof discriminated
// union; this helper re-marshals each entry to extract its base Id/Name fields.
// A miss on the default LLM list is retried with explicit filters for
// Azure OpenAI and the Decision Judge providers.
func FindIntegrationID(ctx context.Context, gen *generated.ClientWithResponses, integration, space string, integrationType generated.IntegrationType) (string, error) {
	if IsResourceID(integration) {
		return integration, nil
	}
	if integrationType == "" {
		return "", &ResourceNotFoundError{
			ResourceType: "integration",
			Name:         integration,
			Hint: "Provide 'type' so the integration name can be resolved " +
				"(names are unique per account and type), or provide the " +
				"integration ID instead of the name.",
		}
	}
	sf := resolveSpaceFilter(space)
	providers := []*generated.LlmIntegrationProvider{nil}
	if integrationType == generated.IntegrationTypeLLM {
		for _, p := range []generated.LlmIntegrationProvider{
			generated.LlmIntegrationProviderTYPESAFEAI,
			generated.LlmIntegrationProviderPERPLEXITY,
			generated.LlmIntegrationProviderCLOUDFLARE,
			generated.LlmIntegrationProviderAZUREOPENAI,
		} {
			providers = append(providers, &p)
		}
	}
	var available []string
	limit := listPageSize
	for i, provider := range providers {
		var cursor string
		for {
			p := &generated.ListIntegrationsParams{Type: &integrationType, Provider: provider, Name: &integration, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
			if cursor != "" {
				p.Cursor = &cursor
			}
			resp, err := gen.ListIntegrationsWithResponse(ctx, p)
			if err != nil {
				return "", err
			}
			if i > 0 && isUnsupportedFilter(resp.HTTPResponse) {
				break
			}
			if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
				return "", err
			}
			for _, it := range resp.JSON200.Integrations {
				id, name, ok := integrationIDAndName(it)
				if !ok {
					continue
				}
				if name == integration {
					return id, nil
				}
				available = appendUnique(available, name)
			}
			if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
				break
			}
			cursor = *resp.JSON200.Pagination.NextCursor
		}
	}
	return "", &ResourceNotFoundError{ResourceType: "integration", Name: integration, Available: available}
}

// integrationIDAndName extracts (id, name) from a oneof Integration by
// re-marshalling to JSON and unmarshalling only the shared id/name fields.
func integrationIDAndName(it generated.Integration) (string, string, bool) {
	b, err := json.Marshal(it)
	if err != nil {
		return "", "", false
	}
	var base struct {
		Id   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(b, &base); err != nil {
		return "", "", false
	}
	return base.Id, base.Name, true
}

// FindTaskID resolves a task ID or name to an ID. Space (ID or name) is
// required when task is a name. The default task list leaves out Decision
// Judge evaluation tasks, so a name that is not found is looked up again
// among those tasks.
func FindTaskID(ctx context.Context, gen *generated.ClientWithResponses, task, space string) (string, error) {
	if IsResourceID(task) {
		return task, nil
	}
	if space == "" {
		return "", requireParent("task", task, "space")
	}
	sf := resolveSpaceFilter(space)
	var available []string
	limit := listPageSize
	dj := generated.TaskTypeDECISIONJUDGEEVALUATION
	for i, taskType := range []*generated.TaskType{nil, &dj} {
		var cursor string
		for {
			p := &generated.ListTasksParams{Name: &task, Type: taskType, Limit: &limit, SpaceId: sf.spaceID, SpaceName: sf.spaceName}
			if cursor != "" {
				p.Cursor = &cursor
			}
			resp, err := gen.ListTasksWithResponse(ctx, p)
			if err != nil {
				return "", err
			}
			if i > 0 && isUnsupportedFilter(resp.HTTPResponse) {
				break
			}
			if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
				return "", err
			}
			for _, t := range resp.JSON200.Tasks {
				if t.Name == task {
					return t.Id, nil
				}
				available = appendUnique(available, t.Name)
			}
			if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
				break
			}
			cursor = *resp.JSON200.Pagination.NextCursor
		}
	}
	return "", &ResourceNotFoundError{ResourceType: "task", Name: task, Available: available}
}

// FindUserID resolves a user ID or email address to a user ID. When the input
// is a base64-encoded ID it is returned as-is. Otherwise it is treated as an
// email address and matched case-insensitively (exact) against the users list
// endpoint, which is filtered server-side by the email substring. Returns
// ResourceNotFoundError when no user has that email.
//
// Emails are unique within an account, so the first exact match wins; there is
// no AmbiguousNameError path.
func FindUserID(ctx context.Context, gen *generated.ClientWithResponses, user string) (string, error) {
	if IsResourceID(user) {
		return user, nil
	}
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListUsersParams{Email: &user, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListUsersWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, u := range resp.JSON200.Users {
			if strings.EqualFold(string(u.Email), user) {
				return u.Id, nil
			}
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "user", Name: user}
}

// FindWebhookID resolves a webhook ID or name to an ID. Organization (ID or
// name) is required when webhook is a name, since webhook names are unique
// only within an organization.
func FindWebhookID(ctx context.Context, gen *generated.ClientWithResponses, webhook, organization string) (string, error) {
	if IsResourceID(webhook) {
		return webhook, nil
	}
	if organization == "" {
		return "", requireParent("webhook", webhook, "organization")
	}
	orgID, err := FindOrganizationID(ctx, gen, organization)
	if err != nil {
		return "", err
	}
	var available []string
	limit := listPageSize
	var cursor string
	for {
		p := &generated.ListWebhooksParams{OrgId: &orgID, Name: &webhook, Limit: &limit}
		if cursor != "" {
			p.Cursor = &cursor
		}
		resp, err := gen.ListWebhooksWithResponse(ctx, p)
		if err != nil {
			return "", err
		}
		if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
			return "", err
		}
		for _, w := range resp.JSON200.Webhooks {
			if w.Name == webhook {
				return w.Id, nil
			}
			available = append(available, w.Name)
		}
		if !resp.JSON200.Pagination.HasMore || resp.JSON200.Pagination.NextCursor == nil {
			break
		}
		cursor = *resp.JSON200.Pagination.NextCursor
	}
	return "", &ResourceNotFoundError{ResourceType: "webhook", Name: webhook, Available: available}
}
