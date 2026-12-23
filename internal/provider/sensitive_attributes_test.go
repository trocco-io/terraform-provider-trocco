package provider

import (
	"context"
	"regexp"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// secretAttributeName matches the names an attribute holding a secret tends to
// have. It is deliberately broad: a name that looks like a secret has to either
// be marked sensitive or be listed below with a reason.
var secretAttributeName = regexp.MustCompile(`(?i)(password|passphrase|secret|token|private_key|json_key|credential|api_key|cert|wallet)`)

// secretAttributePath names the attributes whose own name is too common to put in
// the pattern above. A bare "key" would also catch merge_keys, update_key and the
// header keys, so the ones that do hold a secret are named by where they sit.
var secretAttributePath = regexp.MustCompile(`(?i)\.gateway\.key$`)

// attributesThatOnlyLookLikeSecrets are the attributes whose names match the
// pattern above while holding nothing secret. Each one is listed with what it
// actually holds. An attribute added to this list stops being checked, so a new
// entry should say why it is safe.
var attributesThatOnlyLookLikeSecrets = map[string]string{
	"trocco_connection.has_client_secret":                                                          "reports whether a client secret is held, not the secret itself",
	"trocco_custom_connector_input.access_token_uri":                                               "the address a token is requested from",
	"trocco_custom_connector_output.access_token_uri":                                              "the address a token is requested from",
	"trocco_custom_connector_input.endpoints[].paginator.page_token_option":                        "names the paging style, such as the parameter the next page is read from",
	"trocco_job_definition.input_option.custom_connector_input_option.paginator.page_token_option": "names the paging style, such as the parameter the next page is read from",
	"trocco_connection.client_certificate_enabled":                                                 "reports whether a client certificate is held, not the certificate",
	"trocco_connection.has_wallet_file":                                                            "reports whether a wallet file is held, not the file",
	"trocco_user.password_auto_generated":                                                          "reports whether a password was generated, not the password",
}

func collectUnmarkedSecrets(path string, attrs map[string]rschema.Attribute, found *[]string, reached map[string]bool) {
	for name, attr := range attrs {
		full := path + name
		if secretAttributeName.MatchString(name) || secretAttributePath.MatchString(full) {
			if _, allowed := attributesThatOnlyLookLikeSecrets[full]; allowed {
				reached[full] = true
			} else if !attr.IsSensitive() {
				*found = append(*found, full)
			}
		}
		switch a := attr.(type) {
		case rschema.SingleNestedAttribute:
			collectUnmarkedSecrets(full+".", a.Attributes, found, reached)
		case rschema.ListNestedAttribute:
			collectUnmarkedSecrets(full+"[].", a.NestedObject.Attributes, found, reached)
		case rschema.SetNestedAttribute:
			collectUnmarkedSecrets(full+"[].", a.NestedObject.Attributes, found, reached)
		case rschema.MapNestedAttribute:
			collectUnmarkedSecrets(full+"[].", a.NestedObject.Attributes, found, reached)
		}
	}
}

// An attribute holding a secret has to be marked sensitive, so that a plan shows
// it as (sensitive) rather than printing it. The plan output itself cannot be
// read from a test, so the schema is checked instead.
func TestSensitiveAttributesAreMarked(t *testing.T) {
	ctx := context.Background()
	provider, ok := New("test")().(*TroccoProvider)
	if !ok {
		t.Fatal("the provider is not a *TroccoProvider")
	}

	var found []string
	reached := map[string]bool{}
	for _, newResource := range provider.Resources(ctx) {
		r := newResource()

		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "trocco"}, &meta)

		var schemaResponse resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)

		collectUnmarkedSecrets(meta.TypeName+".", schemaResponse.Schema.Attributes, &found, reached)
	}

	sort.Strings(found)
	for _, attribute := range found {
		t.Errorf("%s looks like it holds a secret but is not marked sensitive. Mark it, or add it to attributesThatOnlyLookLikeSecrets with what it actually holds.", attribute)
	}

	// An entry that stops matching anything after a rename would sit here
	// unnoticed, and would no longer cover whatever took its place.
	var stale []string
	for attribute := range attributesThatOnlyLookLikeSecrets {
		if !reached[attribute] {
			stale = append(stale, attribute)
		}
	}
	sort.Strings(stale)
	for _, attribute := range stale {
		t.Errorf("%s is listed in attributesThatOnlyLookLikeSecrets but no attribute of that name exists. Remove it, or correct the name.", attribute)
	}
}
