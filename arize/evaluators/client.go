package evaluators

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/optfields"
	"github.com/Arize-ai/client-go-v2/arize/internal/prerelease"
	"github.com/Arize-ai/client-go-v2/arize/internal/resolve"
)

// Client provides access to the Arize Evaluators API.
type Client struct {
	gen *generated.ClientWithResponses
}

// New constructs a Client from a generated ClientWithResponses.
func New(gen *generated.ClientWithResponses) *Client {
	return &Client{gen: gen}
}

// List returns a paginated list of evaluators. Defaults to a page size of 50.
// Decision Judge evaluators are returned only when req.Type is
// EvaluatorTypeDecisionJudge.
func (c *Client) List(ctx context.Context, req ListRequest) (*ListEvaluators, error) {
	prerelease.Warn("evaluators.list", prerelease.Beta)
	params := &generated.ListEvaluatorsParams{
		Name:   optfields.PtrIfSet(req.Name),
		Type:   optfields.PtrIfSet(req.Type),
		Limit:  optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor: optfields.PtrIfSet(req.Cursor),
	}
	params.SpaceId, params.SpaceName = resolve.ResolveSpaceFilter(req.Space)
	resp, err := c.gen.ListEvaluatorsWithResponse(ctx, params)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// ListTemplates returns the built-in LLM-as-a-judge evaluator templates. The
// catalog is identical for every caller and is not paginated. Map a template's
// fields onto the template config of CreateTemplateEvaluator to create an
// evaluator from it.
func (c *Client) ListTemplates(ctx context.Context) (*ListEvaluatorTemplates, error) {
	prerelease.Warn("evaluators.list_templates", prerelease.Alpha)
	resp, err := c.gen.ListEvaluatorTemplatesWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Get returns a single evaluator, resolving by name or ID. When
// req.VersionID is set it returns that specific version; otherwise it returns
// the latest version.
func (c *Client) Get(ctx context.Context, req GetRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.get", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.GetEvaluatorWithResponse(ctx, id, &generated.GetEvaluatorParams{
		VersionId: optfields.PtrIfSet(req.VersionID),
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Create creates a new evaluator with its initial version, resolving the
// parent space by name or ID. The evaluator's type is derived from
// req.Version (Template -> template, Code -> code).
func (c *Client) Create(ctx context.Context, req CreateRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.create", prerelease.Beta)
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	version, evalType, err := buildVersionCreate(req.Version)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorWithResponse(ctx, generated.CreateEvaluatorJSONRequestBody{
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		SpaceId:     spaceID,
		Type:        evalType,
		Version:     version,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// Update updates an existing evaluator's metadata, resolving by name or ID.
// Only non-nil patch fields are sent; nil fields are left unchanged. Returns
// ErrNoUpdateFields without contacting the server when no patch field is set.
func (c *Client) Update(ctx context.Context, req UpdateRequest) (*Evaluator, error) {
	prerelease.Warn("evaluators.update", prerelease.Beta)
	if req.Name == nil && req.Description == nil {
		return nil, ErrNoUpdateFields
	}
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if req.Name != nil {
		body["name"] = *req.Name
	}
	if req.Description != nil {
		if *req.Description == "" {
			body["description"] = nil
		} else {
			body["description"] = *req.Description
		}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("evaluators: marshal update body: %w", err)
	}
	resp, err := c.gen.UpdateEvaluatorWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Delete removes an evaluator, resolving by name or ID.
func (c *Client) Delete(ctx context.Context, req DeleteRequest) error {
	prerelease.Warn("evaluators.delete", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return err
	}
	resp, err := c.gen.DeleteEvaluatorWithResponse(ctx, id)
	if err != nil {
		return err
	}
	return apierrors.CheckResponse(resp.HTTPResponse, resp.Body)
}

// ListVersions returns a paginated list of versions for an evaluator,
// resolving the evaluator by name or ID. Defaults to a page size of 50.
func (c *Client) ListVersions(ctx context.Context, req ListVersionsRequest) (*ListEvaluatorVersions, error) {
	prerelease.Warn("evaluators.list_versions", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.ListEvaluatorVersionsWithResponse(ctx, id, &generated.ListEvaluatorVersionsParams{
		Limit:  optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor: optfields.PtrIfSet(req.Cursor),
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// DeleteVersions deletes a batch of versions belonging to an evaluator,
// resolving the evaluator by name or ID. The delete is partial-tolerant:
// versions that exist and belong to the evaluator are deleted; requested IDs
// that were not deleted are returned in NotDeletedVersionIds. A successful
// response has Completed true because the request finished; that does not
// mean every requested ID was found and deleted.
func (c *Client) DeleteVersions(ctx context.Context, req DeleteVersionsRequest) (*DeleteEvaluatorVersions, error) {
	prerelease.Warn("evaluators.delete_versions", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	body := generated.DeleteEvaluatorVersionsJSONRequestBody{
		VersionIds: req.VersionIDs,
	}
	resp, err := c.gen.DeleteEvaluatorVersionsWithResponse(ctx, id, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// CreateVersion appends a new version to an existing evaluator, resolving the
// evaluator by name or ID. The version's kind (set via req.Version) must match
// the parent evaluator's type.
func (c *Client) CreateVersion(ctx context.Context, req CreateVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.create_version", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	version, _, err := buildVersionCreate(req.Version)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorVersionWithResponse(ctx, id, version)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// GetVersion returns a single evaluator version by its ID. Version IDs are
// pure IDs with no name resolution.
func (c *Client) GetVersion(ctx context.Context, req GetVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.get_version", prerelease.Beta)
	resp, err := c.gen.GetEvaluatorVersionWithResponse(ctx, req.VersionID)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// CreateTemplateEvaluator creates a TEMPLATE evaluator with its initial
// version in one call. It is equivalent to Create with Version.Template set.
func (c *Client) CreateTemplateEvaluator(ctx context.Context, req CreateTemplateEvaluatorRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.create_template_evaluator", prerelease.Beta)
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateTemplateEvaluatorVersionRequest(generated.CreateTemplateEvaluatorVersionRequest{
		CommitMessage:  req.CommitMessage,
		TemplateConfig: req.Config,
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorWithResponse(ctx, generated.CreateEvaluatorJSONRequestBody{
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		SpaceId:     spaceID,
		Type:        generated.EvaluatorTypeTEMPLATE,
		Version:     version,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateCodeEvaluator creates a CODE evaluator with its initial version in one
// call. It is equivalent to Create with Version.Code set.
func (c *Client) CreateCodeEvaluator(ctx context.Context, req CreateCodeEvaluatorRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.create_code_evaluator", prerelease.Beta)
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	code, err := buildCodeConfig(req.Config)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateCodeEvaluatorVersionRequest(generated.CreateCodeEvaluatorVersionRequest{
		CommitMessage: req.CommitMessage,
		CodeConfig:    code,
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorWithResponse(ctx, generated.CreateEvaluatorJSONRequestBody{
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		SpaceId:     spaceID,
		Type:        generated.EvaluatorTypeCODE,
		Version:     version,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateRemoteEvaluator creates a REMOTE evaluator backed by an existing
// EVALUATOR integration. It is equivalent to Create with Version.Remote set.
// Requires an Enterprise account.
func (c *Client) CreateRemoteEvaluator(ctx context.Context, req CreateRemoteEvaluatorRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.create_remote_evaluator", prerelease.Beta)
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateRemoteEvaluatorVersionRequest(generated.CreateRemoteEvaluatorVersionRequest{
		CommitMessage: req.CommitMessage,
		RemoteConfig:  generated.RemoteConfigInput{IntegrationId: req.IntegrationID},
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorWithResponse(ctx, generated.CreateEvaluatorJSONRequestBody{
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		SpaceId:     spaceID,
		Type:        generated.EvaluatorTypeREMOTE,
		Version:     version,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateDecisionJudgeEvaluator creates a DECISION_JUDGE evaluator with its
// initial version in one call. It is equivalent to Create with
// Version.DecisionJudge set. Requires Decision Judge to be enabled for the
// account; otherwise the server returns 403.
func (c *Client) CreateDecisionJudgeEvaluator(ctx context.Context, req CreateDecisionJudgeEvaluatorRequest) (*EvaluatorWithVersion, error) {
	prerelease.Warn("evaluators.create_decision_judge_evaluator", prerelease.Beta)
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	version, err := buildDecisionJudgeVersion(req.CommitMessage, req.Config)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorWithResponse(ctx, generated.CreateEvaluatorJSONRequestBody{
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		SpaceId:     spaceID,
		Type:        generated.EvaluatorTypeDECISIONJUDGE,
		Version:     version,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateTemplateVersion appends a new TEMPLATE version to an existing
// evaluator. It is equivalent to CreateVersion with Version.Template set.
func (c *Client) CreateTemplateVersion(ctx context.Context, req CreateTemplateVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.create_template_version", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateTemplateEvaluatorVersionRequest(generated.CreateTemplateEvaluatorVersionRequest{
		CommitMessage:  req.CommitMessage,
		TemplateConfig: req.Config,
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorVersionWithResponse(ctx, id, version)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateCodeVersion appends a new CODE version to an existing evaluator. It is
// equivalent to CreateVersion with Version.Code set.
func (c *Client) CreateCodeVersion(ctx context.Context, req CreateCodeVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.create_code_version", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	code, err := buildCodeConfig(req.Config)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateCodeEvaluatorVersionRequest(generated.CreateCodeEvaluatorVersionRequest{
		CommitMessage: req.CommitMessage,
		CodeConfig:    code,
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorVersionWithResponse(ctx, id, version)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateRemoteVersion appends a new REMOTE version to an existing evaluator,
// optionally switching to a different EVALUATOR integration. It is equivalent
// to CreateVersion with Version.Remote set.
func (c *Client) CreateRemoteVersion(ctx context.Context, req CreateRemoteVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.create_remote_version", prerelease.Beta)
	id, err := resolve.FindEvaluatorID(ctx, c.gen, req.Evaluator, req.Space)
	if err != nil {
		return nil, err
	}
	var version generated.CreateEvaluatorVersionRequest
	if err := version.FromCreateRemoteEvaluatorVersionRequest(generated.CreateRemoteEvaluatorVersionRequest{
		CommitMessage: req.CommitMessage,
		RemoteConfig:  generated.RemoteConfigInput{IntegrationId: req.IntegrationID},
	}); err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorVersionWithResponse(ctx, id, version)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// CreateDecisionJudgeVersion appends a new DECISION_JUDGE version to an
// existing Decision Judge evaluator. It is equivalent to CreateVersion with
// Version.DecisionJudge set. The version replaces the whole configuration,
// including every question. A name is looked up only among Decision Judge
// evaluators.
func (c *Client) CreateDecisionJudgeVersion(ctx context.Context, req CreateDecisionJudgeVersionRequest) (*EvaluatorVersion, error) {
	prerelease.Warn("evaluators.create_decision_judge_version", prerelease.Beta)
	id, err := resolve.FindEvaluatorIDOfType(ctx, c.gen, req.Evaluator, req.Space, generated.EvaluatorTypeDECISIONJUDGE)
	if err != nil {
		return nil, err
	}
	version, err := buildDecisionJudgeVersion(req.CommitMessage, req.Config)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.CreateEvaluatorVersionWithResponse(ctx, id, version)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// buildVersionCreate translates a public VersionConfig into the generated
// version-create union and reports the derived evaluator type. Exactly one of
// Template, Code, or Remote must be set.
func buildVersionCreate(v VersionConfig) (generated.CreateEvaluatorVersionRequest, generated.EvaluatorType, error) {
	var out generated.CreateEvaluatorVersionRequest
	setCount := 0
	if v.Template != nil {
		setCount++
	}
	if v.Code != nil {
		setCount++
	}
	if v.Remote != nil {
		setCount++
	}
	if v.DecisionJudge != nil {
		setCount++
	}
	if setCount > 1 {
		return out, "", ErrConflictingVersionConfig
	}
	switch {
	case v.Template != nil:
		err := out.FromCreateTemplateEvaluatorVersionRequest(generated.CreateTemplateEvaluatorVersionRequest{
			CommitMessage:  v.CommitMessage,
			TemplateConfig: *v.Template,
		})
		return out, generated.EvaluatorTypeTEMPLATE, err
	case v.Code != nil:
		code, err := buildCodeConfig(*v.Code)
		if err != nil {
			return out, "", err
		}
		err = out.FromCreateCodeEvaluatorVersionRequest(generated.CreateCodeEvaluatorVersionRequest{
			CommitMessage: v.CommitMessage,
			CodeConfig:    code,
		})
		return out, generated.EvaluatorTypeCODE, err
	case v.Remote != nil:
		err := out.FromCreateRemoteEvaluatorVersionRequest(generated.CreateRemoteEvaluatorVersionRequest{
			CommitMessage: v.CommitMessage,
			RemoteConfig:  *v.Remote,
		})
		return out, generated.EvaluatorTypeREMOTE, err
	case v.DecisionJudge != nil:
		out, err := buildDecisionJudgeVersion(v.CommitMessage, *v.DecisionJudge)
		return out, generated.EvaluatorTypeDECISIONJUDGE, err
	default:
		return out, "", fmt.Errorf("evaluators: VersionConfig requires exactly one of Template, Code, Remote, or DecisionJudge")
	}
}

// buildDecisionJudgeVersion translates a public DecisionJudgeConfigInput into
// the generated version-create union, setting each question's type
// discriminator.
func buildDecisionJudgeVersion(commitMessage string, c DecisionJudgeConfigInput) (generated.CreateEvaluatorVersionRequest, error) {
	var out generated.CreateEvaluatorVersionRequest
	questions := make([]generated.DecisionJudgeQuestionInput, len(c.Questions))
	for i, q := range c.Questions {
		built, err := buildDecisionJudgeQuestion(q)
		if err != nil {
			return out, fmt.Errorf("evaluators: question %d: %w", i, err)
		}
		questions[i] = built
	}
	err := out.FromCreateDecisionJudgeEvaluatorVersionRequest(generated.CreateDecisionJudgeEvaluatorVersionRequest{
		CommitMessage: commitMessage,
		DecisionJudgeConfig: generated.DecisionJudgeConfigInput{
			AiIntegrationId: c.AIIntegrationID,
			ModelName:       c.ModelName,
			StateTemplate:   c.StateTemplate,
			Questions:       questions,
		},
	})
	return out, err
}

func buildDecisionJudgeQuestion(q DecisionJudgeQuestionInput) (generated.DecisionJudgeQuestionInput, error) {
	var out generated.DecisionJudgeQuestionInput
	set := 0
	for _, present := range []bool{q.Boolean != nil, q.Choice != nil, q.Score != nil} {
		if present {
			set++
		}
	}
	if set != 1 {
		return out, ErrInvalidDecisionJudgeQuestion
	}
	switch {
	case q.Boolean != nil:
		return out, out.FromDecisionJudgeBooleanQuestionInput(*q.Boolean)
	case q.Choice != nil:
		return out, out.FromDecisionJudgeChoiceQuestionInput(*q.Choice)
	default:
		return out, out.FromDecisionJudgeScoreQuestionInput(*q.Score)
	}
}

// DecisionJudgeConfigToInput converts a Decision Judge config read back from
// a version into the input that creates one, so a version can be copied or
// edited and saved with CreateDecisionJudgeVersion.
func DecisionJudgeConfigToInput(c DecisionJudgeConfig) (DecisionJudgeConfigInput, error) {
	questions := make([]DecisionJudgeQuestionInput, len(c.Questions))
	for i, q := range c.Questions {
		in, err := decisionJudgeQuestionToInput(q)
		if err != nil {
			return DecisionJudgeConfigInput{}, fmt.Errorf("evaluators: question %d: %w", i, err)
		}
		questions[i] = in
	}
	return DecisionJudgeConfigInput{
		AIIntegrationID: c.AiIntegrationId,
		ModelName:       c.ModelName,
		StateTemplate:   c.StateTemplate,
		Questions:       questions,
	}, nil
}

func decisionJudgeQuestionToInput(q DecisionJudgeQuestion) (DecisionJudgeQuestionInput, error) {
	kind, err := q.Discriminator()
	if err != nil {
		return DecisionJudgeQuestionInput{}, err
	}
	switch kind {
	case string(generated.DecisionJudgeBooleanQuestionTypeBOOLEAN):
		b, err := q.AsDecisionJudgeBooleanQuestion()
		if err != nil {
			return DecisionJudgeQuestionInput{}, err
		}
		in := DecisionJudgeBooleanQuestionInput{Name: b.Name, Instructions: b.Instructions, Threshold: b.Threshold}
		if b.Criteria != nil {
			in.Criteria = &DecisionJudgeBooleanCriteriaInput{
				TrueMeans:  b.Criteria.TrueMeans,
				FalseMeans: b.Criteria.FalseMeans,
			}
		}
		return DecisionJudgeQuestionInput{Boolean: &in}, nil
	case string(generated.DecisionJudgeChoiceQuestionTypeCHOICE):
		ch, err := q.AsDecisionJudgeChoiceQuestion()
		if err != nil {
			return DecisionJudgeQuestionInput{}, err
		}
		return DecisionJudgeQuestionInput{Choice: &DecisionJudgeChoiceQuestionInput{
			Name:         ch.Name,
			Instructions: ch.Instructions,
			Criteria:     DecisionJudgeChoiceCriteriaInput{Options: ch.Criteria.Options},
		}}, nil
	case string(generated.DecisionJudgeScoreQuestionTypeSCORE):
		sc, err := q.AsDecisionJudgeScoreQuestion()
		if err != nil {
			return DecisionJudgeQuestionInput{}, err
		}
		return DecisionJudgeQuestionInput{Score: &DecisionJudgeScoreQuestionInput{
			Name:         sc.Name,
			Instructions: sc.Instructions,
			Criteria:     DecisionJudgeScoreCriteriaInput{Levels: sc.Criteria.Levels},
			Direction:    &sc.Direction,
		}}, nil
	default:
		return DecisionJudgeQuestionInput{}, fmt.Errorf("%w: unknown question type %q", ErrInvalidDecisionJudgeQuestion, kind)
	}
}

// buildCodeConfig translates a public CodeConfig oneOf into the generated
// code-config union, setting the inner type discriminator. Exactly one of
// Managed or Custom must be set.
func buildCodeConfig(c CodeConfig) (generated.CodeConfigRequest, error) {
	var out generated.CodeConfigRequest
	switch {
	case c.Managed != nil && c.Custom != nil:
		return out, ErrConflictingCodeConfig
	case c.Managed != nil:
		request, err := managedCodeConfigRequest(*c.Managed)
		if err != nil {
			return out, fmt.Errorf("evaluators: build managed code request: %w", err)
		}
		return out, out.FromManagedCodeConfigRequest(request)
	case c.Custom != nil:
		request, err := customCodeConfigRequest(*c.Custom)
		if err != nil {
			return out, fmt.Errorf("evaluators: build custom code request: %w", err)
		}
		return out, out.FromCustomCodeConfigRequest(request)
	default:
		return out, fmt.Errorf("evaluators: CodeConfig requires exactly one of Managed or Custom")
	}
}

func managedCodeConfigRequest(c generated.ManagedCodeConfig) (generated.ManagedCodeConfigRequest, error) {
	params, err := staticParamsRequest(c.StaticParams)
	if err != nil {
		return generated.ManagedCodeConfigRequest{}, err
	}
	return generated.ManagedCodeConfigRequest{
		DataGranularity:  c.DataGranularity,
		ManagedEvaluator: c.ManagedEvaluator,
		Name:             c.Name,
		QueryFilter:      c.QueryFilter,
		StaticParams:     params,
		Type:             generated.ManagedCodeConfigRequestTypeMANAGED,
		Variables:        c.Variables,
	}, nil
}

func customCodeConfigRequest(c generated.CustomCodeConfig) (generated.CustomCodeConfigRequest, error) {
	params, err := staticParamsRequest(c.StaticParams)
	if err != nil {
		return generated.CustomCodeConfigRequest{}, err
	}
	return generated.CustomCodeConfigRequest{
		Code:            c.Code,
		DataGranularity: c.DataGranularity,
		Imports:         c.Imports,
		Name:            c.Name,
		QueryFilter:     c.QueryFilter,
		StaticParams:    params,
		Type:            generated.CustomCodeConfigRequestTypeCUSTOM,
		Variables:       c.Variables,
	}, nil
}

func staticParamsRequest(params *[]generated.StaticParam) (*[]generated.StaticParamRequest, error) {
	if params == nil {
		return nil, nil
	}
	requests := make([]generated.StaticParamRequest, len(*params))
	for i, p := range *params {
		b, err := json.Marshal(p.DefaultValue)
		if err != nil {
			return nil, err
		}
		var dv generated.StaticParamRequest_DefaultValue
		if err := json.Unmarshal(b, &dv); err != nil {
			return nil, err
		}
		requests[i] = generated.StaticParamRequest{
			DefaultValue: dv,
			Name:         p.Name,
			Type:         p.Type,
		}
	}
	return &requests, nil
}
