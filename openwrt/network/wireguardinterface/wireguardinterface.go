package wireguardinterface

import (
	"context"
	"fmt"
	"regexp"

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
	addressesAttribute            = "addresses"
	addressesAttributeDescription = `IP addresses of the interface inside the tunnel, in CIDR notation (e.g. "10.64.0.2/32").`
	addressesUCIOption            = "addresses"

	bringUpOnBootAttribute            = "auto"
	bringUpOnBootAttributeDescription = `Specifies whether to bring up this interface on boot.`
	bringUpOnBootUCIOption            = "auto"

	disabledAttribute            = "disabled"
	disabledAttributeDescription = `Disables this interface.`
	disabledUCIOption            = "disabled"

	dnsAttribute            = "dns"
	dnsAttributeDescription = `DNS servers to use while this interface is up.`
	dnsUCIOption            = "dns"

	firewallMarkAttribute            = "fwmark"
	firewallMarkAttributeDescription = `Firewall mark for outgoing encrypted packets, in decimal or in hexadecimal starting with "0x".`
	firewallMarkUCIOption            = "fwmark"

	ip6PrefixAttribute            = "ip6prefix"
	ip6PrefixAttributeDescription = `IPv6 prefixes routed through the tunnel for distribution to downstream interfaces, in CIDR notation.`
	ip6PrefixUCIOption            = "ip6prefix"

	listenPortAttribute            = "listen_port"
	listenPortAttributeDescription = `UDP port to listen on. A random port is used if this is not set.`
	listenPortUCIOption            = "listen_port"

	metricAttribute            = "metric"
	metricAttributeDescription = `Route metric for this interface. Lower values are preferred.`
	metricUCIOption            = "metric"

	mtuAttribute            = "mtu"
	mtuAttributeDescription = `Override the default MTU on this interface.`
	mtuUCIOption            = "mtu"

	noHostRouteAttribute            = "nohostroute"
	noHostRouteAttributeDescription = `Do not create host routes to the endpoints of the peers.`
	noHostRouteUCIOption            = "nohostroute"

	privateKeyAttribute            = "private_key"
	privateKeyAttributeDescription = `Base64-encoded private key of this interface. It is stored in plain text in the Terraform state.`
	privateKeyUCIOption            = "private_key"

	tunnelLinkAttribute            = "tunlink"
	tunnelLinkAttributeDescription = `Name of the interface to use for the host routes to the endpoints of the peers (e.g. "wan").`
	tunnelLinkUCIOption            = "tunlink"

	// The section name is also the name of the network device,
	// which can have at most 15 characters.
	idAttributeDescription = "Name of the interface, used for both the UCI section and the network device. At most 15 letters, digits, and underscores. Changing it replaces the interface."
	idUCISection           = ".name"

	protocolUCIOption = "proto"
	protocolWireGuard = "wireguard"

	schemaDescription = "A WireGuard interface. The device needs the `luci-proto-wireguard` package (or at least `wireguard-tools`). Use `openwrt_network_wireguard_peer` to add peers."

	typeName  = "wireguard_interface"
	uciConfig = "network"
	uciType   = "interface"
)

var (
	addressesSchemaAttribute = lucirpcglue.ListStringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       addressesAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionListString(modelSetAddresses, addressesAttribute, addressesUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionListString(modelGetAddresses, addressesAttribute, addressesUCIOption),
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}

	bringUpOnBootSchemaAttribute = lucirpcglue.BoolSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       bringUpOnBootAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionBool(modelSetBringUpOnBoot, bringUpOnBootAttribute, bringUpOnBootUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionBool(modelGetBringUpOnBoot, bringUpOnBootAttribute, bringUpOnBootUCIOption),
	}

	disabledSchemaAttribute = lucirpcglue.BoolSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       disabledAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionBool(modelSetDisabled, disabledAttribute, disabledUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionBool(modelGetDisabled, disabledAttribute, disabledUCIOption),
	}

	dnsSchemaAttribute = lucirpcglue.ListStringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       dnsAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionListString(modelSetDNS, dnsAttribute, dnsUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionListString(modelGetDNS, dnsAttribute, dnsUCIOption),
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}

	firewallMarkSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       firewallMarkAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionString(modelSetFirewallMark, firewallMarkAttribute, firewallMarkUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionString(modelGetFirewallMark, firewallMarkAttribute, firewallMarkUCIOption),
		Validators: []validator.String{
			stringvalidator.RegexMatches(regexp.MustCompile(`^(0x[0-9A-Fa-f]{1,8}|[0-9]{1,10})$`), "must be a decimal number, or a hexadecimal number starting with 0x"),
		},
	}

	ip6PrefixSchemaAttribute = lucirpcglue.ListStringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       ip6PrefixAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionListString(modelSetIP6Prefix, ip6PrefixAttribute, ip6PrefixUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionListString(modelGetIP6Prefix, ip6PrefixAttribute, ip6PrefixUCIOption),
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}

	listenPortSchemaAttribute = lucirpcglue.Int64SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       listenPortAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionInt64(modelSetListenPort, listenPortAttribute, listenPortUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionInt64(modelGetListenPort, listenPortAttribute, listenPortUCIOption),
		Validators: []validator.Int64{
			int64validator.Between(1, 65535),
		},
	}

	metricSchemaAttribute = lucirpcglue.Int64SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       metricAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionInt64(modelSetMetric, metricAttribute, metricUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionInt64(modelGetMetric, metricAttribute, metricUCIOption),
		Validators: []validator.Int64{
			int64validator.AtLeast(0),
		},
	}

	mtuSchemaAttribute = lucirpcglue.Int64SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       mtuAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionInt64(modelSetMTU, mtuAttribute, mtuUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionInt64(modelGetMTU, mtuAttribute, mtuUCIOption),
		Validators: []validator.Int64{
			int64validator.Between(68, 8940),
		},
	}

	noHostRouteSchemaAttribute = lucirpcglue.BoolSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       noHostRouteAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionBool(modelSetNoHostRoute, noHostRouteAttribute, noHostRouteUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionBool(modelGetNoHostRoute, noHostRouteAttribute, noHostRouteUCIOption),
	}

	privateKeySchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       privateKeyAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionSensitiveString(modelSetPrivateKey, privateKeyAttribute, privateKeyUCIOption),
		ResourceExistence: lucirpcglue.Required,
		Sensitive:         true,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionSensitiveString(modelGetPrivateKey, privateKeyUCIOption),
		Validators: []validator.String{
			stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$`), "must be a base64-encoded WireGuard key (44 characters)"),
		},
	}

	tunnelLinkSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		Description:       tunnelLinkAttributeDescription,
		ReadResponse:      lucirpcglue.ReadResponseOptionString(modelSetTunnelLink, tunnelLinkAttribute, tunnelLinkUCIOption),
		ResourceExistence: lucirpcglue.Optional,
		UpsertRequest:     lucirpcglue.UpsertRequestOptionString(modelGetTunnelLink, tunnelLinkAttribute, tunnelLinkUCIOption),
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}

	idSchemaAttribute = lucirpcglue.StringSchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		DataSourceExistence: lucirpcglue.Required,
		Description:         idAttributeDescription,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
		ReadResponse:      readId,
		ResourceExistence: lucirpcglue.Required,
		UpsertRequest:     upsertProtocol,
		Validators: []validator.String{
			stringvalidator.RegexMatches(
				regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`),
				"must be 1 to 15 letters, digits, or underscores",
			),
		},
	}

	schemaAttributes = map[string]lucirpcglue.SchemaAttribute[model, lucirpc.Options, lucirpc.Options]{
		addressesAttribute:      addressesSchemaAttribute,
		bringUpOnBootAttribute:  bringUpOnBootSchemaAttribute,
		disabledAttribute:       disabledSchemaAttribute,
		dnsAttribute:            dnsSchemaAttribute,
		firewallMarkAttribute:   firewallMarkSchemaAttribute,
		ip6PrefixAttribute:      ip6PrefixSchemaAttribute,
		listenPortAttribute:     listenPortSchemaAttribute,
		metricAttribute:         metricSchemaAttribute,
		mtuAttribute:            mtuSchemaAttribute,
		noHostRouteAttribute:    noHostRouteSchemaAttribute,
		privateKeyAttribute:     privateKeySchemaAttribute,
		tunnelLinkAttribute:     tunnelLinkSchemaAttribute,
		lucirpcglue.IdAttribute: idSchemaAttribute,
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
		func(model) string { return uciType },
		nil,
	)
}

// readId reads the name of the section.
// It also ensures the section is a WireGuard interface,
// so importing the wrong interface (e.g. "lan") does not go unnoticed.
func readId(
	ctx context.Context,
	fullTypeName string,
	terraformType string,
	section lucirpc.Options,
	m model,
) (context.Context, model, diag.Diagnostics) {
	ctx, id, diagnostics := lucirpcglue.GetMetadataString(ctx, fullTypeName, terraformType, section, idUCISection)
	modelSetId(&m, id)
	protocol, err := section.GetString(protocolUCIOption)
	if err != nil || protocol != protocolWireGuard {
		diagnostics.AddError(
			fmt.Sprintf("%s.%s is not a WireGuard interface", uciConfig, id.ValueString()),
			fmt.Sprintf("Expected the protocol to be %q, got %q.", protocolWireGuard, protocol),
		)
	}

	return ctx, m, diagnostics
}

// upsertProtocol always sets the protocol,
// as there is no attribute for it.
func upsertProtocol(
	ctx context.Context,
	fullTypeName string,
	options lucirpc.Options,
	m model,
) (context.Context, lucirpc.Options, diag.Diagnostics) {
	options[protocolUCIOption] = lucirpc.String(protocolWireGuard)
	return ctx, options, diag.Diagnostics{}
}

type model struct {
	Addresses     types.List   `tfsdk:"addresses"`
	BringUpOnBoot types.Bool   `tfsdk:"auto"`
	Disabled      types.Bool   `tfsdk:"disabled"`
	DNS           types.List   `tfsdk:"dns"`
	FirewallMark  types.String `tfsdk:"fwmark"`
	IP6Prefix     types.List   `tfsdk:"ip6prefix"`
	ListenPort    types.Int64  `tfsdk:"listen_port"`
	Metric        types.Int64  `tfsdk:"metric"`
	MTU           types.Int64  `tfsdk:"mtu"`
	NoHostRoute   types.Bool   `tfsdk:"nohostroute"`
	PrivateKey    types.String `tfsdk:"private_key"`
	TunnelLink    types.String `tfsdk:"tunlink"`
	Id            types.String `tfsdk:"id"`
}

func modelGetAddresses(m model) types.List      { return m.Addresses }
func modelGetBringUpOnBoot(m model) types.Bool  { return m.BringUpOnBoot }
func modelGetDisabled(m model) types.Bool       { return m.Disabled }
func modelGetDNS(m model) types.List            { return m.DNS }
func modelGetFirewallMark(m model) types.String { return m.FirewallMark }
func modelGetIP6Prefix(m model) types.List      { return m.IP6Prefix }
func modelGetListenPort(m model) types.Int64    { return m.ListenPort }
func modelGetMetric(m model) types.Int64        { return m.Metric }
func modelGetMTU(m model) types.Int64           { return m.MTU }
func modelGetNoHostRoute(m model) types.Bool    { return m.NoHostRoute }
func modelGetPrivateKey(m model) types.String   { return m.PrivateKey }
func modelGetTunnelLink(m model) types.String   { return m.TunnelLink }
func modelGetId(m model) types.String           { return m.Id }

func modelSetAddresses(m *model, value types.List)      { m.Addresses = value }
func modelSetBringUpOnBoot(m *model, value types.Bool)  { m.BringUpOnBoot = value }
func modelSetDisabled(m *model, value types.Bool)       { m.Disabled = value }
func modelSetDNS(m *model, value types.List)            { m.DNS = value }
func modelSetFirewallMark(m *model, value types.String) { m.FirewallMark = value }
func modelSetIP6Prefix(m *model, value types.List)      { m.IP6Prefix = value }
func modelSetListenPort(m *model, value types.Int64)    { m.ListenPort = value }
func modelSetMetric(m *model, value types.Int64)        { m.Metric = value }
func modelSetMTU(m *model, value types.Int64)           { m.MTU = value }
func modelSetNoHostRoute(m *model, value types.Bool)    { m.NoHostRoute = value }
func modelSetPrivateKey(m *model, value types.String)   { m.PrivateKey = value }
func modelSetTunnelLink(m *model, value types.String)   { m.TunnelLink = value }
func modelSetId(m *model, value types.String)           { m.Id = value }
