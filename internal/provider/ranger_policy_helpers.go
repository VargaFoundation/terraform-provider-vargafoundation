package provider

import (
	"context"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// modelToRangerPolicy converts the Terraform model to a Ranger API policy struct.
func modelToRangerPolicy(ctx context.Context, model *RangerPolicyResourceModel, diags *diag.Diagnostics) *client.RangerPolicy {
	policy := &client.RangerPolicy{
		Name:           model.Name.ValueString(),
		Service:        model.Service.ValueString(),
		Description:    model.Description.ValueString(),
		IsEnabled:      model.IsEnabled.ValueBool(),
		IsAuditEnabled: model.IsAuditEnabled.ValueBool(),
	}

	// Convert resources
	policy.Resources = make(map[string]client.RangerPolicyResource)
	var resourcesMap map[string]resourceModel
	diags.Append(model.Resources.ElementsAs(ctx, &resourcesMap, false)...)
	if diags.HasError() {
		return nil
	}
	for key, res := range resourcesMap {
		var values []string
		diags.Append(res.Values.ElementsAs(ctx, &values, false)...)
		if diags.HasError() {
			return nil
		}
		policy.Resources[key] = client.RangerPolicyResource{
			Values:      values,
			IsExcludes:  res.IsExcludes.ValueBool(),
			IsRecursive: res.IsRecursive.ValueBool(),
		}
	}

	// Convert policy items
	var items []policyItemModel
	diags.Append(model.PolicyItems.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}
	for _, item := range items {
		pi := client.RangerPolicyItem{
			DelegateAdmin: item.DelegateAdmin.ValueBool(),
		}
		if !item.Users.IsNull() {
			diags.Append(item.Users.ElementsAs(ctx, &pi.Users, false)...)
		}
		if !item.Groups.IsNull() {
			diags.Append(item.Groups.ElementsAs(ctx, &pi.Groups, false)...)
		}

		var accesses []accessModel
		diags.Append(item.Accesses.ElementsAs(ctx, &accesses, false)...)
		for _, acc := range accesses {
			pi.Accesses = append(pi.Accesses, client.RangerPolicyAccess{
				Type:      acc.Type.ValueString(),
				IsAllowed: acc.IsAllowed.ValueBool(),
			})
		}
		policy.PolicyItems = append(policy.PolicyItems, pi)
	}

	return policy
}

type resourceModel struct {
	Values      types.List `tfsdk:"values"`
	IsExcludes  types.Bool `tfsdk:"is_excludes"`
	IsRecursive types.Bool `tfsdk:"is_recursive"`
}

type policyItemModel struct {
	Users         types.List `tfsdk:"users"`
	Groups        types.List `tfsdk:"groups"`
	Accesses      types.List `tfsdk:"accesses"`
	DelegateAdmin types.Bool `tfsdk:"delegate_admin"`
}

type accessModel struct {
	Type      types.String `tfsdk:"type"`
	IsAllowed types.Bool   `tfsdk:"is_allowed"`
}
