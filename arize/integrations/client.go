package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/optfields"
	"github.com/Arize-ai/client-go-v2/arize/internal/resolve"
)

// Client provides access to LLM, agent, and evaluator integrations.
type Client struct {
	gen *generated.ClientWithResponses
}

// New constructs a Client from a generated ClientWithResponses.
func New(gen *generated.ClientWithResponses) *Client {
	return &Client{gen: gen}
}

// List returns a paginated list of integrations. An omitted type lists LLM
// and agent integrations. Set Type to IntegrationTypeEvaluator to list evaluators.
func (c *Client) List(ctx context.Context, req ListRequest) (*ListIntegrations, error) {
	params := &generated.ListIntegrationsParams{
		Type:     optfields.PtrIfSet(req.Type),
		Provider: optfields.PtrIfSet(req.Provider),
		Name:     optfields.PtrIfSet(req.Name),
		Limit:    optfields.PtrWithDefault(req.Limit, optfields.DefaultListLimit),
		Cursor:   optfields.PtrIfSet(req.Cursor),
	}
	params.SpaceId, params.SpaceName = resolve.ResolveSpaceFilter(req.Space)
	resp, err := c.gen.ListIntegrationsWithResponse(ctx, params)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Get returns a single integration, resolving by name or ID. When req.Integration
// is a name, req.Type is required (names are unique per account and type); a
// name without a type, like an unresolvable name, returns
// arize.ResourceNotFoundError.
func (c *Client) Get(ctx context.Context, req GetRequest) (*Integration, error) {
	id, err := resolve.FindIntegrationID(ctx, c.gen, req.Integration, req.Space, req.Type)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.GetIntegrationWithResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Test sends a model request using the saved LLM integration's configuration.
// The model must contain 1–256 characters after trimming whitespace.
// A provider failure returns a result with Success false and an ErrorMessage.
func (c *Client) Test(ctx context.Context, req TestRequest) (*TriggerIntegrationTest, error) {
	model := strings.TrimFunc(req.Model, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\uFEFF'
	})
	if model == "" || utf8.RuneCountInString(model) > 256 {
		return nil, ErrInvalidTestModel
	}
	spaceID, err := resolve.FindSpaceID(ctx, c.gen, req.Space)
	if err != nil {
		return nil, err
	}
	integrationID, err := resolve.FindIntegrationID(ctx, c.gen, req.Integration, spaceID, IntegrationTypeLLM)
	if err != nil {
		return nil, err
	}
	resp, err := c.gen.TestIntegrationWithResponse(ctx, integrationID, generated.TestIntegrationJSONRequestBody{
		SpaceId: spaceID,
		Model:   model,
	})
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// CreateAgent creates a new agent (type=AGENT) integration and returns it.
func (c *Client) CreateAgent(ctx context.Context, req CreateAgentRequest) (*Integration, error) {

	cfg := generated.CreateAgentConfig{
		Endpoint:    req.Endpoint,
		InputSchema: req.InputSchema,
	}
	if req.Headers != nil {
		cfg.Headers = &req.Headers
	}
	if req.RequestPresets != nil {
		presets := createAgentPresets(req.RequestPresets)
		cfg.RequestPresets = &presets
	}

	agent := generated.CreateAgentIntegrationRequest{
		Type:        generated.CreateAgentIntegrationRequestTypeAGENT,
		Name:        req.Name,
		Config:      cfg,
		Description: optfields.PtrIfSet(req.Description),
	}
	if req.Scopings != nil {
		scopings := scopingRequests(req.Scopings)
		agent.Scopings = &scopings
	}

	var body generated.CreateIntegrationJSONRequestBody
	if err := body.FromCreateAgentIntegrationRequest(agent); err != nil {
		return nil, fmt.Errorf("integrations: build agent create body: %w", err)
	}
	return c.create(ctx, body)
}

// CreateEvaluator creates a remote evaluator integration. Requires an Enterprise account.
func (c *Client) CreateEvaluator(ctx context.Context, req CreateEvaluatorRequest) (*Integration, error) {
	if req.InputSchema == nil {
		return nil, ErrNilInputSchema
	}
	evaluator := generated.CreateEvaluatorIntegrationRequest{
		Type:        generated.CreateEvaluatorIntegrationRequestTypeEVALUATOR,
		Name:        req.Name,
		Description: optfields.PtrIfSet(req.Description),
		Config: generated.CreateEvaluatorIntegrationConfigInput{
			Endpoint:    req.Endpoint,
			InputSchema: req.InputSchema,
			Headers:     optfields.PtrMapIfSet(req.Headers),
		},
	}
	if req.Scopings != nil {
		scopings := scopingRequests(req.Scopings)
		evaluator.Scopings = &scopings
	}
	var body generated.CreateIntegrationJSONRequestBody
	if err := body.FromCreateEvaluatorIntegrationRequest(evaluator); err != nil {
		return nil, fmt.Errorf("integrations: build evaluator create body: %w", err)
	}
	return c.create(ctx, body)
}

func (c *Client) createLLM(ctx context.Context, name string, scopings []IntegrationScoping, config generated.CreateLlmConfig) (*Integration, error) {
	llm := generated.CreateLlmIntegrationRequest{
		Type:   generated.CreateLlmIntegrationRequestTypeLLM,
		Name:   name,
		Config: config,
	}
	if scopings != nil {
		wireScopings := scopingRequests(scopings)
		llm.Scopings = &wireScopings
	}

	var body generated.CreateIntegrationJSONRequestBody
	if err := body.FromCreateLlmIntegrationRequest(llm); err != nil {
		return nil, fmt.Errorf("integrations: build llm create body: %w", err)
	}
	return c.create(ctx, body)
}

// CreateOpenAI creates an OpenAI integration.
func (c *Client) CreateOpenAI(ctx context.Context, req CreateOpenAIRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderOpenAI, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateOpenAiConfig(generated.CreateOpenAiConfig{
		ApiKey:                   req.APIKey,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateAzureOpenAI creates an Azure OpenAI integration.
func (c *Client) CreateAzureOpenAI(ctx context.Context, req CreateAzureOpenAIRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderAzureOpenAI, &req.APIKey, &req.BaseURL, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateAzureOpenAiConfig(generated.CreateAzureOpenAiConfig{
		BaseUrl:                  req.BaseURL,
		ApiKey:                   optfields.PtrIfSet(req.APIKey),
		Headers:                  optfields.PtrMapIfSet(req.Headers),
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateAnthropic creates an Anthropic integration.
func (c *Client) CreateAnthropic(ctx context.Context, req CreateAnthropicRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderAnthropic, &req.APIKey, &req.BaseURL, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateAnthropicConfig(generated.CreateAnthropicConfig{
		ApiKey:                   req.APIKey,
		IsFunctionCallingEnabled: functionCallingEnabled,
		BaseUrl:                  optfields.PtrIfSet(req.BaseURL),
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateGemini creates a Gemini integration.
func (c *Client) CreateGemini(ctx context.Context, req CreateGeminiRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderGemini, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateGeminiConfig(generated.CreateGeminiConfig{
		ApiKey:                   req.APIKey,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateAWSBedrock creates an AWS Bedrock integration.
func (c *Client) CreateAWSBedrock(ctx context.Context, req CreateAWSBedrockRequest) (*Integration, error) {
	auth, err := buildCreateBedrockAuth(req.Auth, ErrBlankCreateField)
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateAwsBedrockConfig(generated.CreateAwsBedrockConfig{
		Auth:                   auth,
		IsDefaultModelsEnabled: defaultModelsEnabled,
		ModelNames:             optfields.PtrSliceIfSet(req.ModelNames),
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateCustom creates a custom OpenAI-compatible integration.
func (c *Client) CreateCustom(ctx context.Context, req CreateCustomRequest) (*Integration, error) {
	var auth *generated.CreateCustomAuth
	if reqAuth := optfields.PtrIfSet(req.Auth); reqAuth != nil {
		if req.APIKey != "" {
			return nil, ErrConflictingCustomCredentials
		}
		customAuth, err := buildCreateCustomAuth(*reqAuth, ErrBlankCreateField)
		if err != nil {
			return nil, err
		}
		auth = &customAuth
	}
	if err := validateLLMConfigStrings(LLMProviderCustom, &req.APIKey, &req.BaseURL, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateCustomConfig(generated.CreateCustomConfig{
		BaseUrl:                  req.BaseURL,
		ApiKey:                   optfields.PtrIfSet(req.APIKey),
		Headers:                  optfields.PtrMapIfSet(req.Headers),
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
		Auth:                     auth,
		ClientCertificate:        buildCreateClientCertificateInput(req.ClientCertificate),
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateVertexAI creates a Vertex AI integration.
func (c *Client) CreateVertexAI(ctx context.Context, req CreateVertexAIRequest) (*Integration, error) {
	if err := validateVertexAIFields(&req.ProjectID, &req.Location, &req.ProjectAccessLabel, ErrBlankCreateField); err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateVertexAiConfig(generated.CreateVertexAiConfig{
		ProjectId:          req.ProjectID,
		Location:           req.Location,
		ProjectAccessLabel: req.ProjectAccessLabel,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateNvidiaNIM creates an NVIDIA NIM integration.
func (c *Client) CreateNvidiaNIM(ctx context.Context, req CreateNvidiaNIMRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderNvidiaNIM, &req.APIKey, &req.BaseURL, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateNvidiaNimConfig(generated.CreateNvidiaNimConfig{
		BaseUrl:                  optfields.PtrIfSet(req.BaseURL),
		ApiKey:                   optfields.PtrIfSet(req.APIKey),
		Headers:                  optfields.PtrMapIfSet(req.Headers),
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateLiteLLM creates a LiteLLM integration.
func (c *Client) CreateLiteLLM(ctx context.Context, req CreateLiteLLMRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderLiteLLM, &req.APIKey, &req.BaseURL, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateLiteLlmConfig(generated.CreateLiteLlmConfig{
		BaseUrl:                  req.BaseURL,
		ApiKey:                   req.APIKey,
		Headers:                  optfields.PtrMapIfSet(req.Headers),
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateFireworks creates a Fireworks integration.
func (c *Client) CreateFireworks(ctx context.Context, req CreateFireworksRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderFireworks, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateFireworksConfig(generated.CreateFireworksConfig{
		ApiKey:                   req.APIKey,
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateTogetherAi creates a Together AI integration.
func (c *Client) CreateTogetherAi(ctx context.Context, req CreateTogetherAiRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderTogetherAi, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateTogetherAiConfig(generated.CreateTogetherAiConfig{
		ApiKey:                   req.APIKey,
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateDeepSeek creates a DeepSeek integration.
func (c *Client) CreateDeepSeek(ctx context.Context, req CreateDeepSeekRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderDeepSeek, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	functionCallingEnabled, err := req.FunctionCallingEnabled.wireBool("is_function_calling_enabled")
	if err != nil {
		return nil, err
	}
	defaultModelsEnabled, err := req.IsDefaultModelsEnabled.wireBool("is_default_models_enabled")
	if err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateDeepSeekConfig(generated.CreateDeepSeekConfig{
		ApiKey:                   req.APIKey,
		ModelNames:               optfields.PtrSliceIfSet(req.ModelNames),
		IsDefaultModelsEnabled:   defaultModelsEnabled,
		IsFunctionCallingEnabled: functionCallingEnabled,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateTypeSafeAi creates a TypeSafe AI integration.
func (c *Client) CreateTypeSafeAi(ctx context.Context, req CreateTypeSafeAiRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderTypeSafeAi, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateTypeSafeAiConfig(generated.CreateTypeSafeAiConfig{
		ApiKey: req.APIKey,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreatePerplexity creates a Perplexity integration.
func (c *Client) CreatePerplexity(ctx context.Context, req CreatePerplexityRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderPerplexity, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreatePerplexityConfig(generated.CreatePerplexityConfig{
		ApiKey: req.APIKey,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

// CreateCloudflare creates a Cloudflare integration.
func (c *Client) CreateCloudflare(ctx context.Context, req CreateCloudflareRequest) (*Integration, error) {
	if err := validateLLMConfigStrings(LLMProviderCloudflare, &req.APIKey, nil, ErrBlankCreateField); err != nil {
		return nil, err
	}
	if err := validateNonBlankLLMField("account_id", &req.AccountID, true, ErrBlankCreateField); err != nil {
		return nil, err
	}
	var config generated.CreateLlmConfig
	if err := config.FromCreateCloudflareConfig(generated.CreateCloudflareConfig{
		ApiKey:    req.APIKey,
		AccountId: req.AccountID,
	}); err != nil {
		return nil, fmt.Errorf("integrations: build llm config: %w", err)
	}
	return c.createLLM(ctx, req.Name, req.Scopings, config)
}

func (s BooleanSetting) wireBool(field string) (*bool, error) {
	switch s {
	case 0:
		return nil, nil
	case BooleanEnabled, BooleanDisabled:
		enabled := s == BooleanEnabled
		return &enabled, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidBooleanSetting, field)
	}
}

// scopingRequests converts public scopings to the strict write-request wire
// form (identical fields; the schemas differ only in request strictness).
func scopingRequests(in []IntegrationScoping) []generated.IntegrationScopingRequest {
	out := make([]generated.IntegrationScopingRequest, len(in))
	for i, s := range in {
		out[i] = generated.IntegrationScopingRequest(s)
	}
	return out
}

func buildCreateCustomAuth(in CreateCustomAuth, blankErr error) (generated.CreateCustomAuth, error) {
	var auth generated.CreateCustomAuth
	var err error
	switch {
	case in.Default != nil && in.OAuth2ClientCredentials == nil:
		if err := validateNonBlankLLMField("auth.api_key", &in.Default.APIKey, false, blankErr); err != nil {
			return auth, err
		}
		err = auth.FromCreateCustomDefaultAuth(generated.CreateCustomDefaultAuth{
			AuthType: generated.CreateCustomDefaultAuthAuthTypeDEFAULT,
			ApiKey:   optfields.PtrIfSet(in.Default.APIKey),
		})
	case in.OAuth2ClientCredentials != nil && in.Default == nil:
		oauth := in.OAuth2ClientCredentials
		if err := validateNonBlankLLMField("auth.token_url", &oauth.TokenURL, true, blankErr); err != nil {
			return auth, err
		}
		if err := validateNonBlankLLMField("auth.client_id", &oauth.ClientID, true, blankErr); err != nil {
			return auth, err
		}
		if err := validateNonBlankLLMField("auth.client_secret", &oauth.ClientSecret, true, blankErr); err != nil {
			return auth, err
		}
		err = auth.FromCreateCustomOauth2ClientCredentialsAuth(generated.CreateCustomOauth2ClientCredentialsAuth{
			AuthType:     generated.CreateCustomOauth2ClientCredentialsAuthAuthTypeOAUTH2CLIENTCREDENTIALS,
			TokenUrl:     oauth.TokenURL,
			ClientId:     oauth.ClientID,
			ClientSecret: oauth.ClientSecret,
			Scopes:       optfields.PtrIfSet(oauth.Scopes),
			Audience:     optfields.PtrIfSet(oauth.Audience),
		})
	default:
		return auth, ErrInvalidCustomAuth
	}
	if err != nil {
		return auth, fmt.Errorf("integrations: build custom auth: %w", err)
	}
	return auth, nil
}

// buildCreateBedrockAuth maps the discriminated CreateAWSBedrockAuth onto the
// generated wire union, setting the auth_type discriminator. Exactly one mode
// must be set. Shared by create and update (auth replaces wholesale on PATCH).
func buildCreateBedrockAuth(in CreateAWSBedrockAuth, blankErr error) (generated.CreateAwsBedrockAuth, error) {
	var auth generated.CreateAwsBedrockAuth

	set := 0
	for _, present := range []bool{
		in.Default != nil, in.BearerToken != nil, in.ProxyWithHeaders != nil,
	} {
		if present {
			set++
		}
	}
	if set != 1 {
		return auth, ErrInvalidBedrockAuth
	}

	var err error
	switch {
	case in.Default != nil:
		if err := validateNonBlankLLMField("auth.base_url", &in.Default.BaseURL, false, blankErr); err != nil {
			return auth, err
		}
		err = auth.FromCreateAwsBedrockDefaultAuth(generated.CreateAwsBedrockDefaultAuth{
			AuthType:   generated.CreateAwsBedrockDefaultAuthAuthTypeDEFAULT,
			RoleArn:    in.Default.RoleARN,
			ExternalId: optfields.PtrIfSet(in.Default.ExternalID),
			BaseUrl:    optfields.PtrIfSet(in.Default.BaseURL),
		})
	case in.BearerToken != nil:
		if err := validateNonBlankLLMField("auth.api_key", &in.BearerToken.APIKey, true, blankErr); err != nil {
			return auth, err
		}
		if err := validateNonBlankLLMField("auth.base_url", &in.BearerToken.BaseURL, false, blankErr); err != nil {
			return auth, err
		}
		err = auth.FromCreateAwsBedrockBearerTokenAuth(generated.CreateAwsBedrockBearerTokenAuth{
			AuthType: generated.CreateAwsBedrockBearerTokenAuthAuthTypeBEARERTOKEN,
			ApiKey:   in.BearerToken.APIKey,
			BaseUrl:  optfields.PtrIfSet(in.BearerToken.BaseURL),
		})
	case in.ProxyWithHeaders != nil:
		if err := validateNonBlankLLMField("auth.base_url", &in.ProxyWithHeaders.BaseURL, true, blankErr); err != nil {
			return auth, err
		}
		err = auth.FromCreateAwsBedrockProxyWithHeadersAuth(generated.CreateAwsBedrockProxyWithHeadersAuth{
			AuthType: generated.CreateAwsBedrockProxyWithHeadersAuthAuthTypePROXYWITHHEADERS,
			BaseUrl:  in.ProxyWithHeaders.BaseURL,
			Headers:  optfields.PtrMapIfSet(in.ProxyWithHeaders.Headers),
		})
	}
	if err != nil {
		return auth, fmt.Errorf("integrations: build bedrock auth: %w", err)
	}
	return auth, nil
}

// create posts a prepared union body and returns the created integration.
func (c *Client) create(ctx context.Context, body generated.CreateIntegrationJSONRequestBody) (*Integration, error) {
	resp, err := c.gen.CreateIntegrationWithResponse(ctx, body)
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// UpdateAgent updates an existing agent integration, resolving by name or ID.
// Only non-nil patch fields are sent; omitted fields are left unchanged.
// Returns ErrNoUpdateFields without contacting the server when no patch fields
// are set. Nullable fields (Description, Headers) are cleared on the server
// when set to their empty value — see UpdateAgentRequest.
func (c *Client) UpdateAgent(ctx context.Context, req UpdateAgentRequest) (*Integration, error) {

	config, err := endpointConfigPatch(req.Endpoint, req.InputSchema, req.Headers)
	if err != nil {
		return nil, err
	}
	if req.RequestPresets != nil {
		config["request_presets"] = updateAgentPresets(*req.RequestPresets)
	}
	patch := endpointIntegrationPatch(req.Name, req.Description, req.Scopings, config)
	return c.updateEndpointIntegration(ctx, IntegrationTypeAgent, req.Integration, req.Space, patch)
}

// UpdateEvaluator updates a remote evaluator integration by name or ID. Requires an Enterprise account.
// It returns ErrNoUpdateFields if no patch fields are set.
func (c *Client) UpdateEvaluator(ctx context.Context, req UpdateEvaluatorRequest) (*Integration, error) {
	config, err := endpointConfigPatch(req.Endpoint, req.InputSchema, req.Headers)
	if err != nil {
		return nil, err
	}
	patch := endpointIntegrationPatch(req.Name, req.Description, req.Scopings, config)
	return c.updateEndpointIntegration(ctx, IntegrationTypeEvaluator, req.Integration, req.Space, patch)
}

func endpointConfigPatch(endpoint *string, schema *map[string]any, headers *map[string]string) (map[string]any, error) {
	config := map[string]any{}
	if endpoint != nil {
		config["endpoint"] = *endpoint
	}
	if schema != nil {
		if *schema == nil {
			return nil, ErrNilInputSchema
		}
		config["input_schema"] = *schema
	}
	if headers != nil {
		if len(*headers) == 0 {
			config["headers"] = nil
		} else {
			config["headers"] = *headers
		}
	}
	return config, nil
}

func endpointIntegrationPatch(name, description *string, scopings *[]IntegrationScoping, config map[string]any) map[string]any {
	patch := map[string]any{}
	if name != nil {
		patch["name"] = *name
	}
	if description != nil {
		patch["description"] = optfields.PtrIfSet(*description)
	}
	if scopings != nil {
		patch["scopings"] = scopingRequests(*scopings)
	}
	if len(config) > 0 {
		patch["config"] = config
	}
	return patch
}

func (c *Client) updateEndpointIntegration(ctx context.Context, typ IntegrationType, integration, space string, patch map[string]any) (*Integration, error) {
	if len(patch) == 0 {
		return nil, ErrNoUpdateFields
	}
	id, err := resolve.FindIntegrationID(ctx, c.gen, integration, space, typ)
	if err != nil {
		return nil, err
	}
	patch["type"] = typ
	return c.update(ctx, id, patch)
}

// UpdateOpenAI updates an OpenAI integration by name or ID.
func (c *Client) UpdateOpenAI(ctx context.Context, req UpdateOpenAIRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderOpenAI, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateAzureOpenAI updates an Azure OpenAI integration by name or ID.
func (c *Client) UpdateAzureOpenAI(ctx context.Context, req UpdateAzureOpenAIRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderAzureOpenAI, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.BaseURL = req.BaseURL
	patch.Headers = req.Headers
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateAnthropic updates an Anthropic integration by name or ID.
func (c *Client) UpdateAnthropic(ctx context.Context, req UpdateAnthropicRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderAnthropic, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.BaseURL = req.BaseURL
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateGemini updates a Gemini integration by name or ID.
func (c *Client) UpdateGemini(ctx context.Context, req UpdateGeminiRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderGemini, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateAWSBedrock updates an AWS Bedrock integration by name or ID.
func (c *Client) UpdateAWSBedrock(ctx context.Context, req UpdateAWSBedrockRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderAWSBedrock, req.Integration, req.Space, req.Name, req.Scopings)
	patch.Auth = req.Auth
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	return c.updateLLM(ctx, patch)
}

// UpdateCustom updates a custom OpenAI-compatible integration by name or ID.
func (c *Client) UpdateCustom(ctx context.Context, req UpdateCustomRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderCustom, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.customAuth = req.Auth
	patch.BaseURL = req.BaseURL
	patch.Headers = req.Headers
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	patch.clientCertificate = req.ClientCertificate
	patch.deleteClientCertificate = req.DeleteClientCertificate
	return c.updateLLM(ctx, patch)
}

// UpdateVertexAI updates a Vertex AI integration by name or ID.
func (c *Client) UpdateVertexAI(ctx context.Context, req UpdateVertexAIRequest) (*Integration, error) {
	if err := validateVertexAIFields(req.ProjectID, req.Location, req.ProjectAccessLabel, ErrBlankUpdateField); err != nil {
		return nil, err
	}
	patch := newProviderUpdate(LLMProviderVertexAI, req.Integration, req.Space, req.Name, req.Scopings)
	patch.ProjectID = req.ProjectID
	patch.Location = req.Location
	patch.ProjectAccessLabel = req.ProjectAccessLabel
	return c.updateLLM(ctx, patch)
}

// UpdateNvidiaNIM updates an NVIDIA NIM integration by name or ID.
func (c *Client) UpdateNvidiaNIM(ctx context.Context, req UpdateNvidiaNIMRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderNvidiaNIM, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.BaseURL = req.BaseURL
	patch.Headers = req.Headers
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateLiteLLM updates a LiteLLM integration by name or ID.
func (c *Client) UpdateLiteLLM(ctx context.Context, req UpdateLiteLLMRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderLiteLLM, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.BaseURL = req.BaseURL
	patch.Headers = req.Headers
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateFireworks updates a Fireworks integration by name or ID.
func (c *Client) UpdateFireworks(ctx context.Context, req UpdateFireworksRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderFireworks, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateTogetherAi updates a Together AI integration by name or ID.
func (c *Client) UpdateTogetherAi(ctx context.Context, req UpdateTogetherAiRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderTogetherAi, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateDeepSeek updates a DeepSeek integration by name or ID.
func (c *Client) UpdateDeepSeek(ctx context.Context, req UpdateDeepSeekRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderDeepSeek, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.IsDefaultModelsEnabled = req.IsDefaultModelsEnabled
	patch.ModelNames = req.ModelNames
	patch.FunctionCallingEnabled = req.FunctionCallingEnabled
	return c.updateLLM(ctx, patch)
}

// UpdateTypeSafeAi updates a TypeSafe AI integration by name or ID.
func (c *Client) UpdateTypeSafeAi(ctx context.Context, req UpdateTypeSafeAiRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderTypeSafeAi, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	return c.updateLLM(ctx, patch)
}

// UpdatePerplexity updates a Perplexity integration by name or ID.
func (c *Client) UpdatePerplexity(ctx context.Context, req UpdatePerplexityRequest) (*Integration, error) {
	patch := newProviderUpdate(LLMProviderPerplexity, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	return c.updateLLM(ctx, patch)
}

// UpdateCloudflare updates a Cloudflare integration by name or ID.
func (c *Client) UpdateCloudflare(ctx context.Context, req UpdateCloudflareRequest) (*Integration, error) {
	if err := validateNonBlankLLMField("account_id", req.AccountID, true, ErrBlankUpdateField); err != nil {
		return nil, err
	}
	patch := newProviderUpdate(LLMProviderCloudflare, req.Integration, req.Space, req.Name, req.Scopings)
	patch.APIKey = req.APIKey
	patch.AccountID = req.AccountID
	return c.updateLLM(ctx, patch)
}

type llmUpdateRequest struct {
	Integration            string
	Space                  string
	Name                   *string
	Scopings               *[]IntegrationScoping
	APIKey                 *string
	FunctionCallingEnabled *bool
	Auth                   *CreateAWSBedrockAuth
	BaseURL                *string
	Headers                *map[string]string
	IsDefaultModelsEnabled *bool
	ModelNames             *[]string
	ProjectID              *string
	Location               *string
	ProjectAccessLabel     *string
	AccountID              *string

	provider                LLMProvider
	customAuth              *CreateCustomAuth
	clientCertificate       *UpdateClientCertificateInput
	deleteClientCertificate bool
}

func newProviderUpdate(provider LLMProvider, integration, space string, name *string, scopings *[]IntegrationScoping) llmUpdateRequest {
	return llmUpdateRequest{
		Integration: integration,
		Space:       space,
		Name:        name,
		Scopings:    scopings,
		provider:    provider,
	}
}

func (c *Client) updateLLM(ctx context.Context, req llmUpdateRequest) (*Integration, error) {
	if req.APIKey != nil && req.customAuth != nil {
		return nil, ErrConflictingCustomCredentials
	}
	if err := validateLLMConfigStrings(req.provider, req.APIKey, req.BaseURL, ErrBlankUpdateField); err != nil {
		return nil, err
	}

	config := map[string]any{}
	if req.APIKey != nil {
		if *req.APIKey == "" {
			config["api_key"] = nil
		} else {
			config["api_key"] = *req.APIKey
		}
	}
	if req.FunctionCallingEnabled != nil {
		config["is_function_calling_enabled"] = *req.FunctionCallingEnabled
	}
	if req.Auth != nil {
		auth, err := buildCreateBedrockAuth(*req.Auth, ErrBlankUpdateField)
		if err != nil {
			return nil, err
		}
		config["auth"] = auth
	}
	if req.customAuth != nil {
		auth, err := buildCreateCustomAuth(*req.customAuth, ErrBlankUpdateField)
		if err != nil {
			return nil, err
		}
		config["auth"] = auth
	}
	if req.BaseURL != nil {
		if *req.BaseURL == "" {
			config["base_url"] = nil
		} else {
			config["base_url"] = *req.BaseURL
		}
	}
	if req.Headers != nil {
		if len(*req.Headers) == 0 {
			config["headers"] = nil
		} else {
			config["headers"] = *req.Headers
		}
	}
	if req.IsDefaultModelsEnabled != nil {
		config["is_default_models_enabled"] = *req.IsDefaultModelsEnabled
	}
	if req.ModelNames != nil {
		config["model_names"] = nonNilSlice(*req.ModelNames)
	}
	if req.ProjectID != nil {
		config["project_id"] = *req.ProjectID
	}
	if req.Location != nil {
		config["location"] = *req.Location
	}
	if req.ProjectAccessLabel != nil {
		config["project_access_label"] = *req.ProjectAccessLabel
	}
	if req.AccountID != nil {
		config["account_id"] = *req.AccountID
	}

	switch {
	case req.clientCertificate != nil && req.deleteClientCertificate:
		return nil, ErrClientCertificateConflict
	case req.clientCertificate != nil:
		config["client_certificate"] = buildUpdateClientCertificateInput(*req.clientCertificate)
	case req.deleteClientCertificate:
		config["client_certificate"] = nil
	}

	if req.Name == nil && req.Scopings == nil && len(config) == 0 {
		return nil, ErrNoUpdateFields
	}
	config["provider"] = req.provider
	id, err := resolve.FindIntegrationID(ctx, c.gen, req.Integration, req.Space, IntegrationTypeLLM)
	if err != nil {
		return nil, err
	}

	body := map[string]any{"type": string(IntegrationTypeLLM), "config": config}
	if req.Name != nil {
		body["name"] = *req.Name
	}
	if req.Scopings != nil {
		body["scopings"] = nonNilSlice(*req.Scopings)
	}
	return c.update(ctx, id, body)
}

func buildCreateClientCertificateInput(in *CreateClientCertificateInput) *generated.CreateClientCertificateInput {
	if in == nil {
		return nil
	}
	return &generated.CreateClientCertificateInput{
		CertificatePem:       in.CertificatePEM,
		PrivateKeyPem:        in.PrivateKeyPEM,
		PrivateKeyPassphrase: optfields.PtrIfSet(in.PrivateKeyPassphrase),
		ApplyToTokenEndpoint: in.ApplyToTokenEndpoint,
		ApplyToModelEndpoint: in.ApplyToModelEndpoint,
	}
}

func buildUpdateClientCertificateInput(in UpdateClientCertificateInput) generated.UpdateClientCertificateInput {
	return generated.UpdateClientCertificateInput{
		CertificatePem:       optfields.PtrIfSet(in.CertificatePEM),
		PrivateKeyPem:        optfields.PtrIfSet(in.PrivateKeyPEM),
		PrivateKeyPassphrase: optfields.PtrIfSet(in.PrivateKeyPassphrase),
		ApplyToTokenEndpoint: in.ApplyToTokenEndpoint,
		ApplyToModelEndpoint: in.ApplyToModelEndpoint,
	}
}

func validateLLMConfigStrings(provider LLMProvider, apiKey, baseURL *string, blankErr error) error {
	if err := validateNonBlankLLMField("api_key", apiKey, requiresLLMAPIKey(provider), blankErr); err != nil {
		return err
	}
	requiresBaseURL := provider == LLMProviderAzureOpenAI || provider == LLMProviderCustom || provider == LLMProviderLiteLLM
	return validateNonBlankLLMField("base_url", baseURL, requiresBaseURL, blankErr)
}

func validateVertexAIFields(projectID, location, accessLabel *string, blankErr error) error {
	if err := validateNonBlankLLMField("project_id", projectID, true, blankErr); err != nil {
		return err
	}
	if err := validateNonBlankLLMField("location", location, true, blankErr); err != nil {
		return err
	}
	return validateNonBlankLLMField("project_access_label", accessLabel, true, blankErr)
}

func requiresLLMAPIKey(provider LLMProvider) bool {
	switch provider {
	case LLMProviderOpenAI, LLMProviderAnthropic, LLMProviderGemini,
		LLMProviderLiteLLM, LLMProviderFireworks, LLMProviderTogetherAi, LLMProviderDeepSeek,
		LLMProviderTypeSafeAi, LLMProviderPerplexity, LLMProviderCloudflare:
		return true
	default:
		return false
	}
}

func validateNonBlankLLMField(field string, value *string, required bool, blankErr error) error {
	if value != nil && (required || *value != "") && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%w: %s", blankErr, field)
	}
	return nil
}

func nonNilSlice[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}

// update marshals a prepared patch body — a map so nullable fields can send an
// explicit JSON null to clear — and returns the updated integration.
func (c *Client) update(ctx context.Context, id string, body map[string]any) (*Integration, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("integrations: marshal update body: %w", err)
	}
	resp, err := c.gen.UpdateIntegrationWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if err := apierrors.CheckResponse(resp.HTTPResponse, resp.Body); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Delete removes an integration, resolving by name or ID. When req.Integration
// is a name, req.Type is required; a name without a type, like an
// unresolvable name, returns arize.ResourceNotFoundError.
func (c *Client) Delete(ctx context.Context, req DeleteRequest) error {
	id, err := resolve.FindIntegrationID(ctx, c.gen, req.Integration, req.Space, req.Type)
	if err != nil {
		return err
	}
	resp, err := c.gen.DeleteIntegrationWithResponse(ctx, id)
	if err != nil {
		return err
	}
	return apierrors.CheckResponse(resp.HTTPResponse, resp.Body)
}

// createAgentPresets maps the hand-written preset inputs to the generated
// create shape.
func createAgentPresets(in []AgentRequestPresetInput) []generated.CreateAgentRequestPresetInput {
	out := make([]generated.CreateAgentRequestPresetInput, len(in))
	for i, p := range in {
		out[i] = generated.CreateAgentRequestPresetInput{
			Name:        p.Name,
			Config:      p.Config,
			Description: optfields.PtrIfSet(p.Description),
		}
	}
	return out
}

// updateAgentPresets maps the hand-written preset inputs to the generated
// update shape.
func updateAgentPresets(in []AgentRequestPresetInput) []generated.UpdateAgentRequestPresetInput {
	out := make([]generated.UpdateAgentRequestPresetInput, len(in))
	for i, p := range in {
		out[i] = generated.UpdateAgentRequestPresetInput{
			Name:        p.Name,
			Config:      p.Config,
			Description: optfields.PtrIfSet(p.Description),
		}
	}
	return out
}
