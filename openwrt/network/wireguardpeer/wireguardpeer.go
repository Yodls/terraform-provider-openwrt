package wireguardpeer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/ORFops/terraform-provider-openwrt/lucirpc"
	"github.com/ORFops/terraform-provider-openwrt/openwrt/internal/lucirpcglue"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	allowedIPsAttribute            = "allowed_ips"
	allowedIPsAttributeDescription = `IP addresses and prefixes this peer can use inside the tunnel, in CIDR notation. Use "0.0.0.0/0" and "::/0" for all traffic.`
	allowedIPsUCIOption            = "allowed_ips"

	descriptionAttribute            = "description"
	descriptionAttributeDescription = `Description of the peer.`
	descriptionUCIOption            = "description"

	disabledAttribute            = "disabled"
	disabledAttributeDescription = `Disables this peer.`
	disabledUCIOption            = "disabled"

	endpointHostAttribute            = "endpoint_host"
	endpointHostAttributeDescription = `IP address or hostname of the peer.`
	endpointHostUCIOption            = "endpoint_host"

	endpointPortAttribute            = "endpoint_port"
	endpointPortAttributeDescription = `UDP port of the peer. OpenWrt uses 51820 if this is not set.`
	endpointPortUCIOption            = "endpoint_port"

	persistentKeepaliveAttribute            = "persistent_keepalive"
	persistentKeepaliveAttributeDescription = `Seconds between keepalive messages. 0 disables them.`
	persistentKeepaliveUCIOption            = "persistent_keepalive"

	presharedKeyAttribute            = "preshared_key"
	presharedKeyAttributeDescription = `Base64-encoded preshared key. It is stored in plain text in the Terraform state.`
	presharedKeyUCIOption            = "preshared_key"

	publicKeyAttribute            = "public_key"
	publicKeyAttributeDescription = `Base64-encoded public key of the peer.`
	publicKeyUCIOption            = "public_key"

	routeAllowedIPsAttribute            = "route_allowed_ips"
	routeAllowedIPsAttributeDescription = `Create routes through the tunnel for the allowed IPs of this peer.`
	routeAllowedIPsUCIOption            = "route_allowed_ips"

	interfaceAttribute            = "interface"
	interfaceAttributeDescription = "Name (`id`) of the WireGuard interface this peer belongs to. Changing it replaces the peer."

	schemaDescription = "A peer of a WireGuard interface."

	typeName      = "wireguard_peer"
	typeUCIOption = ".type"
	uciConfig     = "network"

	// The UCI type of a peer includes the name of its interface.
	// E.g. the peers of `wg0` have the type `wireguard_wg0`.
	uciTypePrefix = "wireguard_"
)

var (
	allowedIPsSchemaAttribute = lucirpcglue.ListStringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       allowedIPsAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionListString(modelSetAllowedIPs, allowedIPsAttribute, allowedIPsUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionListString(modelGetAllowedIPs, allowedIPsAttribute, allowedIPsUCIOption),
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}

	descriptionSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       descriptionAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionString(modelSetDescription, descriptionAttribute, descriptionUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionString(modelGetDescription, descriptionAttribute, descriptionUCIOption),
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}

	disabledSchemaAttribute = lucirpcglue.BoolSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       disabledAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionBool(modelSetDisabled, disabledAttribute, disabledUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionBool(modelGetDisabled, disabledAttribute, disabledUCIOption),
	}

	endpointHostSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       endpointHostAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionString(modelSetEndpointHost, endpointHostAttribute, endpointHostUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionString(modelGetEndpointHost, endpointHostAttribute, endpointHostUCIOption),
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}

	endpointPortSchemaAttribute = lucirpcglue.Int64SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       endpointPortAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionInt64(modelSetEndpointPort, endpointPortAttribute, endpointPortUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionInt64(modelGetEndpointPort, endpointPortAttribute, endpointPortUCIOption),
		Validators: []validator.Int64{
			int64validator.Between(1, 65535),
		},
	}

	persistentKeepaliveSchemaAttribute = lucirpcglue.Int64SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       persistentKeepaliveAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionInt64(modelSetPersistentKeepalive, persistentKeepaliveAttribute, persistentKeepaliveUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionInt64(modelGetPersistentKeepalive, persistentKeepaliveAttribute, persistentKeepaliveUCIOption),
		Validators: []validator.Int64{
			int64validator.Between(0, 65535),
		},
	}

	presharedKeySchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       presharedKeyAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionSensitiveString(modelSetPresharedKey, presharedKeyAttribute, presharedKeyUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		Sensitive:         true,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionSensitiveString(modelGetPresharedKey, presharedKeyUCIOption),
		Validators: []validator.String{
			stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$`), "must be a base64-encoded WireGuard key (44 characters)"),
		},
	}

	publicKeySchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       publicKeyAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionString(modelSetPublicKey, publicKeyAttribute, publicKeyUCIOption),
		ResourceExistence: lucirpcglue.Required,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionString(modelGetPublicKey, publicKeyAttribute, publicKeyUCIOption),
		Validators: []validator.String{
			stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$`), "must be a base64-encoded WireGuard key (44 characters)"),
		},
	}

	routeAllowedIPsSchemaAttribute = lucirpcglue.BoolSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       routeAllowedIPsAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionBool(modelSetRouteAllowedIPs, routeAllowedIPsAttribute, routeAllowedIPsUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionBool(modelGetRouteAllowedIPs, routeAllowedIPsAttribute, routeAllowedIPsUCIOption),
	}

	interfaceSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description: interfaceAttributeDescription,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
		ReadResponse:      readInterface,
		ResourceExistence: lucirpcglue.Required,
		Validators: []validator.String{
			stringvalidator.RegexMatches(
				regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`),
				"must be 1 to 15 letters, digits, or underscores",
			),
		},
	}

	schemaAttributes = map[string]lucirpcglue.SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		allowedIPsAttribute:          allowedIPsSchemaAttribute,
		descriptionAttribute:         descriptionSchemaAttribute,
		disabledAttribute:            disabledSchemaAttribute,
		endpointHostAttribute:        endpointHostSchemaAttribute,
		endpointPortAttribute:        endpointPortSchemaAttribute,
		persistentKeepaliveAttribute: persistentKeepaliveSchemaAttribute,
		presharedKeyAttribute:        presharedKeySchemaAttribute,
		publicKeyAttribute:           publicKeySchemaAttribute,
		routeAllowedIPsAttribute:     routeAllowedIPsSchemaAttribute,
		interfaceAttribute:           interfaceSchemaAttribute,
		lucirpcglue.IdAttribute:      lucirpcglue.IdSchemaAttribute(modelGetId, modelSetId),
	}
)

func NewDataSource() datasource.DataSource {
	return lucirpcglue.NewDataSourceWithTypeName(
		modelGetId,
		schemaAttributes,
		schemaDescription,
		uciConfig,
		typeName,
	)
}

func NewResource() resource.Resource {
	return lucirpcglue.NewResourceWithTypeName(
		modelGetId,
		schemaAttributes,
		schemaDescription,
		uciConfig,
		typeName,
		uciType,
		renewInterface,
	)
}

// readInterface reads the name of the interface from the type of the section.
func readInterface(
	ctx context.Context,
	fullTypeName string,
	terraformType string,
	section lucirpc.Options,
	m model,
) (context.Context, model, diag.Diagnostics) {
	ctx, sectionType, diagnostics := lucirpcglue.GetMetadataString(ctx, fullTypeName, terraformType, section, typeUCIOption)
	if diagnostics.HasError() {
		return ctx, m, diagnostics
	}

	name := strings.TrimPrefix(sectionType.ValueString(), uciTypePrefix)
	if name == sectionType.ValueString() {
		diagnostics.AddError(
			"section is not a WireGuard peer",
			fmt.Sprintf("Expected the type of the section to start with %q, got %q.", uciTypePrefix, name),
		)
		return ctx, m, diagnostics
	}

	modelSetInterface(&m, types.StringValue(name))
	return ctx, m, diagnostics
}

// renewInterface makes a change to a peer take effect.
// OpenWrt only watches the section of the interface itself, not the ones of its peers.
//
// The change has already been saved at this point,
// and is picked up the next time the interface is brought up.
// So, a problem is only worth a warning.
func renewInterface(
	ctx context.Context,
	client lucirpc.Client,
	m model,
) diag.Diagnostics {
	diagnostics := diag.Diagnostics{}
	name := modelGetInterface(m).ValueString()
	err := client.RenewInterface(ctx, name)
	if err != nil {
		diagnostics.AddWarning(
			fmt.Sprintf("WireGuard peer saved, but interface %q could not be renewed", name),
			fmt.Sprintf("Restart the interface for the change to take effect, e.g. with `ifup %s`. The problem was: %s", name, err),
		)
	}

	return diagnostics
}

func uciType(m model) string {
	return uciTypePrefix + modelGetInterface(m).ValueString()
}

type model struct {
	AllowedIPs          types.List   `tfsdk:"allowed_ips"`
	Description         types.String `tfsdk:"description"`
	Disabled            types.Bool   `tfsdk:"disabled"`
	EndpointHost        types.String `tfsdk:"endpoint_host"`
	EndpointPort        types.Int64  `tfsdk:"endpoint_port"`
	PersistentKeepalive types.Int64  `tfsdk:"persistent_keepalive"`
	PresharedKey        types.String `tfsdk:"preshared_key"`
	PublicKey           types.String `tfsdk:"public_key"`
	RouteAllowedIPs     types.Bool   `tfsdk:"route_allowed_ips"`
	Id                  types.String `tfsdk:"id"`
	Interface           types.String `tfsdk:"interface"`
}

func modelGetAllowedIPs(m model) types.List           { return m.AllowedIPs }
func modelGetDescription(m model) types.String        { return m.Description }
func modelGetDisabled(m model) types.Bool             { return m.Disabled }
func modelGetEndpointHost(m model) types.String       { return m.EndpointHost }
func modelGetEndpointPort(m model) types.Int64        { return m.EndpointPort }
func modelGetPersistentKeepalive(m model) types.Int64 { return m.PersistentKeepalive }
func modelGetPresharedKey(m model) types.String       { return m.PresharedKey }
func modelGetPublicKey(m model) types.String          { return m.PublicKey }
func modelGetRouteAllowedIPs(m model) types.Bool      { return m.RouteAllowedIPs }
func modelGetId(m model) types.String                 { return m.Id }
func modelGetInterface(m model) types.String          { return m.Interface }

func modelSetAllowedIPs(m *model, value types.List)           { m.AllowedIPs = value }
func modelSetDescription(m *model, value types.String)        { m.Description = value }
func modelSetDisabled(m *model, value types.Bool)             { m.Disabled = value }
func modelSetEndpointHost(m *model, value types.String)       { m.EndpointHost = value }
func modelSetEndpointPort(m *model, value types.Int64)        { m.EndpointPort = value }
func modelSetPersistentKeepalive(m *model, value types.Int64) { m.PersistentKeepalive = value }
func modelSetPresharedKey(m *model, value types.String)       { m.PresharedKey = value }
func modelSetPublicKey(m *model, value types.String)          { m.PublicKey = value }
func modelSetRouteAllowedIPs(m *model, value types.Bool)      { m.RouteAllowedIPs = value }
func modelSetId(m *model, value types.String)                 { m.Id = value }
func modelSetInterface(m *model, value types.String)          { m.Interface = value }
