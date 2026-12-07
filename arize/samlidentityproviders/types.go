package samlidentityproviders

import "github.com/Arize-ai/client-go-v2/arize/internal/generated"

type IdentityProviderSummary = generated.SamlIdentityProviderSummary
type IdentityProvider = generated.SamlIdentityProvider
type ListSAMLIdentityProviders = generated.ListSamlIdentityProvidersResponse
type RoleMapping = generated.SamlRoleMapping
type OrganizationAssignment = generated.SamlOrganizationAssignment
type SpaceAssignment = generated.SamlSpaceAssignment
type ProjectAssignment = generated.SamlProjectAssignment
type DomainVerification = generated.SamlDomainVerification

type ListRequest struct {
	// Limit is optional. Zero uses the server page-size default.
	Limit int
	// Cursor is optional. Empty starts the first page.
	Cursor string
}
type GetRequest struct{ IdentityProviderID string }
type DeleteRequest = GetRequest

type OrganizationRole struct {
	OrganizationID string
	RoleID         string
}
type SpaceRole struct {
	SpaceID string
	RoleID  string
}
type ProjectRole struct {
	ProjectID string
	RoleID    string
}
type RoleMappingInput struct {
	Attributes     map[string]string
	IsAccountAdmin bool
	// Organization is optional for an account-admin mapping. Zero omits it, equivalent to null on create.
	// A role ID requires an organization ID.
	Organization OrganizationRole
	SpaceRoles   []SpaceRole
	// ProjectRoles: nil omits; a pointer to a nil slice sends null; a pointer to an empty slice sends [].
	ProjectRoles *[]ProjectRole
}

type CreateRequest struct {
	EmailDomains []string
	// MetadataURL is optional when MetadataXML is set. Empty omits the URL.
	MetadataURL string
	// MetadataXML is optional when MetadataURL is set. Empty omits the XML.
	MetadataXML string
	// DefaultOrganizationID is optional. Empty omits it; required when default login is enabled.
	DefaultOrganizationID string
	// DefaultSpaceID is optional. Empty omits it; required when default login is enabled.
	DefaultSpaceID string
	// DefaultOrganizationRoleID is optional. Empty omits it; required when default login is enabled.
	DefaultOrganizationRoleID string
	// DefaultSpaceRoleID is optional. Empty omits it; required when default login is enabled.
	DefaultSpaceRoleID     string
	EnforceSAML            bool
	SyncUserRoles          bool
	SignAuthn              bool
	AllowLoginWithDefaults bool
	// RoleMappings is optional when defaults are enabled. Nil omits the initial mappings.
	RoleMappings []RoleMappingInput
}
type UpdateRequest struct {
	IdentityProviderID string
	// EmailDomains preserves on nil and replaces otherwise. An empty list is invalid.
	EmailDomains *[]string
	// MetadataURL preserves on nil and replaces the metadata source otherwise. Empty is invalid.
	MetadataURL *string
	// MetadataXML preserves on nil and replaces the metadata source otherwise. Empty is invalid.
	MetadataXML *string
	// DefaultOrganizationID preserves on nil and sets otherwise. Empty sends null.
	DefaultOrganizationID *string
	// DefaultSpaceID preserves on nil and sets otherwise. Empty sends null.
	DefaultSpaceID *string
	// DefaultOrganizationRoleID preserves on nil and sets otherwise. Empty sends null.
	DefaultOrganizationRoleID *string
	// DefaultSpaceRoleID preserves on nil and sets otherwise. Empty sends null.
	DefaultSpaceRoleID *string
	// EnforceSAML preserves on nil and applies true or false otherwise.
	EnforceSAML *bool
	// SyncUserRoles preserves on nil and applies true or false otherwise.
	SyncUserRoles *bool
	// SignAuthn preserves on nil and applies true or false otherwise.
	SignAuthn *bool
	// AllowLoginWithDefaults preserves on nil. False also clears all default fields.
	AllowLoginWithDefaults *bool
}

type ListSAMLRoleMappings = generated.ListSamlRoleMappingsResponse

type ListRoleMappingsRequest struct {
	IdentityProviderID string
	// Limit is optional. Zero uses the server page-size default of 100.
	Limit int
	// Cursor is optional. Empty starts the first page.
	Cursor string
}
type AddRoleMappingRequest struct {
	IdentityProviderID string
	RoleMappingInput
}
type UpdateRoleMappingRequest struct {
	IdentityProviderID string
	MappingID          string
	// Attributes preserves on nil and replaces otherwise. Nil and empty maps are invalid when supplied.
	Attributes *map[string]string
	// IsAccountAdmin preserves on nil and applies true or false otherwise.
	IsAccountAdmin *bool
	// Organization preserves on nil and sends null when both IDs are empty.
	// A role ID without an organization ID is invalid.
	Organization *OrganizationRole
	// SpaceRoles preserves on nil and replaces otherwise. An empty list clears assignments.
	SpaceRoles *[]SpaceRole
	// ProjectRoles preserves on nil. A pointer to a nil slice leaves this mapping unmanaged; an empty slice clears assignments.
	// Manual project roles are preserved only when every mapping is unmanaged.
	ProjectRoles *[]ProjectRole
}
type RemoveRoleMappingRequest struct {
	IdentityProviderID string
	MappingID          string
}
