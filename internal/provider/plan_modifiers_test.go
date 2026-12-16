package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func resourceSchemas(t *testing.T) map[string]resource.Resource {
	t.Helper()

	ctx := context.Background()
	out := map[string]resource.Resource{}

	for _, newResource := range (&signozProvider{}).Resources(ctx) {
		r := newResource()

		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "signoz"}, &meta)
		out[meta.TypeName] = r
	}

	return out
}

func schemaOf(t *testing.T, r resource.Resource) schema.Schema {
	t.Helper()

	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}

	return resp.Schema
}

func modifierDescriptions(attr schema.Attribute) []string {
	ctx := context.Background()

	var out []string

	switch a := attr.(type) {
	case schema.StringAttribute:
		for _, m := range a.PlanModifiers {
			out = append(out, m.Description(ctx))
		}
	case schema.BoolAttribute:
		for _, m := range a.PlanModifiers {
			out = append(out, m.Description(ctx))
		}
	}

	return out
}

func TestEveryResourceIsWrapped(t *testing.T) {
	for name, r := range resourceSchemas(t) {
		wrapped, ok := r.(*planModifiedResource)
		if !ok {
			t.Errorf("%s is not wrapped with plan modifiers", name)
			continue
		}

		// The wrapper only forwards Configure and ImportState; any other optional
		// interface on the generated resource would be hidden from the framework.
		inner := wrapped.configurableImportableResource
		for iface, implemented := range map[string]bool{
			"ModifyPlan":       implements[resource.ResourceWithModifyPlan](inner),
			"ValidateConfig":   implements[resource.ResourceWithValidateConfig](inner),
			"ConfigValidators": implements[resource.ResourceWithConfigValidators](inner),
			"UpgradeState":     implements[resource.ResourceWithUpgradeState](inner),
			"MoveState":        implements[resource.ResourceWithMoveState](inner),
			"Identity":         implements[resource.ResourceWithIdentity](inner),
		} {
			if implemented {
				t.Errorf("%s implements %s, which the plan-modifier wrapper does not forward", name, iface)
			}
		}
	}
}

func implements[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func TestServerAssignedAttributesKeepState(t *testing.T) {
	want := stringplanmodifier.UseStateForUnknown().Description(context.Background())

	for name, r := range resourceSchemas(t) {
		attrs := schemaOf(t, r).Attributes

		for _, attrName := range serverAssigned {
			attr, ok := attrs[attrName]
			if !ok || attr.IsOptional() {
				continue
			}

			descriptions := modifierDescriptions(attr)
			if len(descriptions) == 0 || descriptions[0] != want {
				t.Errorf("%s.%s has plan modifiers %q, want UseStateForUnknown first", name, attrName, descriptions)
			}
		}
	}
}

func TestDashboardModifiers(t *testing.T) {
	attrs := schemaOf(t, resourceSchemas(t)["signoz_dashboard"]).Attributes

	for _, name := range []string{"id", "org_id", "image", "locked"} {
		if len(modifierDescriptions(attrs[name])) == 0 {
			t.Errorf("signoz_dashboard.%s has no plan modifiers", name)
		}
	}

	nameAttr, ok := attrs["name"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("signoz_dashboard.name is %T, want schema.StringAttribute", attrs["name"])
	}

	cases := []struct {
		desc        string
		state       types.String
		config      types.String
		wantPlan    types.String
		wantReplace bool
	}{
		{"omitted from config keeps the prior name", types.StringValue("pipeline"), types.StringNull(), types.StringValue("pipeline"), false},
		{"unchanged name", types.StringValue("pipeline"), types.StringValue("pipeline"), types.StringValue("pipeline"), false},
		{"renamed", types.StringValue("pipeline"), types.StringValue("runs"), types.StringValue("runs"), true},
		{"created without a name", types.StringNull(), types.StringNull(), types.StringUnknown(), false},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got := planString(t, nameAttr.PlanModifiers, tc.state, tc.config)
			if !got.PlanValue.Equal(tc.wantPlan) {
				t.Errorf("plan = %s, want %s", got.PlanValue, tc.wantPlan)
			}

			if got.RequiresReplace != tc.wantReplace {
				t.Errorf("requires replace = %v, want %v", got.RequiresReplace, tc.wantReplace)
			}
		})
	}
}

// planString runs modifiers the way the framework does for a single-attribute
// resource: the plan starts as the config value, or unknown when the config is null.
func planString(t *testing.T, modifiers []planmodifier.String, state, config types.String) planmodifier.StringResponse {
	t.Helper()

	ctx := context.Background()
	objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"name": tftypes.String}}

	raw := func(v types.String) tftypes.Value {
		tv, err := v.ToTerraformValue(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return tftypes.NewValue(objType, map[string]tftypes.Value{"name": tv})
	}

	plan := config
	if config.IsNull() {
		plan = types.StringUnknown()
	}

	stateRaw := raw(state)
	if state.IsNull() {
		stateRaw = tftypes.NewValue(objType, nil)
	}

	resp := planmodifier.StringResponse{PlanValue: plan}

	for _, m := range modifiers {
		req := planmodifier.StringRequest{
			Path:        path.Root("name"),
			ConfigValue: config,
			PlanValue:   resp.PlanValue,
			StateValue:  state,
			Config:      tfsdk.Config{Raw: raw(config)},
			Plan:        tfsdk.Plan{Raw: raw(resp.PlanValue)},
			State:       tfsdk.State{Raw: stateRaw},
		}

		m.PlanModifyString(ctx, req, &resp)
	}

	return resp
}
