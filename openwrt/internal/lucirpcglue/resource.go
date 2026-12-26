package lucirpcglue

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"

	"github.com/ORFops/terraform-provider-openwrt/lucirpc"
	"github.com/ORFops/terraform-provider-openwrt/openwrt/internal/logger"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ frameworkresource.Resource                = &resource[any]{}
	_ frameworkresource.ResourceWithConfigure   = &resource[any]{}
	_ frameworkresource.ResourceWithImportState = &resource[any]{}
)

func NewResource[Model any](
	getId func(Model) types.String,
	schemaAttributes map[string]SchemaAttribute[Model, lucirpc.Options, lucirpc.Options],
	schemaDescription string,
	uciConfig string,
	uciType string,
) frameworkresource.Resource {
	return NewResourceWithTypeName(
		getId,
		schemaAttributes,
		schemaDescription,
		uciConfig,
		uciType,
		func(Model) string { return uciType },
		nil,
	)
}

// NewResourceWithTypeName is like [NewResource],
// but for resources where the Terraform type is not named after the UCI type.
//
// The UCI type is computed from the model,
// as some UCI types include the name of another section (e.g. `wireguard_wg0`).
//
// If afterChange is not nil,
// it is called after the section has been created, updated, or deleted.
func NewResourceWithTypeName[Model any](
	getId func(Model) types.String,
	schemaAttributes map[string]SchemaAttribute[Model, lucirpc.Options, lucirpc.Options],
	schemaDescription string,
	uciConfig string,
	typeName string,
	getUCIType func(Model) string,
	afterChange func(context.Context, lucirpc.Client, Model) diag.Diagnostics,
) frameworkresource.Resource {
	return &resource[Model]{
		afterChange:       afterChange,
		getId:             getId,
		getUCIType:        getUCIType,
		schemaAttributes:  schemaAttributes,
		schemaDescription: schemaDescription,
		terraformType:     ResourceTerraformType,
		typeName:          typeName,
		uciConfig:         uciConfig,
	}
}

type resource[Model any] struct {
	afterChange       func(context.Context, lucirpc.Client, Model) diag.Diagnostics
	client            lucirpc.Client
	fullTypeName      string
	getId             func(Model) types.String
	getUCIType        func(Model) string
	schemaAttributes  map[string]SchemaAttribute[Model, lucirpc.Options, lucirpc.Options]
	schemaDescription string
	terraformType     string
	typeName          string
	uciConfig         string
}

// Configure adds the provider configured client to the resource.
func (d *resource[Model]) Configure(
	ctx context.Context,
	req frameworkresource.ConfigureRequest,
	res *frameworkresource.ConfigureResponse,
) {
	tflog.Info(ctx, fmt.Sprintf("Configuring %s.%s resource", d.uciConfig, d.typeName))
	if req.ProviderData == nil {
		tflog.Debug(ctx, "No provider data")
		return
	}

	providerData, diagnostics := ParseProviderData(ConfigureRequest(req))
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	d.client = providerData.Client
	d.fullTypeName = d.getFullTypeName(providerData.TypeName)
}

// Create constructs a new resource and sets the initial Terraform state.
func (d *resource[Model]) Create(
	ctx context.Context,
	req frameworkresource.CreateRequest,
	res *frameworkresource.CreateResponse,
) {
	tflog.Info(ctx, fmt.Sprintf("Creating %s resource", d.fullTypeName))

	tflog.Debug(ctx, "Retrieving values from plan")
	var model Model
	diagnostics := req.Plan.Get(ctx, &model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	ctx, options, diagnostics := GenerateUpsertBody(
		ctx,
		d.fullTypeName,
		model,
		d.schemaAttributes,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	var id string
	// if the model does not have an Id set, then auto generate one
	// otherwise, use the one defined
	// this id is used to identify the section in lucirpc and does not need to be set explicitly
	if d.getId(model).IsNull() || len(d.getId(model).ValueString()) == 0 {
		i := rand.Int()
		id = fmt.Sprintf("tfcfg%d", i)
	} else {
		id = d.getId(model).ValueString()
	}
	ctx = tflog.SetField(ctx, "section", fmt.Sprintf("%s.%s", d.uciConfig, id))
	diagnostics = CreateSection(
		ctx,
		d.client,
		d.uciConfig,
		d.getUCIType(model),
		id,
		options,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading updated section")
	ctx, model, diagnostics = ReadModel(
		ctx,
		d.fullTypeName,
		d.terraformType,
		d.client,
		d.schemaAttributes,
		d.uciConfig,
		id,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating state with values")
	diagnostics = res.State.Set(ctx, model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	res.Diagnostics.Append(d.runAfterChange(ctx, model)...)
}

// Delete removes the actual resource and remove the Terraform state on success.
func (d *resource[Model]) Delete(
	ctx context.Context,
	req frameworkresource.DeleteRequest,
	res *frameworkresource.DeleteResponse,
) {
	tflog.Info(ctx, fmt.Sprintf("Deleting %s resource", d.fullTypeName))

	tflog.Debug(ctx, "Getting the current state")
	var model Model
	diagnostics := req.State.Get(ctx, &model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	ctx = logger.SetFieldString(ctx, d.fullTypeName, d.terraformType, IdAttribute, d.getId(model))
	id := d.getId(model).ValueString()
	ctx = tflog.SetField(ctx, "section", fmt.Sprintf("%s.%s", d.uciConfig, id))
	tflog.Debug(ctx, "Deleting existing section")
	diagnostics = DeleteSection(
		ctx,
		d.client,
		d.uciConfig,
		id,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	res.Diagnostics.Append(d.runAfterChange(ctx, model)...)
}

// ImportState brings an existing resource into Terraform state.
func (d *resource[Model]) ImportState(
	ctx context.Context,
	req frameworkresource.ImportStateRequest,
	res *frameworkresource.ImportStateResponse,
) {
	tflog.Debug(ctx, "Retrieving import id and saving to id attribute")
	frameworkresource.ImportStatePassthroughID(ctx, path.Root(IdAttribute), req, res)
}

// Metadata sets the resource type name.
func (d *resource[Model]) Metadata(
	ctx context.Context,
	req frameworkresource.MetadataRequest,
	res *frameworkresource.MetadataResponse,
) {
	res.TypeName = d.getFullTypeName(req.ProviderTypeName)
}

// Read refreshes the Terraform state with the latest data.
func (d *resource[Model]) Read(
	ctx context.Context,
	req frameworkresource.ReadRequest,
	res *frameworkresource.ReadResponse,
) {
	tflog.Info(ctx, fmt.Sprintf("Reading %s resource", d.fullTypeName))

	tflog.Debug(ctx, "Getting the current state")
	var model Model
	diagnostics := req.State.Get(ctx, &model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	id := d.getId(model).ValueString()
	ctx = tflog.SetField(ctx, "section", fmt.Sprintf("%s.%s", d.uciConfig, id))

	// Check whether the section still exists before reading it into the model.
	// If it has been deleted outside of Terraform (e.g. auto-generated UCI
	// section names changed after another section was removed), remove it from
	// state so Terraform plans to recreate it rather than returning an error.
	_, err := d.client.GetSection(ctx, d.uciConfig, id)
	if err != nil {
		if errors.Is(err, lucirpc.ErrSectionNotFound) {
			tflog.Warn(ctx, fmt.Sprintf("Section %s.%s no longer exists; removing from state", d.uciConfig, id))
			res.State.RemoveResource(ctx)
			return
		}
		res.Diagnostics.AddError(
			fmt.Sprintf("problem reading %s resource", d.fullTypeName),
			err.Error(),
		)
		return
	}

	ctx, model, diagnostics = ReadModel(
		ctx,
		d.fullTypeName,
		d.terraformType,
		d.client,
		d.schemaAttributes,
		d.uciConfig,
		id,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Setting the %s resource state", d.fullTypeName))
	diagnostics = res.State.Set(ctx, model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}
}

// Schema defines the schema for the resource.
func (d *resource[Model]) Schema(
	ctx context.Context,
	req frameworkresource.SchemaRequest,
	res *frameworkresource.SchemaResponse,
) {
	attributes := map[string]schema.Attribute{}
	for k, v := range d.schemaAttributes {
		attributes[k] = v.ToResource()
	}

	res.Schema = schema.Schema{
		Attributes:  attributes,
		Description: d.schemaDescription,
	}
}

// Update modifies part of the resource and sets the Terraform state on success.
func (d *resource[Model]) Update(
	ctx context.Context,
	req frameworkresource.UpdateRequest,
	res *frameworkresource.UpdateResponse,
) {
	tflog.Info(ctx, fmt.Sprintf("Updating %s resource", d.fullTypeName))

	tflog.Debug(ctx, "Retrieving values from plan")
	var model Model
	diagnostics := req.Plan.Get(ctx, &model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	ctx, options, diagnostics := GenerateUpsertBody(
		ctx,
		d.fullTypeName,
		model,
		d.schemaAttributes,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	id := d.getId(model).ValueString()
	ctx = tflog.SetField(ctx, "section", fmt.Sprintf("%s.%s", d.uciConfig, id))
	diagnostics = d.deleteRemovedOptions(ctx, req, id, options)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	diagnostics = UpdateSection(
		ctx,
		d.client,
		d.uciConfig,
		id,
		options,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading updated section")
	ctx, model, diagnostics = ReadModel(
		ctx,
		d.fullTypeName,
		d.terraformType,
		d.client,
		d.schemaAttributes,
		d.uciConfig,
		id,
	)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating state with values")
	diagnostics = res.State.Set(ctx, model)
	res.Diagnostics.Append(diagnostics...)
	if res.Diagnostics.HasError() {
		return
	}

	res.Diagnostics.Append(d.runAfterChange(ctx, model)...)
}

func (d resource[Model]) getFullTypeName(
	providerTypeName string,
) string {
	uciConfig := strings.ReplaceAll(d.uciConfig, "-", "_")
	typeName := strings.ReplaceAll(d.typeName, "-", "_")
	return fmt.Sprintf("%s_%s_%s", providerTypeName, uciConfig, typeName)
}

// deleteRemovedOptions stages the removal of every option that is in the state but not in the plan.
// Updating a section only sets options,
// so without this an attribute removed from the configuration would stay on the device.
func (d *resource[Model]) deleteRemovedOptions(
	ctx context.Context,
	req frameworkresource.UpdateRequest,
	id string,
	planned lucirpc.Options,
) diag.Diagnostics {
	allDiagnostics := diag.Diagnostics{}
	var state Model
	diagnostics := req.State.Get(ctx, &state)
	allDiagnostics.Append(diagnostics...)
	if allDiagnostics.HasError() {
		return allDiagnostics
	}

	_, current, diagnostics := GenerateUpsertBody(
		ctx,
		d.fullTypeName,
		state,
		d.schemaAttributes,
	)
	allDiagnostics.Append(diagnostics...)
	if allDiagnostics.HasError() {
		return allDiagnostics
	}

	for option := range current {
		if _, ok := planned[option]; ok {
			continue
		}

		tflog.Debug(ctx, fmt.Sprintf("Deleting option %q", option))
		err := d.client.DeleteOption(ctx, d.uciConfig, id, option)
		if err != nil {
			allDiagnostics.AddError(
				fmt.Sprintf("problem removing option %q from %s.%s section", option, d.uciConfig, id),
				err.Error(),
			)
		}
	}

	return allDiagnostics
}

func (d *resource[Model]) runAfterChange(
	ctx context.Context,
	model Model,
) diag.Diagnostics {
	if d.afterChange == nil {
		return diag.Diagnostics{}
	}

	return d.afterChange(ctx, d.client, model)
}
