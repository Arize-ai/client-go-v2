package samlidentityproviders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/Arize-ai/client-go-v2/arize/internal/apierrors"
	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
	"github.com/Arize-ai/client-go-v2/arize/internal/optfields"
	"github.com/Arize-ai/client-go-v2/arize/internal/prerelease"
)

type Client struct {
	gen *generated.ClientWithResponses
}

func New(gen *generated.ClientWithResponses) *Client { return &Client{gen: gen} }

func (c *Client) List(ctx context.Context, req ListRequest) (*ListSAMLIdentityProviders, error) {
	prerelease.Warn("saml_identity_providers.list", prerelease.Alpha)
	response, err := c.gen.ListSamlIdentityProvidersWithResponse(ctx, &generated.ListSamlIdentityProvidersParams{Limit: optfields.PtrIfSet(req.Limit), Cursor: optfields.PtrIfSet(req.Cursor)})
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON200, nil
}
func (c *Client) Create(ctx context.Context, req CreateRequest) (*IdentityProvider, error) {
	prerelease.Warn("saml_identity_providers.create", prerelease.Alpha)
	mappings, err := initialMappings(req.RoleMappings)
	if err != nil {
		return nil, err
	}
	response, err := c.gen.CreateSamlIdentityProviderWithResponse(ctx, generated.CreateSamlIdentityProviderRequest{
		EmailDomains: req.EmailDomains, MetadataUrl: optfields.PtrIfSet(req.MetadataURL), MetadataXml: optfields.PtrIfSet(req.MetadataXML),
		DefaultOrganizationId: optfields.PtrIfSet(req.DefaultOrganizationID), DefaultSpaceId: optfields.PtrIfSet(req.DefaultSpaceID), DefaultOrganizationRoleId: optfields.PtrIfSet(req.DefaultOrganizationRoleID), DefaultSpaceRoleId: optfields.PtrIfSet(req.DefaultSpaceRoleID), EnforceSaml: req.EnforceSAML, SyncUserRoles: req.SyncUserRoles, SignAuthn: req.SignAuthn, AllowLoginWithDefaults: req.AllowLoginWithDefaults, RoleMappings: mappings,
	})
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON201, nil
}
func (c *Client) Get(ctx context.Context, req GetRequest) (*IdentityProvider, error) {
	prerelease.Warn("saml_identity_providers.get", prerelease.Alpha)
	response, err := c.gen.GetSamlIdentityProviderWithResponse(ctx, req.IdentityProviderID)
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON200, nil
}
func (c *Client) Update(ctx context.Context, req UpdateRequest) (*IdentityProvider, error) {
	prerelease.Warn("saml_identity_providers.update", prerelease.Alpha)
	body := map[string]any{}
	if req.EmailDomains != nil {
		body["email_domains"] = *req.EmailDomains
	}
	if req.MetadataURL != nil {
		body["metadata_url"] = *req.MetadataURL
	}
	if req.MetadataXML != nil {
		body["metadata_xml"] = *req.MetadataXML
	}
	defaults := map[string]*string{"default_organization_id": req.DefaultOrganizationID, "default_space_id": req.DefaultSpaceID, "default_organization_role_id": req.DefaultOrganizationRoleID, "default_space_role_id": req.DefaultSpaceRoleID}
	for field, value := range defaults {
		if value != nil {
			if *value == "" {
				body[field] = nil
			} else {
				body[field] = *value
			}
		}
	}
	flags := map[string]*bool{"enforce_saml": req.EnforceSAML, "sync_user_roles": req.SyncUserRoles, "sign_authn": req.SignAuthn, "allow_login_with_defaults": req.AllowLoginWithDefaults}
	for field, value := range flags {
		if value != nil {
			body[field] = *value
		}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	response, err := c.gen.UpdateSamlIdentityProviderWithBodyWithResponse(ctx, req.IdentityProviderID, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON200, nil
}
func (c *Client) Delete(ctx context.Context, req DeleteRequest) error {
	prerelease.Warn("saml_identity_providers.delete", prerelease.Alpha)
	response, err := c.gen.DeleteSamlIdentityProviderWithResponse(ctx, req.IdentityProviderID)
	if err != nil {
		return err
	}
	return apierrors.CheckResponse(response.HTTPResponse, response.Body)
}
func initialMappings(values []RoleMappingInput) (*[]generated.CreateSamlRoleMappingRequest, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]generated.CreateSamlRoleMappingRequest, 0, len(values))
	for _, value := range values {
		if value.Organization.OrganizationID == "" && value.Organization.RoleID != "" {
			return nil, errors.New("organization ID is required when organization role ID is set")
		}
		mapping := generated.CreateSamlRoleMappingRequest{Attributes: value.Attributes, IsAccountAdmin: value.IsAccountAdmin}
		if value.Organization.OrganizationID != "" {
			mapping.Organization = &generated.SamlOrganizationAssignment{OrganizationId: value.Organization.OrganizationID, RoleId: value.Organization.RoleID}
		}
		if value.SpaceRoles != nil {
			spaces := make([]generated.SamlSpaceAssignment, 0, len(value.SpaceRoles))
			for _, space := range value.SpaceRoles {
				spaces = append(spaces, generated.SamlSpaceAssignment{SpaceId: space.SpaceID, RoleId: space.RoleID})
			}
			mapping.SpaceRoles = &spaces
		}
		if value.ProjectRoles != nil {
			var projects []generated.SamlProjectAssignment
			if *value.ProjectRoles != nil {
				projects = make([]generated.SamlProjectAssignment, 0, len(*value.ProjectRoles))
			}
			for _, project := range *value.ProjectRoles {
				projects = append(projects, generated.SamlProjectAssignment{ProjectId: project.ProjectID, RoleId: project.RoleID})
			}
			mapping.ProjectRoles = &projects
		}
		result = append(result, mapping)
	}
	return &result, nil
}

func (c *Client) ListRoleMappings(ctx context.Context, req ListRoleMappingsRequest) (*ListSAMLRoleMappings, error) {
	prerelease.Warn("saml_identity_providers.list_role_mappings", prerelease.Alpha)
	response, err := c.gen.ListSamlRoleMappingsWithResponse(ctx, req.IdentityProviderID, &generated.ListSamlRoleMappingsParams{Limit: optfields.PtrIfSet(req.Limit), Cursor: optfields.PtrIfSet(req.Cursor)})
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON200, nil
}
func (c *Client) AddRoleMapping(ctx context.Context, req AddRoleMappingRequest) (*RoleMapping, error) {
	prerelease.Warn("saml_identity_providers.add_role_mapping", prerelease.Alpha)
	mappings, err := initialMappings([]RoleMappingInput{req.RoleMappingInput})
	if err != nil {
		return nil, err
	}
	body := (*mappings)[0]
	response, err := c.gen.AddSamlRoleMappingWithResponse(ctx, req.IdentityProviderID, body)
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON201, nil
}
func (c *Client) UpdateRoleMapping(ctx context.Context, req UpdateRoleMappingRequest) (*RoleMapping, error) {
	prerelease.Warn("saml_identity_providers.update_role_mapping", prerelease.Alpha)
	body := map[string]any{}
	if req.Attributes != nil {
		if len(*req.Attributes) == 0 {
			return nil, errors.New("attributes must contain at least one name and value")
		}
		body["attributes"] = *req.Attributes
	}
	if req.IsAccountAdmin != nil {
		body["is_account_admin"] = *req.IsAccountAdmin
	}
	if req.Organization != nil {
		if req.Organization.OrganizationID == "" {
			if req.Organization.RoleID != "" {
				return nil, errors.New("organization ID is required when organization role ID is set")
			}
			body["organization"] = nil
		} else {
			body["organization"] = generated.SamlOrganizationAssignment{OrganizationId: req.Organization.OrganizationID, RoleId: req.Organization.RoleID}
		}
	}
	if req.SpaceRoles != nil {
		values := make([]generated.SamlSpaceAssignment, 0, len(*req.SpaceRoles))
		for _, value := range *req.SpaceRoles {
			values = append(values, generated.SamlSpaceAssignment{SpaceId: value.SpaceID, RoleId: value.RoleID})
		}
		body["space_roles"] = values
	}
	if req.ProjectRoles != nil {
		if *req.ProjectRoles == nil {
			body["project_roles"] = nil
		} else {
			values := make([]generated.SamlProjectAssignment, 0, len(*req.ProjectRoles))
			for _, value := range *req.ProjectRoles {
				values = append(values, generated.SamlProjectAssignment{ProjectId: value.ProjectID, RoleId: value.RoleID})
			}
			body["project_roles"] = values
		}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	response, err := c.gen.UpdateSamlRoleMappingWithBodyWithResponse(ctx, req.IdentityProviderID, req.MappingID, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if err = apierrors.CheckResponse(response.HTTPResponse, response.Body); err != nil {
		return nil, err
	}
	return response.JSON200, nil
}
func (c *Client) RemoveRoleMapping(ctx context.Context, req RemoveRoleMappingRequest) error {
	prerelease.Warn("saml_identity_providers.remove_role_mapping", prerelease.Alpha)
	response, err := c.gen.RemoveSamlRoleMappingWithResponse(ctx, req.IdentityProviderID, req.MappingID)
	if err != nil {
		return err
	}
	return apierrors.CheckResponse(response.HTTPResponse, response.Body)
}
