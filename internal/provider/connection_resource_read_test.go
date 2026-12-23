package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestWorkloadIdentityFederationConfigState(t *testing.T) {
	t.Run("returns null when the API holds nothing", func(t *testing.T) {
		got := workloadIdentityFederationConfigState(nil, types.StringValue(`{"type":"external_account"}`))

		if !got.IsNull() {
			t.Errorf("expected null, got %q", got.ValueString())
		}
	})

	// The attribute is a JSON string while the API returns an object, so the
	// value already in the state is kept when it means the same thing. A user
	// writes the configuration with their own spacing, and rewriting it on
	// every read would show a difference that never goes away.
	t.Run("keeps the value in the state when it means the same thing", func(t *testing.T) {
		written := "{\n  \"type\": \"external_account\"\n}"
		apiConfig := map[string]interface{}{"type": "external_account"}

		got := workloadIdentityFederationConfigState(apiConfig, types.StringValue(written))

		if got.ValueString() != written {
			t.Errorf("expected the written value to be kept, got %q", got.ValueString())
		}
	})

	t.Run("takes the value from the API when the state means something else", func(t *testing.T) {
		apiConfig := map[string]interface{}{"type": "external_account"}

		got := workloadIdentityFederationConfigState(apiConfig, types.StringValue(`{"type":"service_account"}`))

		if got.ValueString() != `{"type":"external_account"}` {
			t.Errorf("expected the value from the API, got %q", got.ValueString())
		}
	})

	// This is what happens on import: the state is empty.
	t.Run("takes the value from the API when the state is empty", func(t *testing.T) {
		apiConfig := map[string]interface{}{"type": "external_account"}

		got := workloadIdentityFederationConfigState(apiConfig, types.StringNull())

		if got.ValueString() != `{"type":"external_account"}` {
			t.Errorf("expected the value from the API, got %q", got.ValueString())
		}
	})
}
