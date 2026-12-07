package samlidentityproviders_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/samlidentityproviders"
)

func TestUpdateRoleMappingBody(t *testing.T) {
	attributes := map[string]string{"groups": "admins"}
	accountAdmin := false
	spaces := []samlidentityproviders.SpaceRole{}
	projects := []samlidentityproviders.ProjectRole{}
	var unmanagedProjects []samlidentityproviders.ProjectRole
	tests := []struct {
		name string
		req  samlidentityproviders.UpdateRoleMappingRequest
		body string
	}{
		{
			name: "omitted fields stay absent",
			req:  samlidentityproviders.UpdateRoleMappingRequest{Attributes: &attributes},
			body: `{"attributes":{"groups":"admins"}}`,
		},
		{
			name: "explicit false",
			req:  samlidentityproviders.UpdateRoleMappingRequest{IsAccountAdmin: &accountAdmin},
			body: `{"is_account_admin":false}`,
		},
		{
			name: "empty organization clears assignment",
			req:  samlidentityproviders.UpdateRoleMappingRequest{Organization: &samlidentityproviders.OrganizationRole{}},
			body: `{"organization":null}`,
		},
		{
			name: "organization assignment",
			req: samlidentityproviders.UpdateRoleMappingRequest{Organization: &samlidentityproviders.OrganizationRole{
				OrganizationID: "org", RoleID: "role",
			}},
			body: `{"organization":{"organization_id":"org","role_id":"role"}}`,
		},
		{
			name: "empty space roles clear assignments",
			req:  samlidentityproviders.UpdateRoleMappingRequest{SpaceRoles: &spaces},
			body: `{"space_roles":[]}`,
		},
		{
			name: "empty project roles clear assignments",
			req:  samlidentityproviders.UpdateRoleMappingRequest{ProjectRoles: &projects},
			body: `{"project_roles":[]}`,
		},
		{
			name: "nil project slice disables management",
			req:  samlidentityproviders.UpdateRoleMappingRequest{ProjectRoles: &unmanagedProjects},
			body: `{"project_roles":null}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPatch || r.URL.Path != "/v2/saml-identity-providers/idp/role-mappings/mapping" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var got, want map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Errorf("decode request: %v", err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Errorf("decode expected body: %v", err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %#v, want %#v", got, want)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"mapping","attributes":{"groups":"admins"},"is_account_admin":false,"space_roles":[],"project_roles":[]}`))
			}))
			t.Cleanup(server.Close)
			client, err := arize.NewClient(arize.Config{APIKey: "test-key", APIHost: server.Listener.Addr().String(), APIScheme: "http"})
			if err != nil {
				t.Fatal(err)
			}
			tt.req.IdentityProviderID = "idp"
			tt.req.MappingID = "mapping"
			mapping, err := client.SAMLIdentityProviders.UpdateRoleMapping(context.Background(), tt.req)
			if err != nil {
				t.Fatal(err)
			}
			if mapping == nil || mapping.Id == nil || *mapping.Id != "mapping" {
				t.Errorf("unexpected mapping: %+v", mapping)
			}
		})
	}
}

func TestUpdateRoleMappingRejectsInvalidInput(t *testing.T) {
	var nilAttributes map[string]string
	emptyAttributes := map[string]string{}
	tests := []struct {
		name    string
		req     samlidentityproviders.UpdateRoleMappingRequest
		message string
	}{
		{
			name:    "role without organization",
			req:     samlidentityproviders.UpdateRoleMappingRequest{Organization: &samlidentityproviders.OrganizationRole{RoleID: "role"}},
			message: "organization ID is required",
		},
		{
			name:    "pointer to nil attributes map",
			req:     samlidentityproviders.UpdateRoleMappingRequest{Attributes: &nilAttributes},
			message: "attributes must contain at least one name and value",
		},
		{
			name:    "empty attributes map",
			req:     samlidentityproviders.UpdateRoleMappingRequest{Attributes: &emptyAttributes},
			message: "attributes must contain at least one name and value",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(server.Close)
			client, err := arize.NewClient(arize.Config{APIKey: "test-key", APIHost: server.Listener.Addr().String(), APIScheme: "http"})
			if err != nil {
				t.Fatal(err)
			}
			tt.req.IdentityProviderID = "idp"
			tt.req.MappingID = "mapping"
			_, err = client.SAMLIdentityProviders.UpdateRoleMapping(context.Background(), tt.req)
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Errorf("expected %q error, got %v", tt.message, err)
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("sent %d requests for invalid input", got)
			}
		})
	}
}

func TestAddRoleMappingProjectRoles(t *testing.T) {
	var unmanaged []samlidentityproviders.ProjectRole
	empty := []samlidentityproviders.ProjectRole{}
	assigned := []samlidentityproviders.ProjectRole{{ProjectID: "project", RoleID: "project-role"}}
	tests := []struct {
		name         string
		roles        *[]samlidentityproviders.ProjectRole
		organization samlidentityproviders.OrganizationRole
		body         string
	}{
		{name: "omitted", body: `{"attributes":{"groups":"admins"},"is_account_admin":true}`},
		{name: "null disables management", roles: &unmanaged, body: `{"attributes":{"groups":"admins"},"is_account_admin":true,"project_roles":null}`},
		{name: "empty enables management", roles: &empty, body: `{"attributes":{"groups":"admins"},"is_account_admin":true,"project_roles":[]}`},
		{
			name:         "assign project role",
			roles:        &assigned,
			organization: samlidentityproviders.OrganizationRole{OrganizationID: "org", RoleID: "org-role"},
			body:         `{"attributes":{"groups":"admins"},"is_account_admin":true,"organization":{"organization_id":"org","role_id":"org-role"},"project_roles":[{"project_id":"project","role_id":"project-role"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v2/saml-identity-providers/idp/role-mappings" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var got, want map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Errorf("decode request: %v", err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Errorf("decode expected body: %v", err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %#v, want %#v", got, want)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"mapping","attributes":{"groups":"admins"},"is_account_admin":true,"space_roles":[],"project_roles":[]}`))
			}))
			t.Cleanup(server.Close)
			client, err := arize.NewClient(arize.Config{APIKey: "test-key", APIHost: server.Listener.Addr().String(), APIScheme: "http"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.SAMLIdentityProviders.AddRoleMapping(context.Background(), samlidentityproviders.AddRoleMappingRequest{
				IdentityProviderID: "idp",
				RoleMappingInput: samlidentityproviders.RoleMappingInput{
					Attributes:     map[string]string{"groups": "admins"},
					IsAccountAdmin: true,
					Organization:   tt.organization,
					ProjectRoles:   tt.roles,
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || result.Id == nil || *result.Id != "mapping" {
				t.Errorf("unexpected mapping: %+v", result)
			}
		})
	}
}

func TestCreateMappingsRejectRoleWithoutOrganization(t *testing.T) {
	tests := []struct {
		name         string
		create       bool
		accountAdmin bool
	}{
		{name: "create account admin", create: true, accountAdmin: true},
		{name: "create member", create: true},
		{name: "add account admin", accountAdmin: true},
		{name: "add member"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(server.Close)
			client, err := arize.NewClient(arize.Config{APIKey: "test-key", APIHost: server.Listener.Addr().String(), APIScheme: "http"})
			if err != nil {
				t.Fatal(err)
			}
			mapping := samlidentityproviders.RoleMappingInput{
				Attributes:     map[string]string{"groups": "engineers"},
				IsAccountAdmin: tt.accountAdmin,
				Organization:   samlidentityproviders.OrganizationRole{RoleID: "org-role"},
			}
			if tt.create {
				_, err = client.SAMLIdentityProviders.Create(context.Background(), samlidentityproviders.CreateRequest{
					EmailDomains: []string{"example.com"},
					MetadataXML:  "metadata",
					RoleMappings: []samlidentityproviders.RoleMappingInput{
						{Attributes: map[string]string{"groups": "admins"}, IsAccountAdmin: true},
						mapping,
					},
				})
			} else {
				_, err = client.SAMLIdentityProviders.AddRoleMapping(context.Background(), samlidentityproviders.AddRoleMappingRequest{
					IdentityProviderID: "idp",
					RoleMappingInput:   mapping,
				})
			}
			if err == nil || err.Error() != "organization ID is required when organization role ID is set" {
				t.Errorf("expected missing organization ID error, got %v", err)
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("sent %d requests for invalid input", got)
			}
		})
	}
}

func TestRoleMappingProjectRolesReadShape(t *testing.T) {
	for _, raw := range []string{"null", "[]"} {
		t.Run(raw, func(t *testing.T) {
			var mapping samlidentityproviders.RoleMapping
			if err := json.Unmarshal([]byte(`{"project_roles":`+raw+`}`), &mapping); err != nil {
				t.Fatal(err)
			}
			if (mapping.ProjectRoles == nil) != (raw == "null") {
				t.Fatalf("project_roles did not preserve %s", raw)
			}
			encoded, err := json.Marshal(mapping)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields["project_roles"]) != raw {
				t.Fatalf("project_roles = %s, want %s", fields["project_roles"], raw)
			}
		})
	}
}
