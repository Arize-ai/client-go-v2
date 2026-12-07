package main

import (
	"context"
	"fmt"
	"github.com/Arize-ai/client-go-v2/arize"
	"github.com/Arize-ai/client-go-v2/arize/samlidentityproviders"
	"os"
)

func main() {
	ctx := context.Background()
	client, err := arize.NewClient(arize.Config{})
	if err != nil {
		panic(err)
	}
	xml, err := os.ReadFile(os.Getenv("SAML_METADATA_XML_FILE"))
	if err != nil {
		panic(err)
	}
	created, err := client.SAMLIdentityProviders.Create(ctx, samlidentityproviders.CreateRequest{EmailDomains: []string{os.Getenv("SAML_TEST_DOMAIN")}, MetadataXML: string(xml), SyncUserRoles: true, SignAuthn: true, RoleMappings: []samlidentityproviders.RoleMappingInput{{Attributes: map[string]string{"groups": "rest-admins"}, IsAccountAdmin: true}}})
	if err != nil {
		panic(err)
	}
	page, err := client.SAMLIdentityProviders.List(ctx, samlidentityproviders.ListRequest{})
	if err != nil {
		panic(err)
	}
	fmt.Println(page)
	idp, err := client.SAMLIdentityProviders.Get(ctx, samlidentityproviders.GetRequest{IdentityProviderID: created.Id})
	if err != nil {
		panic(err)
	}
	fmt.Println(idp)
	syncRoles := false
	updated, err := client.SAMLIdentityProviders.Update(ctx, samlidentityproviders.UpdateRequest{IdentityProviderID: created.Id, SyncUserRoles: &syncRoles})
	if err != nil {
		panic(err)
	}
	fmt.Println(updated)
	added, err := client.SAMLIdentityProviders.AddRoleMapping(ctx, samlidentityproviders.AddRoleMappingRequest{IdentityProviderID: created.Id, RoleMappingInput: samlidentityproviders.RoleMappingInput{Attributes: map[string]string{"groups": "rest-secondary"}, IsAccountAdmin: true}})
	if err != nil {
		panic(err)
	}
	if added.Id == nil {
		panic("Read the configuration again to obtain the mapping ID")
	}
	mappingID := *added.Id
	attributes := map[string]string{"groups": "rest-secondary-renamed"}
	mapping, err := client.SAMLIdentityProviders.UpdateRoleMapping(ctx, samlidentityproviders.UpdateRoleMappingRequest{IdentityProviderID: created.Id, MappingID: mappingID, Attributes: &attributes})
	if err != nil {
		panic(err)
	}
	if mapping.Id == nil || *mapping.Id != mappingID {
		panic("Mapping ID changed during an update")
	}
	mappings, err := client.SAMLIdentityProviders.ListRoleMappings(ctx, samlidentityproviders.ListRoleMappingsRequest{IdentityProviderID: created.Id})
	if err != nil {
		panic(err)
	}
	fmt.Println(mappings)
	if err := client.SAMLIdentityProviders.RemoveRoleMapping(ctx, samlidentityproviders.RemoveRoleMappingRequest{IdentityProviderID: created.Id, MappingID: mappingID}); err != nil {
		panic(err)
	}
	if err := client.SAMLIdentityProviders.Delete(ctx, samlidentityproviders.DeleteRequest{IdentityProviderID: created.Id}); err != nil {
		panic(err)
	}
}
