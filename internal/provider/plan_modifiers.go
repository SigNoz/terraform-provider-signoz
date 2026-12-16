package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

type configurableImportableResource interface {
	resource.ResourceWithConfigure
	resource.ResourceWithImportState
}

// serverAssigned attributes never change after create, so every resource keeps
// their prior value instead of planning them as unknown on each update.
var serverAssigned = []string{"id", "org_id"}

type planModifiers struct {
	// keepState lists further attributes, beyond serverAssigned, that only the
	// server sets and that an update never changes.
	keepState []string
	// requiresReplace lists string attributes the API refuses to update.
	requiresReplace []string
}

// planModifiedResource adds plan modifiers to a generated resource's schema
// without editing the generated code, so regeneration keeps them.
type planModifiedResource struct {
	configurableImportableResource
	mods planModifiers
}

func withPlanModifiers(newResource func() resource.Resource, mods planModifiers) func() resource.Resource {
	return func() resource.Resource {
		r := newResource()

		inner, ok := r.(configurableImportableResource)
		if !ok {
			return r
		}

		return &planModifiedResource{configurableImportableResource: inner, mods: mods}
	}
}

func (r *planModifiedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.configurableImportableResource.Schema(ctx, req, resp)

	attrs := resp.Schema.Attributes

	for _, name := range serverAssigned {
		if attr, ok := attrs[name]; ok && attr.IsComputed() && !attr.IsOptional() {
			attrs[name] = useStateForUnknown(attr)
		}
	}

	for _, name := range r.mods.keepState {
		attr, ok := attrs[name]
		if !ok || !attr.IsComputed() {
			resp.Diagnostics.AddError("Invalid plan modifier", "Attribute "+name+" is not a computed attribute of this resource.")
			continue
		}

		attrs[name] = useStateForUnknown(attr)
	}

	for _, name := range r.mods.requiresReplace {
		attr, ok := attrs[name].(schema.StringAttribute)
		if !ok {
			resp.Diagnostics.AddError("Invalid plan modifier", "Attribute "+name+" is not a string attribute of this resource.")
			continue
		}

		// An optional+computed attribute left out of the config plans as unknown,
		// which RequiresReplace treats as a change, so carry the prior value first.
		attr.PlanModifiers = append(attr.PlanModifiers, stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace())
		attrs[name] = attr
	}
}

func useStateForUnknown(attr schema.Attribute) schema.Attribute {
	switch a := attr.(type) {
	case schema.StringAttribute:
		a.PlanModifiers = append([]planmodifier.String{stringplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.BoolAttribute:
		a.PlanModifiers = append([]planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.Int64Attribute:
		a.PlanModifiers = append([]planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.Float64Attribute:
		a.PlanModifiers = append([]planmodifier.Float64{float64planmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.NumberAttribute:
		a.PlanModifiers = append([]planmodifier.Number{numberplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.ListAttribute:
		a.PlanModifiers = append([]planmodifier.List{listplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.SetAttribute:
		a.PlanModifiers = append([]planmodifier.Set{setplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.MapAttribute:
		a.PlanModifiers = append([]planmodifier.Map{mapplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.ObjectAttribute:
		a.PlanModifiers = append([]planmodifier.Object{objectplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.SingleNestedAttribute:
		a.PlanModifiers = append([]planmodifier.Object{objectplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.ListNestedAttribute:
		a.PlanModifiers = append([]planmodifier.List{listplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.SetNestedAttribute:
		a.PlanModifiers = append([]planmodifier.Set{setplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	case schema.MapNestedAttribute:
		a.PlanModifiers = append([]planmodifier.Map{mapplanmodifier.UseStateForUnknown()}, a.PlanModifiers...)
		return a
	}

	return attr
}
