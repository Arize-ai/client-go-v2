package aiintegrations

import (
	"encoding/json"
	"fmt"

	"github.com/Arize-ai/client-go-v2/arize/internal/generated"
)

// ProviderMetadata is the typed oneOf wrapper for provider-specific
// configuration on CreateRequest.ProviderMetadata and
// UpdateRequest.ProviderMetadata. Set exactly one of AWS, GCP, or Cloudflare.
//
// On the wire this serializes as the bare provider-metadata object with
// kind="AWS", kind="GCP", or kind="CLOUDFLARE" (the discriminator is set
// automatically).
//
// On UpdateRequest, an empty wrapper (all variants nil) marshals as JSON
// null — the OpenAPI "Pass null to remove" signal — to clear the existing
// provider metadata. On CreateRequest, that shape will be rejected by the
// server when the provider requires metadata (AWS Bedrock, Vertex AI,
// Cloudflare). Cloudflare metadata cannot be removed.
type ProviderMetadata struct {
	// AWS, when non-nil, configures AWS Bedrock provider metadata. Required
	// when CreateRequest.Provider is AIIntegrationProviderAWSBedrock.
	AWS *AWSProviderMetadata
	// GCP, when non-nil, configures Vertex AI (GCP) provider metadata.
	// Required when CreateRequest.Provider is AIIntegrationProviderVertexAI.
	GCP *GCPProviderMetadata
	// Cloudflare, when non-nil, configures Cloudflare provider metadata.
	// Required when CreateRequest.Provider is AIIntegrationProviderCloudflare.
	Cloudflare *CloudflareProviderMetadata
}

// MarshalJSON serializes the active variant, automatically setting the kind
// discriminator. Returns an error if more than one variant is non-nil.
func (p ProviderMetadata) MarshalJSON() ([]byte, error) {
	set := 0
	for _, present := range []bool{p.AWS != nil, p.GCP != nil, p.Cloudflare != nil} {
		if present {
			set++
		}
	}
	switch {
	case set > 1:
		return nil, fmt.Errorf("aiintegrations: ProviderMetadata.AWS, ProviderMetadata.GCP, and ProviderMetadata.Cloudflare are mutually exclusive; set exactly one")
	case p.AWS != nil:
		m := *p.AWS
		m.Kind = generated.AwsProviderMetadataKindAWS
		return json.Marshal(m)
	case p.GCP != nil:
		m := *p.GCP
		m.Kind = generated.GcpProviderMetadataKindGCP
		return json.Marshal(m)
	case p.Cloudflare != nil:
		m := *p.Cloudflare
		m.Kind = generated.CloudflareProviderMetadataKindCLOUDFLARE
		return json.Marshal(m)
	default:
		return []byte("null"), nil
	}
}
