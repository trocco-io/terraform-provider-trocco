package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"terraform-provider-trocco/internal/client"
)

// planWithCreatedBy builds a plan of the connection resource whose attributes are all null except created_by.
func planWithCreatedBy(t *testing.T, createdBy func(tftypes.Type) tftypes.Value) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()

	schemaResp := &resource.SchemaResponse{}
	NewConnectionResource().Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}

	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not an object")
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["created_by"] = createdBy(objectType.AttributeTypes["created_by"])

	return tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func TestConnectionResourceReadsPlanWithUnknownCreatedBy(t *testing.T) {
	// On create, created_by is computed-only and therefore unknown in the plan.
	plan := planWithCreatedBy(t, func(attrType tftypes.Type) tftypes.Value {
		return tftypes.NewValue(attrType, tftypes.UnknownValue)
	})

	var model connectionResourceModel
	if diags := plan.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading the plan failed: %v", diags)
	}
	if !model.CreatedBy.IsUnknown() {
		t.Errorf("created_by should be unknown, got %v", model.CreatedBy)
	}
}

func TestNewConnectionCreatedByModel(t *testing.T) {
	t.Run("returns null when the creator is nil", func(t *testing.T) {
		if got := newConnectionCreatedByModel(nil); !got.IsNull() {
			t.Errorf("want null, got %v", got)
		}
	})

	t.Run("returns the id and email of the creator", func(t *testing.T) {
		got := newConnectionCreatedByModel(&client.ConnectionCreatedBy{ID: 1, Email: "user@example.com"})

		want := types.ObjectValueMust(connectionCreatedByAttrTypes, map[string]attr.Value{
			"id":    types.Int64Value(1),
			"email": types.StringValue("user@example.com"),
		})
		if !got.Equal(want) {
			t.Errorf("want %v, got %v", want, got)
		}
	})
}
