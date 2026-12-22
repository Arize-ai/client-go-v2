package integrations

import "errors"

// ErrNoUpdateFields is returned when an update request contains no patch fields.
// Compare with errors.Is.
var ErrNoUpdateFields = errors.New("integrations: at least one patch field must be provided")

// ErrBlankCreateField is returned when an LLM create supplies a blank
// configuration value or omits a required value. Compare with errors.Is.
var ErrBlankCreateField = errors.New("integrations: create field cannot be blank")

// ErrBlankUpdateField is returned when an LLM update supplies a blank
// configuration value where a nonblank value is required. Compare with errors.Is.
var ErrBlankUpdateField = errors.New("integrations: update field cannot be blank")

// ErrNilInputSchema is returned when a write supplies a nil input schema.
var ErrNilInputSchema = errors.New("integrations: input_schema must be an object")

// ErrInvalidBooleanSetting is returned when an LLM create specifies an
// unsupported BooleanSetting value. Compare with errors.Is.
var ErrInvalidBooleanSetting = errors.New("integrations: invalid boolean setting")

// ErrClientCertificateConflict is returned by UpdateCustom when both
// ClientCertificate and DeleteClientCertificate are set. Compare with
// errors.Is.
var ErrClientCertificateConflict = errors.New("integrations: set ClientCertificate or DeleteClientCertificate, not both")

// ErrInvalidBedrockAuth is returned when a CreateAWSBedrockAuth does not have
// exactly one auth mode set. Compare with errors.Is.
var ErrInvalidBedrockAuth = errors.New("integrations: exactly one AWS Bedrock auth mode must be set")

// ErrInvalidCustomAuth is returned when a CreateCustomAuth does not have
// exactly one auth mode set. Compare with errors.Is.
var ErrInvalidCustomAuth = errors.New("integrations: exactly one custom endpoint auth mode must be set")

// ErrConflictingCustomCredentials is returned when a Custom integration
// request supplies both a top-level API key and Auth. Compare with errors.Is.
var ErrConflictingCustomCredentials = errors.New("integrations: supply either api_key or auth for CUSTOM")

// ErrInvalidTestModel is returned when the trimmed model is empty or too long.
var ErrInvalidTestModel = errors.New("integrations: model must contain 1–256 characters after trimming")
