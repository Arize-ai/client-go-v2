package samlidentityproviders

import (
	"encoding/json"
	"testing"
)

func TestInitialMappingProjectRoles(t *testing.T) {
	var disabled []ProjectRole
	empty := []ProjectRole{}
	assigned := []ProjectRole{{ProjectID: "project", RoleID: "role"}}
	cases := []struct {
		name    string
		roles   *[]ProjectRole
		want    string
		present bool
	}{
		{name: "omitted"},
		{name: "disabled", roles: &disabled, want: "null", present: true},
		{name: "clear", roles: &empty, want: "[]", present: true},
		{name: "assign", roles: &assigned, want: `[{"project_id":"project","role_id":"role"}]`, present: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values, err := initialMappings([]RoleMappingInput{{ProjectRoles: tc.roles}})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal((*values)[0])
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}
			value, present := body["project_roles"]
			if present != tc.present || string(value) != tc.want {
				t.Fatalf("project_roles = %s, present %v; want %s, present %v", value, present, tc.want, tc.present)
			}
		})
	}
}
