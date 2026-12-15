package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validateConfig(t *testing.T, r resource.ResourceWithValidateConfig, model any) resource.ValidateConfigResponse {
	ctx := context.Background()

	schemaResp := resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	// tfsdk.Config has no setter, so build the raw value through a plan.
	plan := tfsdk.Plan{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	require.False(t, plan.Set(ctx, model).HasError())

	resp := resource.ValidateConfigResponse{}
	r.ValidateConfig(ctx, resource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw},
	}, &resp)
	return resp
}

func userModel(globalPermissions types.Set) *userResourceModel {
	return &userResourceModel{
		ID:                  types.StringNull(),
		Name:                types.StringNull(),
		Email:               types.StringValue("user@example.com"),
		GlobalPermissions:   globalPermissions,
		ExpandedPermissions: types.SetNull(types.StringType),
	}
}

func appIAMModel(permissions types.Set) *appIAMResourceModel {
	return &appIAMResourceModel{
		UserID:              types.StringValue("user@example.com"),
		AppID:               types.StringValue("com.example.app"),
		Permissions:         permissions,
		ExpandedPermissions: types.SetNull(types.StringType),
		PackageName:         types.StringNull(),
	}
}

func TestUserValidateConfigAllowsUnknownPermissions(t *testing.T) {
	resp := validateConfig(t, &UserResource{}, userModel(types.SetUnknown(types.StringType)))

	assert.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
}

func TestUserValidateConfigRejectsEmptyPermissions(t *testing.T) {
	resp := validateConfig(t, &UserResource{}, userModel(types.SetValueMust(types.StringType, []attr.Value{})))

	assert.True(t, resp.Diagnostics.HasError())
}

func TestAppIAMValidateConfigAllowsUnknownPermissions(t *testing.T) {
	resp := validateConfig(t, &AppIAMResource{}, appIAMModel(types.SetUnknown(types.StringType)))

	assert.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
}

func TestAppIAMValidateConfigRejectsEmptyPermissions(t *testing.T) {
	resp := validateConfig(t, &AppIAMResource{}, appIAMModel(types.SetValueMust(types.StringType, []attr.Value{})))

	assert.True(t, resp.Diagnostics.HasError())
}
