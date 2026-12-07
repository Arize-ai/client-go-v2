package evaluators

import "github.com/Arize-ai/client-go-v2/arize/internal/generated"

type (
	// Evaluator is a single evaluator's metadata (without a version body).
	Evaluator = generated.Evaluator

	// ListEvaluators is the cursor-paginated list response shape.
	ListEvaluators = generated.ListEvaluatorsResponse

	// EvaluatorTemplate is one built-in LLM-as-a-judge template: the judge
	// prompt, its labels and scores, optimization direction, and granularity.
	EvaluatorTemplate = generated.EvaluatorTemplate

	// ListEvaluatorTemplates is the (unpaginated) built-in template catalog.
	ListEvaluatorTemplates = generated.ListEvaluatorTemplatesResponse

	// EvaluatorWithVersion is an evaluator together with one of its versions
	// (the latest, or a specific version when GetRequest.VersionID is set).
	EvaluatorWithVersion = generated.EvaluatorWithVersion

	// EvaluatorVersion is a versioned snapshot of an evaluator's
	// configuration. It is a oneOf: read the active variant with
	// ValueByDiscriminator and a type switch over EvaluatorVersionTemplate /
	// EvaluatorVersionCode / EvaluatorVersionHarness / EvaluatorVersionRemote /
	// EvaluatorVersionDecisionJudge.
	EvaluatorVersion = generated.EvaluatorVersion

	// ListEvaluatorVersions is the cursor-paginated version list response shape.
	ListEvaluatorVersions = generated.ListEvaluatorVersionsResponse

	// DeleteEvaluatorVersions is the result of Client.DeleteVersions.
	DeleteEvaluatorVersions = generated.DeleteEvaluatorVersionsResponse

	// EvaluatorVersionTemplate is the template (LLM-based) variant of an
	// EvaluatorVersion, returned by EvaluatorVersion.AsEvaluatorVersionTemplate.
	EvaluatorVersionTemplate = generated.EvaluatorVersionTemplate

	// EvaluatorVersionCode is the code (managed or custom) variant of an
	// EvaluatorVersion, returned by EvaluatorVersion.AsEvaluatorVersionCode.
	EvaluatorVersionCode = generated.EvaluatorVersionCode

	// EvaluatorVersionHarness is the harness variant of an EvaluatorVersion,
	// returned by EvaluatorVersion.AsEvaluatorVersionHarness. Only common
	// version metadata is exposed — the harness configuration is not yet
	// accessible via the REST API.
	EvaluatorVersionHarness = generated.EvaluatorVersionHarness

	// EvaluatorVersionRemote is the remote variant of an EvaluatorVersion,
	// returned by EvaluatorVersion.AsEvaluatorVersionRemote. Use
	// RemoteConfig.IntegrationId to find the EVALUATOR integration that
	// defines the endpoint for this version.
	EvaluatorVersionRemote = generated.EvaluatorVersionRemote

	// EvaluatorVersionDecisionJudge is the Decision Judge variant of an
	// EvaluatorVersion, returned by
	// EvaluatorVersion.AsEvaluatorVersionDecisionJudge.
	EvaluatorVersionDecisionJudge = generated.EvaluatorVersionDecisionJudge

	// DecisionJudgeConfig is the configuration read back on a Decision Judge
	// evaluator version (EvaluatorVersionDecisionJudge.DecisionJudgeConfig).
	DecisionJudgeConfig = generated.DecisionJudgeConfig

	// DecisionJudgeQuestion is one question of a Decision Judge evaluator. It
	// is a oneOf: read the active variant with ValueByDiscriminator and a type
	// switch over DecisionJudgeBooleanQuestion / DecisionJudgeChoiceQuestion /
	// DecisionJudgeScoreQuestion.
	DecisionJudgeQuestion = generated.DecisionJudgeQuestion

	// DecisionJudgeBooleanQuestion is a question with a yes or no answer.
	DecisionJudgeBooleanQuestion = generated.DecisionJudgeBooleanQuestion

	// DecisionJudgeChoiceQuestion is a question whose answer is one option
	// from a fixed set.
	DecisionJudgeChoiceQuestion = generated.DecisionJudgeChoiceQuestion

	// DecisionJudgeScoreQuestion is a question whose answer is one level from
	// an ordered scale.
	DecisionJudgeScoreQuestion = generated.DecisionJudgeScoreQuestion

	// DecisionJudgeBooleanCriteria holds the optional answer descriptions read
	// back on a DecisionJudgeBooleanQuestion.
	DecisionJudgeBooleanCriteria = generated.DecisionJudgeBooleanCriteria

	// DecisionJudgeChoiceCriteria holds the options read back on a
	// DecisionJudgeChoiceQuestion.
	DecisionJudgeChoiceCriteria = generated.DecisionJudgeChoiceCriteria

	// DecisionJudgeScoreCriteria holds the levels read back on a
	// DecisionJudgeScoreQuestion.
	DecisionJudgeScoreCriteria = generated.DecisionJudgeScoreCriteria

	// DecisionJudgeBooleanQuestionInput is a question with a yes or no answer
	// in a write request. Assign it to DecisionJudgeQuestionInput.Boolean;
	// the SDK sets its type discriminator automatically. Criteria is optional.
	DecisionJudgeBooleanQuestionInput = generated.DecisionJudgeBooleanQuestionInput

	// DecisionJudgeChoiceQuestionInput is a question whose answer is one
	// option from a fixed set, in a write request. Assign it to
	// DecisionJudgeQuestionInput.Choice; the SDK sets its type discriminator
	// automatically. Criteria.Options needs 2 to 255 entries.
	DecisionJudgeChoiceQuestionInput = generated.DecisionJudgeChoiceQuestionInput

	// DecisionJudgeScoreQuestionInput is a question whose answer is one level
	// from an ordered scale, in a write request. Assign it to
	// DecisionJudgeQuestionInput.Score; the SDK sets its type discriminator
	// automatically. Criteria.Levels needs 2 to 10 entries, lowest first.
	// Direction is optional and defaults to MAXIMIZE on the server.
	DecisionJudgeScoreQuestionInput = generated.DecisionJudgeScoreQuestionInput

	// DecisionJudgeBooleanCriteriaInput holds the optional answer
	// descriptions of a DecisionJudgeBooleanQuestionInput.
	DecisionJudgeBooleanCriteriaInput = generated.DecisionJudgeBooleanCriteriaInput

	// DecisionJudgeChoiceCriteriaInput holds the options of a
	// DecisionJudgeChoiceQuestionInput: option label to when it applies.
	DecisionJudgeChoiceCriteriaInput = generated.DecisionJudgeChoiceCriteriaInput

	// DecisionJudgeScoreCriteriaInput holds the levels of a
	// DecisionJudgeScoreQuestionInput, from lowest to highest.
	DecisionJudgeScoreCriteriaInput = generated.DecisionJudgeScoreCriteriaInput

	// EvaluatorType is the evaluator kind: TEMPLATE, CODE, HARNESS, REMOTE, or
	// DECISION_JUDGE.
	EvaluatorType = generated.EvaluatorType

	// TemplateConfig is the template configuration read back on a template
	// evaluator version (EvaluatorVersionTemplate.TemplateConfig). It is the
	// response entity and stays nullable for legacy freeform evaluators; use
	// TemplateConfigInput to create or version an evaluator.
	TemplateConfig = generated.TemplateConfig

	// TemplateConfigInput is the configuration for a template (LLM-based)
	// evaluator version. Assign it to VersionConfig.Template.
	// ClassificationChoices is required and must be a non-empty map of choice
	// label to numeric score (e.g. {"relevant": 1, "irrelevant": 0}).
	TemplateConfigInput = generated.TemplateConfigInput

	// EvaluatorLlmConfig is the LLM configuration returned on read responses
	// (e.g. TemplateConfig.LlmConfig). For write requests use EvaluatorLlmConfigRequest.
	EvaluatorLlmConfig = generated.EvaluatorLlmConfig

	// EvaluatorLlmConfigRequest is the LLM configuration for write requests
	// (TemplateConfigInput.LlmConfig). It is the strict (non-nullable) form of
	// EvaluatorLlmConfig.
	EvaluatorLlmConfigRequest = generated.EvaluatorLlmConfigRequest

	// InvocationParams holds LLM invocation parameters (temperature, etc.).
	InvocationParams = generated.InvocationParams

	// ProviderParams holds provider-specific LLM parameters.
	ProviderParams = generated.ProviderParams

	// DataGranularity is the granularity level an evaluator runs at.
	DataGranularity = generated.DataGranularity

	// OptimizationDirection is the score-optimization direction for a
	// classification evaluator.
	OptimizationDirection = generated.OptimizationDirection

	// ManagedCodeConfig is the configuration for a managed (built-in) code
	// evaluator version. Assign it to CodeConfig.Managed; the SDK sets its
	// type discriminator automatically.
	ManagedCodeConfig = generated.ManagedCodeConfig

	// CustomCodeConfig is the configuration for a custom (user Python) code
	// evaluator version. Assign it to CodeConfig.Custom; the SDK sets its
	// type discriminator automatically.
	CustomCodeConfig = generated.CustomCodeConfig

	// ManagedCodeEvaluator is the name of a built-in managed code evaluator.
	ManagedCodeEvaluator = generated.ManagedCodeEvaluator

	// StaticParam is a typed static parameter passed to a code evaluator.
	StaticParam = generated.StaticParam

	// RemoteConfig holds the integration reference for a remote evaluator
	// version returned by the API. IntegrationId is nil when the caller does not
	// have permission to read the backing integration.
	RemoteConfig = generated.RemoteConfig

	// RemoteConfigInput holds the integration reference for a remote evaluator
	// version write request. Assign it to VersionConfig.Remote.
	RemoteConfigInput = generated.RemoteConfigInput
)

const (
	// EvaluatorTypeTemplate is a template (LLM-based) evaluator.
	EvaluatorTypeTemplate EvaluatorType = generated.EvaluatorTypeTEMPLATE
	// EvaluatorTypeCode is a code (managed built-in or custom Python) evaluator.
	EvaluatorTypeCode EvaluatorType = generated.EvaluatorTypeCODE
	// EvaluatorTypeHarness is a harness evaluator.
	EvaluatorTypeHarness EvaluatorType = generated.EvaluatorTypeHARNESS
	// EvaluatorTypeRemote is a remote evaluator.
	EvaluatorTypeRemote EvaluatorType = generated.EvaluatorTypeREMOTE
	// EvaluatorTypeDecisionJudge is a Decision Judge evaluator.
	EvaluatorTypeDecisionJudge EvaluatorType = generated.EvaluatorTypeDECISIONJUDGE
)

// VersionConfig is the configuration payload for a new evaluator version,
// used by both Create (initial version) and CreateVersion. Set exactly one of
// Template, Code, Remote, or DecisionJudge; the evaluator's type is derived
// from which is set.
type VersionConfig struct {
	// CommitMessage describes the change introduced by this version. Required.
	CommitMessage string
	// Template configures a template (LLM-based) version. Set exactly one of
	// Template, Code, or Remote.
	Template *TemplateConfigInput
	// Code configures a code version. Set exactly one of Template, Code, or
	// Remote; within Code set exactly one of Managed or Custom.
	Code *CodeConfig
	// Remote configures a remote version that calls a customer-hosted HTTP
	// endpoint. Set IntegrationId to the global ID of an EVALUATOR integration
	// created via the Integrations API. Set exactly one of Template, Code, or
	// Remote. Requires an Enterprise account.
	Remote *RemoteConfigInput
	// DecisionJudge configures a Decision Judge version that asks typed
	// questions about each span. Set exactly one of Template, Code, Remote,
	// or DecisionJudge. Requires Decision Judge to be enabled for the account.
	DecisionJudge *DecisionJudgeConfigInput
}

// DecisionJudgeConfigInput is the configuration of a Decision Judge evaluator
// version. Decision Judge evaluators run on spans only; each question writes
// its own result, named "eval.<evaluator name> <question name>.label" and
// ".score".
type DecisionJudgeConfigInput struct {
	// AIIntegrationID is the ID of the AI integration that runs the evaluator.
	// Its provider must support Decision Judge, and it must be available in
	// the evaluator's space. Required.
	AIIntegrationID string
	// ModelName is the Decision Judge model to call. It must be a Decision
	// Judge model of the integration's provider (e.g. "gpt-6-luna" for
	// OpenAI). Required.
	ModelName string
	// StateTemplate is the template of the state sent to the model, with
	// {variable} placeholders filled from span attributes. Required.
	StateTemplate string
	// Questions are the questions to ask, between 1 and 64. Question names
	// must be unique within the evaluator (case-insensitive). Required.
	Questions []DecisionJudgeQuestionInput
}

// DecisionJudgeQuestionInput is the oneOf input for one Decision Judge
// question. Set exactly one of Boolean, Choice, or Score; the SDK sets the
// type discriminator automatically.
type DecisionJudgeQuestionInput struct {
	// Boolean configures a question with a yes or no answer.
	Boolean *DecisionJudgeBooleanQuestionInput
	// Choice configures a question whose answer is one option from a fixed set.
	Choice *DecisionJudgeChoiceQuestionInput
	// Score configures a question whose answer is one level from an ordered
	// scale.
	Score *DecisionJudgeScoreQuestionInput
}

// CodeConfig is the oneOf input for a code evaluator version. Set exactly one
// of Managed or Custom; the SDK sets the inner type discriminator
// automatically.
type CodeConfig struct {
	// Managed configures a built-in managed code evaluator.
	Managed *ManagedCodeConfig
	// Custom configures a custom (user-supplied Python) code evaluator.
	Custom *CustomCodeConfig
}

// ListRequest is the request shape for Client.List.
type ListRequest struct {
	// Space, when non-empty, filters results by space. If the value is a
	// base64-encoded resource ID it is treated as a space ID (exact match);
	// otherwise it is used as a case-insensitive substring filter on the
	// space name (may match multiple spaces). When empty, no space filtering
	// is applied.
	Space string
	// Name, when non-empty, filters evaluators to those whose name contains
	// the given case-insensitive substring. When empty, no name filtering is
	// applied.
	Name string
	// Type, when non-empty, returns only evaluators of that type. When empty,
	// evaluators of every type except EvaluatorTypeDecisionJudge are
	// returned; pass EvaluatorTypeDecisionJudge to list Decision Judge
	// evaluators.
	Type EvaluatorType
	// Limit is the optional maximum number of items to return. When zero, the
	// SDK applies a default of 50. Server max is 100.
	Limit int
	// Cursor is the optional opaque pagination cursor returned from a previous
	// response. When empty, results start from the first page.
	Cursor string
}

// GetRequest is the request shape for Client.Get.
type GetRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// VersionID, when non-empty, returns that specific version. When empty,
	// the latest version is returned.
	VersionID string
}

// CreateRequest is the request shape for Client.Create. It creates an
// evaluator together with its initial version. The evaluator's type is
// derived from Version (Template -> template, Code -> code).
type CreateRequest struct {
	// Space is the parent space's name or ID. Required.
	Space string
	// Name is the evaluator's name; must be unique within the space. Required.
	Name string
	// Description is an optional description. When empty, no description is set.
	Description string
	// Version is the initial version's configuration. Required; set exactly
	// one of Version.Template, Version.Code, or Version.Remote.
	Version VersionConfig
}

// UpdateRequest is the request shape for Client.Update. Only non-nil patch
// fields are sent; nil fields are left unchanged on the server. A pointer to
// an empty Description clears it. Update returns ErrNoUpdateFields without
// contacting the server when no patch field is set.
type UpdateRequest struct {
	// Evaluator is the target evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// Name, when non-nil, updates the evaluator's name.
	Name *string
	// Description, when non-nil, updates the evaluator's description. Pass a
	// pointer to an empty string to clear it; nil preserves the current value.
	Description *string
}

// DeleteRequest is the request shape for Client.Delete.
type DeleteRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
}

// ListVersionsRequest is the request shape for Client.ListVersions.
type ListVersionsRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// Limit is the optional maximum number of items to return. When zero, the
	// SDK applies a default of 50. Server max is 100.
	Limit int
	// Cursor is the optional opaque pagination cursor returned from a previous
	// response. When empty, results start from the first page.
	Cursor string
}

// CreateVersionRequest is the request shape for Client.CreateVersion. The new
// version's kind must match the parent evaluator's type.
type CreateVersionRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// Version is the new version's configuration. Required; set exactly one of
	// Version.Template, Version.Code, or Version.Remote.
	Version VersionConfig
}

// GetVersionRequest is the request shape for Client.GetVersion.
type GetVersionRequest struct {
	// VersionID is the evaluator version's ID. Required. Version IDs are pure
	// IDs with no name resolution.
	VersionID string
}

// CreateTemplateEvaluatorRequest is the request shape for
// Client.CreateTemplateEvaluator. It creates a TEMPLATE evaluator with its
// initial version in one call.
type CreateTemplateEvaluatorRequest struct {
	// Space is the parent space's name or ID. Required.
	Space string
	// Name is the evaluator's name; must be unique within the space. Required.
	Name string
	// Description is an optional description. When empty, no description is set.
	Description string
	// CommitMessage describes the change introduced by the initial version. Required.
	CommitMessage string
	// Config is the template version configuration. Required.
	Config TemplateConfigInput
}

// CreateCodeEvaluatorRequest is the request shape for
// Client.CreateCodeEvaluator. It creates a CODE evaluator with its initial
// version in one call.
type CreateCodeEvaluatorRequest struct {
	// Space is the parent space's name or ID. Required.
	Space string
	// Name is the evaluator's name; must be unique within the space. Required.
	Name string
	// Description is an optional description. When empty, no description is set.
	Description string
	// CommitMessage describes the change introduced by the initial version. Required.
	CommitMessage string
	// Config is the code version configuration. Set exactly one of Config.Managed
	// or Config.Custom; the SDK sets the inner type discriminator automatically.
	Config CodeConfig
}

// CreateRemoteEvaluatorRequest is the request shape for
// Client.CreateRemoteEvaluator. It creates a REMOTE evaluator backed by an
// existing EVALUATOR integration.
type CreateRemoteEvaluatorRequest struct {
	// Space is the parent space's name or ID. Required.
	Space string
	// Name is the evaluator's name; must be unique within the space. Required.
	Name string
	// Description is an optional description. When empty, no description is set.
	Description string
	// CommitMessage describes the change introduced by the initial version. Required.
	CommitMessage string
	// IntegrationID is the global ID of an EVALUATOR integration (created via
	// the Integrations API). Required. Requires an Enterprise account.
	IntegrationID string
}

// CreateDecisionJudgeEvaluatorRequest is the request shape for
// Client.CreateDecisionJudgeEvaluator. It creates a DECISION_JUDGE evaluator
// with its initial version in one call.
type CreateDecisionJudgeEvaluatorRequest struct {
	// Space is the parent space's name or ID. Required.
	Space string
	// Name is the evaluator's name; must be unique within the space. Required.
	Name string
	// Description is an optional description. When empty, no description is set.
	Description string
	// CommitMessage describes the change introduced by the initial version. Required.
	CommitMessage string
	// Config is the Decision Judge version configuration. Required.
	Config DecisionJudgeConfigInput
}

// CreateTemplateVersionRequest is the request shape for
// Client.CreateTemplateVersion. It appends a new TEMPLATE version to an
// existing evaluator.
type CreateTemplateVersionRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// CommitMessage describes the change introduced by this version. Required.
	CommitMessage string
	// Config is the template version configuration. Required.
	Config TemplateConfigInput
}

// CreateCodeVersionRequest is the request shape for Client.CreateCodeVersion.
// It appends a new CODE version to an existing evaluator.
type CreateCodeVersionRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// CommitMessage describes the change introduced by this version. Required.
	CommitMessage string
	// Config is the code version configuration. Set exactly one of Config.Managed
	// or Config.Custom; the SDK sets the inner type discriminator automatically.
	Config CodeConfig
}

// CreateRemoteVersionRequest is the request shape for
// Client.CreateRemoteVersion. It appends a new REMOTE version to an existing
// evaluator, optionally switching to a different EVALUATOR integration.
type CreateRemoteVersionRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// CommitMessage describes the change introduced by this version. Required.
	CommitMessage string
	// IntegrationID is the global ID of an EVALUATOR integration. Required.
	IntegrationID string
}

// CreateDecisionJudgeVersionRequest is the request shape for
// Client.CreateDecisionJudgeVersion. It appends a new DECISION_JUDGE version
// to an existing Decision Judge evaluator. The version replaces the whole
// configuration, including every question.
type CreateDecisionJudgeVersionRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// CommitMessage describes the change introduced by this version. Required.
	CommitMessage string
	// Config is the Decision Judge version configuration. Required.
	Config DecisionJudgeConfigInput
}

// DeleteVersionsRequest is the request shape for Client.DeleteVersions.
type DeleteVersionsRequest struct {
	// Evaluator is the evaluator's name or ID. Required.
	Evaluator string
	// Space is the parent space's name or ID. Required when Evaluator is a
	// name; ignored when Evaluator is an ID.
	Space string
	// VersionIDs are the evaluator version IDs to delete (1-100 per request).
	// Required. Duplicate IDs are accepted; the server collapses them.
	// Version IDs are pure IDs with no name resolution.
	VersionIDs []string
}
