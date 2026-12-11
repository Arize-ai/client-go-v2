package spaces

import "github.com/Arize-ai/client-go-v2/arize/internal/generated"

// Response, list, membership, and role types remain aliases to the generated
// wire shapes so callers can construct and assert on them without importing
// internal/generated.
type (
	Space                          = generated.Space
	ListSpaces                     = generated.ListSpacesResponse
	ListSpaceUsers                 = generated.ListSpaceUsersResponse
	SpaceMembership                = generated.SpaceMembership
	SpaceUser                      = generated.SpaceUser
	SpaceRoleAssignment            = generated.SpaceRoleAssignment
	PredefinedSpaceRole            = generated.PredefinedRoleAssignment
	CustomSpaceRole                = generated.CustomRoleAssignment
	UserSpaceRole                  = generated.UserSpaceRole
	RoleAssignmentType             = generated.SpaceRoleAssignmentType
	RoleLineageEntry               = generated.RoleLineageEntry
	PredefinedRoleLineageEntry     = generated.PredefinedRoleLineageEntry
	PredefinedRoleLineageEntryName = generated.PredefinedRoleLineageEntryName
	PredefinedRoleLineageEntryType = generated.PredefinedRoleLineageEntryType
	CustomRoleLineageEntry         = generated.CustomRoleLineageEntry
	CustomRoleLineageEntryType     = generated.CustomRoleLineageEntryType
	RoleResourceType               = generated.RoleResourceType
	UserType                       = generated.UserType
	DefaultLLMIntegration          = generated.DefaultLLMIntegration
	DefaultLLMIntegrationResponse  = generated.DefaultLLMIntegrationResponse
	DefaultAgentRuntime            = generated.DefaultAgentRuntime
)

// UserSpaceRole enum values.
const (
	UserSpaceRoleAdmin     = generated.UserSpaceRoleADMIN
	UserSpaceRoleMember    = generated.UserSpaceRoleMEMBER
	UserSpaceRoleReadOnly  = generated.UserSpaceRoleREADONLY
	UserSpaceRoleAnnotator = generated.UserSpaceRoleANNOTATOR
)

// Space role assignment discriminator constants.
const (
	RoleAssignmentTypePredefined = generated.SpaceRoleAssignmentTypePREDEFINED
	RoleAssignmentTypeCustom     = generated.SpaceRoleAssignmentTypeCUSTOM
)

// Role resource type (hierarchy level) constants.
const (
	RoleResourceTypeAccount      = generated.RoleResourceTypeACCOUNT
	RoleResourceTypeOrganization = generated.RoleResourceTypeORGANIZATION
	RoleResourceTypeSpace        = generated.RoleResourceTypeSPACE
	RoleResourceTypeProject      = generated.RoleResourceTypePROJECT
)

// User type constants.
const (
	UserTypeHuman = generated.UserTypeHUMAN
	UserTypeBot   = generated.UserTypeBOT
)

const (
	PredefinedRoleLineageEntryNameAdmin        = generated.PredefinedRoleLineageEntryNameADMIN
	PredefinedRoleLineageEntryNameMember       = generated.PredefinedRoleLineageEntryNameMEMBER
	PredefinedRoleLineageEntryNameMemberUIOnly = generated.PredefinedRoleLineageEntryNameMEMBERUIONLY
	PredefinedRoleLineageEntryNameReadOnly     = generated.PredefinedRoleLineageEntryNameREADONLY
	PredefinedRoleLineageEntryNameAnnotator    = generated.PredefinedRoleLineageEntryNameANNOTATOR
)

const (
	PredefinedRoleLineageEntryTypePredefined = generated.PredefinedRoleLineageEntryTypePREDEFINED
)

const (
	CustomRoleLineageEntryTypeCustom = generated.CustomRoleLineageEntryTypeCUSTOM
)

// AssignPredefinedRole builds a role assignment naming one of the predefined
// UserSpaceRole values (e.g. UserSpaceRoleMember). Pass the result as
// AddUserRequest.Role.
func AssignPredefinedRole(name UserSpaceRole) SpaceRoleAssignment {
	var role SpaceRoleAssignment
	// From* only marshals a fixed two-field struct and sets the discriminator
	// internally; it cannot fail, so the error is safely discarded.
	_ = role.FromPredefinedRoleAssignment(PredefinedSpaceRole{Name: name})
	return role
}

// AssignCustomRole builds a role assignment referencing an existing custom RBAC
// role by its ID (see the roles package). Pass the result as
// AddUserRequest.Role.
func AssignCustomRole(roleID string) SpaceRoleAssignment {
	var role SpaceRoleAssignment
	_ = role.FromCustomRoleAssignment(CustomSpaceRole{Id: roleID})
	return role
}

// GetRequest selects a single space.
type GetRequest struct {
	// Space accepts either a space name or ID.
	Space string
}

// CreateRequest is the request body for creating a new space.
type CreateRequest struct {
	// Name of the space (must be unique within the organization).
	Name string
	// Organization accepts either an organization name or ID and identifies the
	// parent organization for the new space.
	Organization string
	// Description is an optional brief description of the space's purpose. When
	// empty, the space is created without a description.
	Description string
	// IsPrivate controls whether the space is private. Private spaces are only
	// visible to their members and account/org/space admins. When false (the
	// default), the space is public.
	IsPrivate bool
}

// UpdateRequest is the request body for updating an existing space. Leave a
// field nil to preserve its current value.
type UpdateRequest struct {
	// Space accepts either a space name or ID.
	Space string
	// Name is optional. When non-nil, sets a new name for the space; when nil,
	// the existing name is preserved.
	Name *string
	// Description is optional. When non-nil, sets a new description (pass a
	// pointer to an empty string to clear the existing description with JSON
	// null); when nil, the existing description is preserved.
	Description *string
	// IsPrivate is optional. When non-nil, sets the space visibility: true makes
	// it private (visible only to members and admins), false makes it public.
	// When nil, the existing visibility is preserved.
	IsPrivate *bool
	// DefaultLLMIntegration is optional. When non-nil, it replaces the space's
	// default LLM integration. Set ClearDefaultLLMIntegration to remove it.
	DefaultLLMIntegration *DefaultLLMIntegration
	// ClearDefaultLLMIntegration removes the space's default LLM integration.
	// It cannot be combined with DefaultLLMIntegration.
	ClearDefaultLLMIntegration bool
	// MlModelsEnabled is optional. When non-nil, enables or disables ML models.
	MlModelsEnabled *bool
	// GradientStartColor is optional. When non-nil, sets the avatar gradient's
	// starting color.
	GradientStartColor *string
	// GradientEndColor is optional. When non-nil, sets the avatar gradient's
	// ending color.
	GradientEndColor *string
	// DefaultAgentRuntime is optional. When non-nil, replaces the default agent
	// runtime. Set ClearDefaultAgentRuntime to remove it.
	DefaultAgentRuntime *DefaultAgentRuntime
	// ClearDefaultAgentRuntime removes the default agent runtime. It cannot be
	// combined with DefaultAgentRuntime.
	ClearDefaultAgentRuntime bool
}

// DeleteRequest identifies a space to delete. Deletion is irreversible and
// cascades to all child resources (projects, datasets, monitors, custom
// metrics, etc.).
type DeleteRequest struct {
	// Space accepts either a space name or ID.
	Space string
}

// ListRequest holds optional filters for listing spaces.
type ListRequest struct {
	// Organization is an optional name-or-ID filter. When non-empty, only
	// spaces belonging to this organization are returned.
	Organization string
	// Name is an optional case-insensitive substring filter on the space name.
	// When empty, results are not filtered by name.
	Name string
	// Limit is the optional maximum number of items to return (max 100). When
	// zero, the SDK applies a default of 50.
	Limit int
	// Cursor is the optional opaque pagination cursor from a previous
	// response's pagination.next_cursor. When empty, results start from the
	// first page.
	Cursor string
}

// ListUsersRequest holds optional filters for listing users in a space.
type ListUsersRequest struct {
	// Space accepts either a space name or ID.
	Space string
	// Limit is the optional maximum number of items to return (max 100). When
	// zero, the SDK applies a default of 50.
	Limit int
	// Cursor is the optional opaque pagination cursor from a previous
	// response's pagination.next_cursor. When empty, results start from the
	// first page.
	Cursor string
	// UserType optionally filters humans or bots; empty returns both.
	UserType UserType
}

// AddUserRequest adds a user to a space, or upserts their role if they are
// already a member.
type AddUserRequest struct {
	// Space accepts either a space name or ID.
	Space string
	// UserID is the unique identifier of the user to add.
	UserID string
	// Role is the role assignment for the user on this space. Build it with
	// AssignPredefinedRole (one of the UserSpaceRole values) or AssignCustomRole
	// (an existing custom role ID).
	Role SpaceRoleAssignment
}

// RemoveUserRequest removes a user from a space. Removes both the legacy
// SpaceMembers row and any RBAC role bindings for the user on this space.
type RemoveUserRequest struct {
	// Space accepts either a space name or ID.
	Space string
	// UserID is the unique identifier of the user to remove.
	UserID string
}
