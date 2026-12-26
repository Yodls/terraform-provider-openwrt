// Package rootpassword manages the password of the root user.
//
// The password is not part of UCI,
// so this does not use the generic resource in [lucirpcglue].
package rootpassword

import (
	"context"

	"github.com/ORFops/terraform-provider-openwrt/lucirpc"
	"github.com/ORFops/terraform-provider-openwrt/openwrt/internal/lucirpcglue"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	idAttribute            = "id"
	idAttributeDescription = "Name of the user. This is always \"root\"."

	passwordAttribute            = "password"
	passwordAttributeDescription = "Password for the root user. It is stored in plain text in the Terraform state."

	schemaDescription = "The password of the root user, which is used for both LuCI and SSH. A new device accepts any password until one is set, so the provider can already be configured with the password this resource is going to set. To change the password later, the provider has to be configured with the old password until the change is applied. Destroying this resource does not change the password."

	typeName = "system_root_password"
	username = "root"
)

var (
	_ resource.Resource              = &rootPassword{}
	_ resource.ResourceWithConfigure = &rootPassword{}
	_ validator.String               = passwordValidator{}
)

func NewResource() resource.Resource {
	return &rootPassword{}
}

type model struct {
	Id       types.String `tfsdk:"id"`
	Password types.String `tfsdk:"password"`
}

type rootPassword struct {
	client lucirpc.Client
}

// Configure adds the provider configured client to the resource.
func (r *rootPassword) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	res *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		tflog.Debug(ctx, "No provider data")
		return
	}

	providerData, diagnostics := lucirpcglue.ParseProviderData(lucirpcglue.ConfigureRequest(req))
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	r.client = providerData.Client
}

// Create sets the password and the initial Terraform state.
func (r *rootPassword) Create(
	ctx context.Context,
	req resource.CreateRequest,
	res *resource.CreateResponse,
) {
	var plan model
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}

	err := r.client.SetPassword(ctx, username, plan.Password.ValueString())
	if err != nil {
		res.Diagnostics.AddError("problem setting the root password", err.Error())
		return
	}

	plan.Id = types.StringValue(username)
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

// Delete only removes the Terraform state.
// Removing the password would let anyone log in.
func (r *rootPassword) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	res *resource.DeleteResponse,
) {
	res.Diagnostics.AddWarning(
		"The root password was not changed",
		"Terraform no longer manages the root password, but the device still uses it.",
	)
}

// Metadata sets the resource type name.
func (r *rootPassword) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	res *resource.MetadataResponse,
) {
	res.TypeName = req.ProviderTypeName + "_" + typeName
}

// Read makes sure the device still has the password.
// If it does not (e.g. because the device has been reset),
// it is removed from the state so Terraform plans to set it again.
func (r *rootPassword) Read(
	ctx context.Context,
	req resource.ReadRequest,
	res *resource.ReadResponse,
) {
	var state model
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}

	matches, err := r.client.CheckPassword(ctx, username, state.Password.ValueString())
	if err != nil {
		res.Diagnostics.AddError("problem checking the root password", err.Error())
		return
	}

	if !matches {
		tflog.Warn(ctx, "The device has a different root password, or none; removing from state")
		res.State.RemoveResource(ctx)
	}
}

// Schema defines the schema for the resource.
func (r *rootPassword) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	res *resource.SchemaResponse,
) {
	res.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			idAttribute: schema.StringAttribute{
				Computed:    true,
				Description: idAttributeDescription,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			passwordAttribute: schema.StringAttribute{
				Description: passwordAttributeDescription,
				Required:    true,
				Sensitive:   true,
				Validators: []validator.String{
					passwordValidator{},
				},
			},
		},
		Description: schemaDescription,
	}
}

// Update changes the password and sets the Terraform state on success.
func (r *rootPassword) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	res *resource.UpdateResponse,
) {
	var plan model
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}

	err := r.client.SetPassword(ctx, username, plan.Password.ValueString())
	if err != nil {
		res.Diagnostics.AddError("problem changing the root password", err.Error())
		return
	}

	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

// passwordValidator rejects passwords LuCI cannot set.
// The error must not include the password.
type passwordValidator struct{}

func (v passwordValidator) Description(context.Context) string {
	return "password must not be empty or contain control characters"
}

func (v passwordValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v passwordValidator) ValidateString(
	ctx context.Context,
	req validator.StringRequest,
	res *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	err := lucirpc.ValidatePassword(req.ConfigValue.ValueString())
	if err != nil {
		res.Diagnostics.AddAttributeError(req.Path, "Invalid password", err.Error())
	}
}
