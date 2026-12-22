package integrations

import "github.com/Arize-ai/client-go-v2/arize/internal/generated"

// Response, list, config, and nested types are aliases to the generated wire
// shapes so callers can construct and assert on them without importing
// internal/generated.
type (
	// Integration is the type-tagged union of LLM, agent, and evaluator integrations.
	// Read the active variant with Discriminator and ValueByDiscriminator.
	Integration = generated.Integration

	// ListIntegrations is the cursor-paginated list response shape. Each entry
	// in Integrations is a polymorphic Integration union.
	ListIntegrations = generated.ListIntegrationsResponse

	// TriggerIntegrationTest reports whether the provider accepted the model request.
	TriggerIntegrationTest = generated.TriggerIntegrationTestResponse

	// AgentIntegration is the type=AGENT variant of an Integration: a
	// customer-hosted HTTPS endpoint plus a JSON Schema describing the request
	// payload. Obtain it via Integration.AsAgentIntegration.
	AgentIntegration = generated.AgentIntegration

	// EvaluatorIntegration is a customer-hosted endpoint used for remote evaluation.
	EvaluatorIntegration = generated.EvaluatorIntegration

	// EvaluatorIntegrationConfig contains the endpoint, input schema, and header-presence flag.
	EvaluatorIntegrationConfig = generated.EvaluatorIntegrationConfig

	// LLMIntegration is the type=LLM variant of an Integration: a
	// model-provider integration (e.g. OpenAI, Anthropic). Obtain it via
	// Integration.AsLlmIntegration.
	LLMIntegration = generated.LlmIntegration

	// AgentConfig is the configuration for an agent integration: the endpoint,
	// request-payload JSON Schema, and named request presets.
	AgentConfig = generated.AgentConfig

	// AgentRequestPreset is a named, reusable request payload embedded in an
	// agent integration's config.request_presets.
	AgentRequestPreset = generated.AgentRequestPreset

	// LLMConfig is the per-provider config union on LLMIntegration.Config,
	// discriminated by provider. Unwrap the active variant with the matching
	// As<Provider>Config method: AsOpenAiConfig, AsAzureOpenAiConfig,
	// AsAnthropicConfig, AsGeminiConfig, AsAwsBedrockConfig, AsCustomConfig, AsVertexAiConfig,
	// AsNvidiaNimConfig, AsLiteLlmConfig, AsFireworksConfig,
	// AsTogetherAiConfig, AsDeepSeekConfig, AsTypeSafeAiConfig,
	// AsPerplexityConfig, or AsCloudflareConfig.
	LLMConfig = generated.LlmConfig

	// OpenAIConfig is the OPEN_AI variant of an LLMConfig.
	OpenAIConfig = generated.OpenAiConfig

	// AzureOpenAIConfig is the AZURE_OPEN_AI variant of an LLMConfig.
	AzureOpenAIConfig = generated.AzureOpenAiConfig

	// AnthropicConfig is the ANTHROPIC variant of an LLMConfig.
	AnthropicConfig = generated.AnthropicConfig

	// GeminiConfig is the GEMINI variant of an LLMConfig.
	GeminiConfig = generated.GeminiConfig

	// AWSBedrockConfig is the AWS_BEDROCK variant of an LLMConfig. Its Auth
	// field is an AWSBedrockAuth union; unwrap it with the matching
	// As<Mode>Auth method.
	AWSBedrockConfig = generated.AwsBedrockConfig

	// CustomConfig is the CUSTOM (OpenAI-compatible endpoint) variant of an
	// LLMConfig.
	CustomConfig = generated.CustomConfig

	// VertexAIConfig is the VERTEX_AI variant of an LLMConfig.
	VertexAIConfig = generated.VertexAiConfig

	// NvidiaNIMConfig is the NVIDIA_NIM variant of an LLMConfig.
	NvidiaNIMConfig = generated.NvidiaNimConfig

	// LiteLLMConfig is the LITELLM variant of an LLMConfig.
	LiteLLMConfig = generated.LiteLlmConfig

	// FireworksConfig is the FIREWORKS variant of an LLMConfig.
	FireworksConfig = generated.FireworksConfig

	// TogetherAiConfig is the TOGETHER_AI variant of an LLMConfig.
	TogetherAiConfig = generated.TogetherAiConfig

	// DeepSeekConfig is the DEEP_SEEK variant of an LLMConfig.
	DeepSeekConfig = generated.DeepSeekConfig

	// TypeSafeAiConfig is the TYPE_SAFE_AI variant of an LLMConfig. TypeSafe
	// AI integrations are used only by Decision Judge evaluators.
	TypeSafeAiConfig = generated.TypeSafeAiConfig

	// PerplexityConfig is the PERPLEXITY variant of an LLMConfig. Perplexity
	// integrations are used only by Decision Judge evaluators.
	PerplexityConfig = generated.PerplexityConfig

	// CloudflareConfig is the CLOUDFLARE variant of an LLMConfig. Cloudflare
	// integrations are used only by Decision Judge evaluators.
	CloudflareConfig = generated.CloudflareConfig

	// AWSBedrockAuth is the auth union on AWSBedrockConfig.Auth, discriminated
	// by auth_type. Unwrap the active variant with AsAwsBedrockDefaultAuth,
	// AsAwsBedrockBearerTokenAuth, or AsAwsBedrockProxyWithHeadersAuth.
	AWSBedrockAuth = generated.AwsBedrockAuth

	// AWSBedrockDefaultAuth is the DEFAULT (role-assumption) variant of an
	// AWSBedrockAuth.
	AWSBedrockDefaultAuth = generated.AwsBedrockDefaultAuth

	// AWSBedrockBearerTokenAuth is the BEARER_TOKEN variant of an
	// AWSBedrockAuth.
	AWSBedrockBearerTokenAuth = generated.AwsBedrockBearerTokenAuth

	// AWSBedrockProxyWithHeadersAuth is the PROXY_WITH_HEADERS variant of an
	// AWSBedrockAuth.
	AWSBedrockProxyWithHeadersAuth = generated.AwsBedrockProxyWithHeadersAuth

	// CustomAuth is the CUSTOM auth union. Unwrap it with AsCustomDefaultAuth
	// or AsCustomOauth2ClientCredentialsAuth.
	CustomAuth = generated.CustomAuth

	// CustomDefaultAuth is the DEFAULT variant of CustomAuth.
	CustomDefaultAuth = generated.CustomDefaultAuth

	// CustomOAuth2ClientCredentialsAuth is the OAUTH2_CLIENT_CREDENTIALS
	// variant of CustomAuth.
	CustomOAuth2ClientCredentialsAuth = generated.CustomOauth2ClientCredentialsAuth

	// CustomDefaultAuthType discriminates the DEFAULT auth variant.
	CustomDefaultAuthType = generated.CustomDefaultAuthAuthType

	// CustomOAuth2ClientCredentialsAuthType discriminates the OAuth 2.0 variant.
	CustomOAuth2ClientCredentialsAuthType = generated.CustomOauth2ClientCredentialsAuthAuthType

	// IntegrationScoping is a single visibility rule (organization and/or
	// space) applied to an integration. Account-wide when the list is empty.
	IntegrationScoping = generated.IntegrationScoping

	// IntegrationType is the integration category (LLM, AGENT, or EVALUATOR). It selects
	// the shape of the integration's config.
	IntegrationType = generated.IntegrationType

	// LLMProvider is the model vendor backing an LLM integration.
	LLMProvider = generated.LlmIntegrationProvider
)

const (
	// CustomDefaultAuthTypeDefault identifies API-key auth on a custom endpoint.
	CustomDefaultAuthTypeDefault CustomDefaultAuthType = generated.CustomDefaultAuthAuthTypeDEFAULT
	// CustomOAuth2ClientCredentialsAuthTypeOAuth2ClientCredentials identifies
	// OAuth 2.0 client credentials on a custom endpoint.
	CustomOAuth2ClientCredentialsAuthTypeOAuth2ClientCredentials CustomOAuth2ClientCredentialsAuthType = generated.CustomOauth2ClientCredentialsAuthAuthTypeOAUTH2CLIENTCREDENTIALS

	// IntegrationTypeLLM identifies a model-provider integration (e.g. OpenAI).
	IntegrationTypeLLM IntegrationType = generated.IntegrationTypeLLM
	// IntegrationTypeAgent identifies a customer-hosted agent integration.
	IntegrationTypeAgent IntegrationType = generated.IntegrationTypeAGENT
	// IntegrationTypeEvaluator identifies a customer-hosted remote evaluator.
	IntegrationTypeEvaluator IntegrationType = generated.IntegrationTypeEVALUATOR

	// LLMProviderOpenAI is the OPEN_AI provider discriminator on a read config.
	LLMProviderOpenAI LLMProvider = generated.LlmIntegrationProviderOPENAI
	// LLMProviderAzureOpenAI is the AZURE_OPEN_AI provider discriminator.
	LLMProviderAzureOpenAI LLMProvider = generated.LlmIntegrationProviderAZUREOPENAI
	// LLMProviderAnthropic is the ANTHROPIC provider discriminator.
	LLMProviderAnthropic LLMProvider = generated.LlmIntegrationProviderANTHROPIC
	// LLMProviderGemini is the GEMINI provider discriminator.
	LLMProviderGemini LLMProvider = generated.LlmIntegrationProviderGEMINI
	// LLMProviderAWSBedrock is the AWS_BEDROCK provider discriminator.
	LLMProviderAWSBedrock LLMProvider = generated.LlmIntegrationProviderAWSBEDROCK
	// LLMProviderCustom is the CUSTOM provider discriminator.
	LLMProviderCustom LLMProvider = generated.LlmIntegrationProviderCUSTOM
	// LLMProviderVertexAI is the VERTEX_AI provider discriminator.
	LLMProviderVertexAI LLMProvider = generated.LlmIntegrationProviderVERTEXAI
	// LLMProviderNvidiaNIM is the NVIDIA_NIM provider discriminator.
	LLMProviderNvidiaNIM LLMProvider = generated.LlmIntegrationProviderNVIDIANIM
	// LLMProviderLiteLLM is the LITELLM provider discriminator.
	LLMProviderLiteLLM LLMProvider = generated.LlmIntegrationProviderLITELLM
	// LLMProviderFireworks is the FIREWORKS provider discriminator.
	LLMProviderFireworks LLMProvider = generated.LlmIntegrationProviderFIREWORKS
	// LLMProviderTogetherAi is the TOGETHER_AI provider discriminator.
	LLMProviderTogetherAi LLMProvider = generated.LlmIntegrationProviderTOGETHERAI
	// LLMProviderDeepSeek is the DEEP_SEEK provider discriminator.
	LLMProviderDeepSeek LLMProvider = generated.LlmIntegrationProviderDEEPSEEK
	// LLMProviderTypeSafeAi is the TYPE_SAFE_AI provider discriminator. Used
	// only by Decision Judge evaluators.
	LLMProviderTypeSafeAi LLMProvider = generated.LlmIntegrationProviderTYPESAFEAI
	// LLMProviderPerplexity is the PERPLEXITY provider discriminator. Used only
	// by Decision Judge evaluators.
	LLMProviderPerplexity LLMProvider = generated.LlmIntegrationProviderPERPLEXITY
	// LLMProviderCloudflare is the CLOUDFLARE provider discriminator. Used only
	// by Decision Judge evaluators.
	LLMProviderCloudflare LLMProvider = generated.LlmIntegrationProviderCLOUDFLARE
)

// AgentRequestPresetInput is the write shape for an agent request preset on
// CreateAgentRequest.RequestPresets and UpdateAgentRequest.RequestPresets.
// Server-generated fields (id, created_at, updated_at) are not accepted on
// input.
type AgentRequestPresetInput struct {
	// Name is the preset name, unique within the integration (length 1-255).
	// Required.
	Name string
	// Config is the partial request body validated against the parent
	// integration's input_schema with `required` dropped. Required.
	Config map[string]any
	// Description is an optional preset description (length 0-1024). When
	// empty, no description is sent.
	Description string
}

// ListRequest is the request shape for Client.List.
type ListRequest struct {
	// Type optionally filters the list by integration category. When empty,
	// the API lists LLM and agent integrations. Use IntegrationTypeEvaluator
	// to retrieve evaluator integrations.
	Type IntegrationType
	// Provider, when non-empty, returns only LLM integrations of that provider
	// and implies IntegrationTypeLLM (any other Type returns 400).
	// Azure OpenAI and Decision Judge integrations require an explicit provider filter.
	Provider LLMProvider
	// Space, when non-empty, filters results by space. If the value is a
	// base64-encoded resource ID it is treated as a space ID (exact match);
	// otherwise it is used as a case-insensitive substring filter on the space
	// name (may match multiple spaces). When empty, no space filtering is
	// applied.
	Space string
	// Name, when non-empty, filters integrations to those whose name contains
	// the given case-insensitive substring. When empty, no name filtering is
	// applied.
	Name string
	// Limit is the optional maximum number of items to return. When zero, the
	// SDK applies a default of 50. Server max is 100.
	Limit int
	// Cursor is the optional opaque pagination cursor returned from a previous
	// response. When empty, results start from the first page.
	Cursor string
}

// GetRequest is the request shape for Client.Get.
type GetRequest struct {
	// Integration is the integration's name or ID. Required.
	Integration string
	// Type is the integration category. Required when Integration is a name
	// (names are unique per account and type, so the type is needed to resolve
	// a name); ignored when Integration is an ID.
	Type IntegrationType
	// Space is an optional space name or ID used to narrow name resolution.
	// Ignored when Integration is an ID.
	Space string
}

// TestRequest identifies the saved LLM integration, space, and model to test.
type TestRequest struct {
	// Integration is the saved LLM integration's name or ID. Required.
	Integration string
	// Space is the name or ID of the space in which to run the model. Required.
	Space string
	// Model is the provider model name to test. Required.
	Model string
}

// DeleteRequest is the request shape for Client.Delete.
type DeleteRequest struct {
	// Integration is the integration's name or ID. Required.
	Integration string
	// Type is the integration category. Required when Integration is a name;
	// ignored when Integration is an ID.
	Type IntegrationType
	// Space is an optional space name or ID used to narrow name resolution.
	// Ignored when Integration is an ID.
	Space string
}

// CreateEvaluatorRequest configures a remote evaluator integration.
type CreateEvaluatorRequest struct {
	// Name is required and shared with agent integration names in the account.
	Name string
	// Endpoint is the public HTTPS URL that receives evaluation requests. Required.
	Endpoint string
	// InputSchema is the Draft-07 object schema for the request body. Required.
	InputSchema map[string]any
	// Description is optional. An empty string omits the description.
	Description string
	// Headers optionally supplies write-only endpoint headers. Nil omits them.
	Headers map[string]string
	// Scopings optionally restricts visibility. Omitted or empty scopes allow account-wide access.
	Scopings []IntegrationScoping
}

// CreateAgentRequest is the request shape for Client.CreateAgent. Agent and
// evaluator integration names share a namespace within the account.
type CreateAgentRequest struct {
	// Name is the integration name. Required.
	Name string
	// Endpoint is the HTTPS endpoint URL Arize calls for replay. Required.
	// Validated server-side for SSRF (must resolve to a public address).
	Endpoint string
	// InputSchema is the JSON Schema (Draft-07) the endpoint's request body
	// conforms to. Required.
	InputSchema map[string]any
	// Description is an optional human-readable description. When empty, no
	// description is sent.
	Description string
	// Headers is an optional cleartext header map sent to the endpoint.
	// Encrypted at rest; never returned in responses. When nil, no headers are
	// sent.
	Headers map[string]string
	// RequestPresets is an optional list of initial request presets. When nil,
	// no presets are created.
	RequestPresets []AgentRequestPresetInput
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping
}

// BooleanSetting sets an optional boolean on a provider-specific create
// request. The zero value omits the field and uses the server default.
type BooleanSetting uint8

const (
	// BooleanEnabled explicitly sets the field to true.
	BooleanEnabled BooleanSetting = iota + 1
	// BooleanDisabled explicitly sets the field to false.
	BooleanDisabled
)

// CreateOpenAIRequest describes an OpenAI integration.
type CreateOpenAIRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the provider API key. Write-only (never returned). Required.
	APIKey string
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateAzureOpenAIRequest describes an Azure OpenAI integration. Provide at
// least one deployment name or enable the default model catalog.
type CreateAzureOpenAIRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// BaseURL is the Azure OpenAI endpoint URL. Required.
	BaseURL string
	// APIKey is the optional Azure OpenAI API key. Empty omits the key.
	// Write-only (never returned).
	APIKey string
	// Headers is the optional map of request headers. When nil, no headers
	// are configured. Only header names are returned on read.
	Headers map[string]string
	// ModelNames is the optional list of custom Azure OpenAI deployment names.
	// When nil, no custom deployment names are configured.
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateAnthropicRequest describes an Anthropic integration.
type CreateAnthropicRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the provider API key. Write-only (never returned). Required.
	APIKey string
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
	// BaseURL is an optional custom endpoint. Empty uses the Anthropic API.
	BaseURL string
}

// CreateGeminiRequest describes a Gemini integration.
type CreateGeminiRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the provider API key. Write-only (never returned). Required.
	APIKey string
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateAWSBedrockRequest describes an AWS Bedrock integration.
type CreateAWSBedrockRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// Auth is the provider-discriminated auth config. Exactly one of its modes
	// must be set. Required.
	Auth CreateAWSBedrockAuth
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none).
	ModelNames []string
}

// CreateCustomRequest describes a custom OpenAI-compatible integration.
type CreateCustomRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// BaseURL is the endpoint URL requests are sent to (HTTPS). Required.
	BaseURL string
	// APIKey is the optional endpoint API key. Write-only (never returned).
	// Empty is omitted. Supply either APIKey or Auth.
	APIKey string
	// Headers is an optional cleartext header map sent to the endpoint.
	// Write-only; only header names are returned on read. When nil, no headers
	// are sent.
	Headers map[string]string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none).
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
	// Auth is optional. When zero, the endpoint uses APIKey if provided.
	// Supply either Auth or APIKey.
	Auth CreateCustomAuth
	// ClientCertificate, when non-nil, is the TLS client certificate the
	// integration presents to the endpoint (mTLS). Optional; nil creates the
	// integration without one.
	ClientCertificate *CreateClientCertificateInput
}

// CreateClientCertificateInput is a TLS client certificate for a new CUSTOM
// integration (mTLS), in PEM. At least one scope flag must be true, and
// ApplyToTokenEndpoint needs OAuth 2.0 client credentials auth. Rejected
// material returns a *arize.BadRequestError whose Code says why.
type CreateClientCertificateInput struct {
	// CertificatePEM is the client certificate followed by any intermediates.
	// Write-only. At most 64 KiB and 10 certificates. Required.
	CertificatePEM string
	// PrivateKeyPEM is the private key: RSA 2048 to 4096 bits, or EC P-256 or
	// P-384, optionally encrypted. Write-only. At most 16 KiB. Required.
	PrivateKeyPEM string
	// PrivateKeyPassphrase decrypts an encrypted PrivateKeyPEM. It is used
	// once and never stored. Optional; empty is omitted.
	PrivateKeyPassphrase string
	// ApplyToTokenEndpoint presents the certificate to the OAuth 2.0 token
	// endpoint.
	ApplyToTokenEndpoint bool
	// ApplyToModelEndpoint presents the certificate to the model endpoint at
	// the base URL.
	ApplyToModelEndpoint bool
}

// UpdateClientCertificateInput changes the TLS client certificate of a CUSTOM
// integration (mTLS). Send CertificatePEM and PrivateKeyPEM together to
// replace the material; both are required when no certificate is stored yet.
// Leave both empty to change only the scope flags.
type UpdateClientCertificateInput struct {
	// CertificatePEM is the client certificate followed by any intermediates.
	// Write-only. At most 64 KiB and 10 certificates. Empty is omitted.
	CertificatePEM string
	// PrivateKeyPEM is the private key: RSA 2048 to 4096 bits, or EC P-256 or
	// P-384, optionally encrypted. Write-only. At most 16 KiB. Empty is
	// omitted.
	PrivateKeyPEM string
	// PrivateKeyPassphrase decrypts an encrypted PrivateKeyPEM. It is used
	// once and never stored. Optional; empty is omitted.
	PrivateKeyPassphrase string
	// ApplyToTokenEndpoint presents the certificate to the OAuth 2.0 token
	// endpoint.
	ApplyToTokenEndpoint bool
	// ApplyToModelEndpoint presents the certificate to the model endpoint at
	// the base URL.
	ApplyToModelEndpoint bool
}

// CreateVertexAIRequest describes a Vertex AI integration.
type CreateVertexAIRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// ProjectID is the GCP project ID Arize accesses Vertex through. Required.
	ProjectID string
	// Location is the GCP region (e.g. us-central1). Required.
	Location string
	// ProjectAccessLabel is the label used to verify Arize's access to the GCP
	// project. Required.
	ProjectAccessLabel string
}

// CreateNvidiaNIMRequest describes an NVIDIA NIM integration.
type CreateNvidiaNIMRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// BaseURL is the self-hosted NIM endpoint URL (HTTPS). Optional; empty
	// leaves the provider default endpoint.
	BaseURL string
	// APIKey is the endpoint API key. Write-only (never returned). Optional;
	// empty is omitted.
	APIKey string
	// Headers is an optional cleartext header map sent to the endpoint.
	// Write-only; only header names are returned on read. When nil, no headers
	// are sent.
	Headers map[string]string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none).
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateLiteLLMRequest describes a LiteLLM integration.
type CreateLiteLLMRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// BaseURL is the LiteLLM endpoint URL requests are sent to (HTTPS).
	// Required: LiteLLM is self-hosted, so there is no default endpoint.
	BaseURL string
	// APIKey is the LiteLLM virtual key. Write-only (never returned).
	// Required: the key scopes the models Arize can resolve and call.
	APIKey string
	// Headers is an optional cleartext header map sent to the endpoint.
	// Write-only; only header names are returned on read. When nil, no headers
	// are sent.
	Headers map[string]string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none).
	ModelNames []string
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateFireworksRequest describes a Fireworks integration.
type CreateFireworksRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the Fireworks AI API key. Write-only (never returned; it
	// surfaces as HasApiKey on read). Required.
	APIKey string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none). Arize also resolves the
	// models the key can reach from the Fireworks account, so an integration
	// created without any still has a selectable model list.
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateTogetherAiRequest describes a Together AI integration.
type CreateTogetherAiRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the Together AI API key. Write-only (never returned; it
	// surfaces as HasApiKey on read). Required.
	APIKey string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none). Arize also resolves the
	// models the key can reach from the Together AI account, so an integration
	// created without any still has a selectable model list.
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateDeepSeekRequest describes a DeepSeek integration.
type CreateDeepSeekRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the DeepSeek API key. Write-only (never returned; it surfaces
	// as HasApiKey on read). Required.
	APIKey string
	// ModelNames, when non-nil, sets the custom model names to make available.
	// Optional; nil leaves the server default (none). Arize also resolves the
	// models the key can reach from the DeepSeek account, so an integration
	// created without any still has a selectable model list.
	ModelNames []string
	// IsDefaultModelsEnabled is optional. When zero, the default model catalog is disabled.
	IsDefaultModelsEnabled BooleanSetting
	// FunctionCallingEnabled is optional. When zero, function calling is enabled.
	FunctionCallingEnabled BooleanSetting
}

// CreateTypeSafeAiRequest describes a TypeSafe AI integration.
type CreateTypeSafeAiRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the TypeSafe AI API key. Write-only (never returned; it
	// surfaces as HasApiKey on read). Required.
	APIKey string
}

// CreatePerplexityRequest describes a Perplexity integration.
type CreatePerplexityRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the Perplexity API key. Write-only (never returned; it
	// surfaces as HasApiKey on read). Required.
	APIKey string
}

// CreateCloudflareRequest describes a Cloudflare integration.
type CreateCloudflareRequest struct {
	// Name is the integration name. Required.
	Name string
	// Scopings is an optional list of visibility rules. When nil, the server
	// applies its default of account-wide visibility.
	Scopings []IntegrationScoping

	// APIKey is the Cloudflare API token. Write-only (never returned; it
	// surfaces as HasApiKey on read). Required.
	APIKey string
	// AccountID is the 32-character Cloudflare account ID. Required.
	AccountID string
}

// CreateCustomAuth configures credentials for a custom endpoint during create
// or update. Set exactly one auth mode (ErrInvalidCustomAuth otherwise).
type CreateCustomAuth struct {
	Default                 *CreateCustomDefaultAuth
	OAuth2ClientCredentials *CreateCustomOAuth2ClientCredentialsAuth
}

// CreateCustomDefaultAuth is the API-key auth mode for a custom endpoint.
type CreateCustomDefaultAuth struct {
	// APIKey is optional and write-only. When empty, the endpoint has no
	// credential. On update, this replaces any stored credential.
	APIKey string
}

// CreateCustomOAuth2ClientCredentialsAuth is the OAuth 2.0 client credentials
// auth mode for a custom endpoint.
type CreateCustomOAuth2ClientCredentialsAuth struct {
	// TokenURL is the HTTPS endpoint used to exchange credentials for a token.
	TokenURL string
	// ClientID identifies the OAuth client.
	ClientID string
	// ClientSecret is the OAuth client secret. Write-only.
	ClientSecret string
	// Scopes is an optional space-separated list. Empty omits the scopes.
	Scopes string
	// Audience is optional. Empty omits the audience.
	Audience string
}

// CreateAWSBedrockAuth is the provider-discriminated AWS Bedrock auth config.
// Set exactly one of the mode fields; the SDK maps the set field onto the wire
// union and fills in the auth_type discriminator. Setting zero or more than
// one field is an error (ErrInvalidBedrockAuth).
type CreateAWSBedrockAuth struct {
	// Default selects DEFAULT (role-assumption) auth.
	Default *CreateAWSBedrockDefaultAuth
	// BearerToken selects BEARER_TOKEN auth.
	BearerToken *CreateAWSBedrockBearerTokenAuth
	// ProxyWithHeaders selects PROXY_WITH_HEADERS auth.
	ProxyWithHeaders *CreateAWSBedrockProxyWithHeadersAuth
}

// CreateAWSBedrockDefaultAuth is the DEFAULT (role-assumption) create auth. The
// auth_type discriminator is set by the SDK.
type CreateAWSBedrockDefaultAuth struct {
	// RoleARN is the AWS IAM role ARN Arize assumes for cross-account access.
	// Required.
	RoleARN string
	// ExternalID is the external ID on the assume-role policy. Optional; empty
	// is omitted.
	ExternalID string
	// BaseURL is a custom Bedrock endpoint URL. Optional; empty leaves the
	// provider default endpoint.
	BaseURL string
}

// CreateAWSBedrockBearerTokenAuth is the BEARER_TOKEN create auth. The
// auth_type discriminator is set by the SDK.
type CreateAWSBedrockBearerTokenAuth struct {
	// APIKey is the Bedrock bearer token. Write-only (never returned).
	// Required.
	APIKey string
	// BaseURL is a custom Bedrock endpoint URL. Optional; empty leaves the
	// provider default endpoint.
	BaseURL string
}

// CreateAWSBedrockProxyWithHeadersAuth is the PROXY_WITH_HEADERS create auth.
// The auth_type discriminator is set by the SDK.
type CreateAWSBedrockProxyWithHeadersAuth struct {
	// BaseURL is the proxy URL requests are forwarded to (HTTPS). Required.
	BaseURL string
	// Headers is an optional cleartext header map sent to the proxy.
	// Write-only; only header names are returned on read. When nil, no headers
	// are sent.
	Headers map[string]string
}

// UpdateEvaluatorRequest applies the non-nil fields to a remote evaluator integration.
type UpdateEvaluatorRequest struct {
	// Integration is the target evaluator integration's name or ID. Required.
	Integration string
	// Space optionally narrows a name lookup by space name or ID.
	Space string
	// Name replaces the integration name when set.
	Name *string
	// Description replaces the description when set. Pass a pointer to "" to clear it.
	Description *string
	// Endpoint replaces the public HTTPS endpoint when set.
	Endpoint *string
	// InputSchema replaces the entire Draft-07 object schema when set. The supplied map must be non-nil.
	InputSchema *map[string]any
	// Headers replaces all headers when set. Pass a pointer to an empty map to clear them.
	Headers *map[string]string
	// Scopings replaces all scopes when set. Pass a pointer to an empty slice for account-wide access.
	Scopings *[]IntegrationScoping
}

// UpdateAgentRequest is the request shape for Client.UpdateAgent. Only the
// non-nil patch fields are sent; omitted (nil) fields are left unchanged on
// the server. Collection fields are replace-on-provide.
//
// PATCH semantics for nullable fields (Description, Headers):
//   - nil          → preserve the existing value
//   - &"" / &empty → clear the field on the server
//   - &v           → set the field to v
type UpdateAgentRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space is an optional space name or ID used to narrow name resolution.
	// Ignored when Integration is an ID.
	Space string

	// Name, when non-nil, updates the integration name.
	Name *string
	// Description, when non-nil, updates the description. Pass &"" to clear.
	Description *string
	// Endpoint, when non-nil, updates the replay endpoint URL.
	Endpoint *string
	// InputSchema, when set, replaces the request-payload JSON Schema. The supplied map must be non-nil.
	InputSchema *map[string]any
	// Headers, when non-nil, replaces the header map. Pass a pointer to an
	// empty map to clear all headers.
	Headers *map[string]string
	// RequestPresets, when non-nil, replaces the preset list (matched by name:
	// existing names update in place, new names insert, removed names delete).
	RequestPresets *[]AgentRequestPresetInput
	// Scopings, when non-nil, replaces the scoping rules. An empty slice
	// reverts to account-wide visibility.
	Scopings *[]IntegrationScoping
}

// UpdateOpenAIRequest is a patch for an OpenAI integration. Nil patch fields
// preserve their stored values.
type UpdateOpenAIRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateAzureOpenAIRequest is a patch for an Azure OpenAI integration. Nil
// patch fields preserve their stored values. Keep at least one model source enabled.
type UpdateAzureOpenAIRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// BaseURL changes the endpoint when non-nil. Supply a non-blank URL and
	// re-enter or clear stored credentials when changing the endpoint.
	// Required when updating a legacy integration without an endpoint.
	BaseURL *string
	// APIKey rotates the API key when non-nil. An empty string clears it.
	APIKey *string
	// Headers replaces the request headers when non-nil. An empty map clears them.
	Headers *map[string]string
	// ModelNames replaces the custom deployment names when non-nil. An empty
	// slice removes all custom deployment names.
	ModelNames *[]string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateAnthropicRequest is a patch for an Anthropic integration. Nil patch
// fields preserve their stored values.
type UpdateAnthropicRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// BaseURL changes the endpoint when non-nil. An empty string restores
	// the default Anthropic endpoint.
	BaseURL *string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateGeminiRequest is a patch for a Gemini integration. Nil patch fields
// preserve their stored values.
type UpdateGeminiRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateAWSBedrockRequest is a patch for an AWS Bedrock integration. Nil patch
// fields preserve their stored values. Keep at least one model source enabled.
type UpdateAWSBedrockRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// Auth replaces the complete auth settings when non-nil. Set exactly one mode.
	Auth *CreateAWSBedrockAuth
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil.
	ModelNames *[]string
}

// UpdateCustomRequest is a patch for a custom OpenAI-compatible integration.
// Nil patch fields preserve their stored values. Keep at least one model source enabled.
type UpdateCustomRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. An empty string clears it.
	// Supply either APIKey or Auth.
	APIKey *string
	// Auth replaces the complete auth settings when non-nil. Set exactly one mode.
	// Supply either Auth or APIKey.
	Auth *CreateCustomAuth
	// BaseURL changes the endpoint when non-nil. Supply a non-blank URL.
	BaseURL *string
	// Headers replaces the custom headers when non-nil. An empty map clears them.
	Headers *map[string]string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
	// ClientCertificate replaces the TLS client certificate or its scopes when
	// non-nil. Set ClientCertificate or DeleteClientCertificate, not both.
	ClientCertificate *UpdateClientCertificateInput
	// DeleteClientCertificate removes the stored TLS client certificate.
	DeleteClientCertificate bool
}

// UpdateVertexAIRequest is a patch for a Vertex AI integration. Nil patch fields
// preserve their stored values. Provide non-empty values for fields being set.
type UpdateVertexAIRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// ProjectID changes the GCP project.
	ProjectID *string
	// Location changes the GCP region.
	Location *string
	// ProjectAccessLabel changes the label used to verify access to the project.
	ProjectAccessLabel *string
}

// UpdateNvidiaNIMRequest is a patch for an NVIDIA NIM integration. Nil patch
// fields preserve their stored values. Keep at least one model source enabled.
type UpdateNvidiaNIMRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. An empty string clears it.
	APIKey *string
	// BaseURL changes the endpoint when non-nil. An empty string restores
	// the default NVIDIA NIM endpoint.
	BaseURL *string
	// Headers replaces the custom headers when non-nil. An empty map clears them.
	Headers *map[string]string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateLiteLLMRequest is a patch for a LiteLLM integration. Nil patch fields
// preserve their stored values.
type UpdateLiteLLMRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// BaseURL changes the endpoint when non-nil. Supply a non-blank URL.
	BaseURL *string
	// Headers replaces the custom headers when non-nil. An empty map clears them.
	Headers *map[string]string
	// ModelNames replaces the custom model list when non-nil. An empty slice clears it.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateFireworksRequest is a patch for a Fireworks integration. Nil patch
// fields preserve their stored values.
type UpdateFireworksRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil. An empty slice clears it.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateTogetherAiRequest is a patch for a Together AI integration. Nil patch
// fields preserve their stored values.
type UpdateTogetherAiRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil. An empty slice clears it.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateDeepSeekRequest is a patch for a DeepSeek integration. Nil patch
// fields preserve their stored values.
type UpdateDeepSeekRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey rotates the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// IsDefaultModelsEnabled enables or disables the default model catalog when non-nil.
	IsDefaultModelsEnabled *bool
	// ModelNames replaces the custom model list when non-nil. An empty slice clears it.
	ModelNames *[]string
	// FunctionCallingEnabled enables or disables function calling when non-nil.
	FunctionCallingEnabled *bool
}

// UpdateTypeSafeAiRequest is a patch for a TypeSafe AI integration. Nil patch
// fields preserve their stored values.
type UpdateTypeSafeAiRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey replaces the API key when non-nil. Supply a non-blank key.
	APIKey *string
}

// UpdatePerplexityRequest is a patch for a Perplexity integration. Nil patch
// fields preserve their stored values.
type UpdatePerplexityRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey replaces the API key when non-nil. Supply a non-blank key.
	APIKey *string
}

// UpdateCloudflareRequest is a patch for a Cloudflare integration. Nil patch
// fields preserve their stored values.
type UpdateCloudflareRequest struct {
	// Integration is the target integration's name or ID. Required.
	Integration string
	// Space optionally narrows name resolution by space name or ID.
	// Ignored when Integration is an ID.
	Space string
	// Name replaces the integration name when non-nil.
	Name *string
	// Scopings replaces the scoping rules when non-nil. Pass a pointer to
	// an empty slice to restore account-wide visibility.
	Scopings *[]IntegrationScoping

	// APIKey replaces the API key when non-nil. Supply a non-blank key.
	APIKey *string
	// AccountID replaces the 32-character account ID when non-nil.
	AccountID *string
}
