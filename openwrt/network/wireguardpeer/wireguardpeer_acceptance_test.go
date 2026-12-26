//go:build acceptance.test

package wireguardpeer_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/ORFops/terraform-provider-openwrt/internal/acceptancetest"
	"github.com/ORFops/terraform-provider-openwrt/lucirpc"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"gotest.tools/v3/assert"
)

const (
	// These are not used anywhere. They only have the correct format.
	presharedKey = "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI="
	privateKey   = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	publicKey    = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
)

func TestDataSourceAcceptance(t *testing.T) {
	ctx := context.Background()
	openWrtServer := acceptancetest.RunOpenWrtServer(ctx, *dockerPool, t)
	client := openWrtServer.LuCIRPCClient(ctx, t)
	ok, err := client.CreateSection(ctx, "network", "wireguard_wgtest", "testing", lucirpc.Options{
		"allowed_ips": lucirpc.ListString([]string{"0.0.0.0/0"}),
		"public_key":  lucirpc.String(publicKey),
	})
	assert.NilError(t, err)
	assert.Check(t, ok)

	acceptancetest.TerraformSteps(
		t,
		resource.TestStep{
			Config: fmt.Sprintf(`
%s

data "openwrt_network_wireguard_peer" "testing" {
	id = "testing"
}
`,
				openWrtServer.ProviderBlock(),
			),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_peer.testing", "allowed_ips.0", "0.0.0.0/0"),
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_peer.testing", "interface", "wgtest"),
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_peer.testing", "public_key", publicKey),
			),
		},
	)
}

func TestResourceAcceptance(t *testing.T) {
	ctx := context.Background()
	openWrtServer := acceptancetest.RunOpenWrtServer(ctx, *dockerPool, t)
	client := openWrtServer.LuCIRPCClient(ctx, t)
	name := "openwrt_network_wireguard_peer.testing"

	config := func(interfaceName string, peer string) string {
		return fmt.Sprintf(`
%s

resource "openwrt_network_wireguard_interface" "testing" {
	id          = %q
	private_key = %q
}

resource "openwrt_network_wireguard_peer" "testing" {
	id         = "testing"
	interface  = openwrt_network_wireguard_interface.testing.id
	public_key = %q
	%s
}
`,
			openWrtServer.ProviderBlock(),
			interfaceName,
			privateKey,
			publicKey,
			peer,
		)
	}

	checkType := func(expected string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			section, err := client.GetSection(ctx, "network", "testing")
			if err != nil {
				return err
			}

			actual, err := section.GetString(".type")
			if err != nil {
				return err
			}

			if actual != expected {
				return fmt.Errorf("expected the type to be %q, got %q", expected, actual)
			}

			return nil
		}
	}

	create := resource.TestStep{
		Config: config("wgtest", fmt.Sprintf(`
	allowed_ips          = ["0.0.0.0/0", "::/0"]
	description          = "A test"
	disabled             = false
	endpoint_host        = "192.0.2.1"
	endpoint_port        = 51820
	persistent_keepalive = 25
	preshared_key        = %q
	route_allowed_ips    = true
`,
			presharedKey,
		)),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "allowed_ips.0", "0.0.0.0/0"),
			resource.TestCheckResourceAttr(name, "allowed_ips.1", "::/0"),
			resource.TestCheckResourceAttr(name, "description", "A test"),
			resource.TestCheckResourceAttr(name, "disabled", "false"),
			resource.TestCheckResourceAttr(name, "endpoint_host", "192.0.2.1"),
			resource.TestCheckResourceAttr(name, "endpoint_port", "51820"),
			resource.TestCheckResourceAttr(name, "id", "testing"),
			resource.TestCheckResourceAttr(name, "interface", "wgtest"),
			resource.TestCheckResourceAttr(name, "persistent_keepalive", "25"),
			resource.TestCheckResourceAttr(name, "preshared_key", presharedKey),
			resource.TestCheckResourceAttr(name, "public_key", publicKey),
			resource.TestCheckResourceAttr(name, "route_allowed_ips", "true"),
			checkType("wireguard_wgtest"),
		),
	}

	importValidation := resource.TestStep{
		ImportState:       true,
		ImportStateVerify: true,
		ResourceName:      name,
	}

	importWrongType := resource.TestStep{
		ExpectError:   regexp.MustCompile("not a WireGuard peer"),
		ImportState:   true,
		ImportStateId: "loopback",
		ResourceName:  name,
	}

	// Also removes attributes.
	update := resource.TestStep{
		Config: config("wgtest", `
	allowed_ips   = ["0.0.0.0/0"]
	endpoint_host = "192.0.2.2"
`),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "allowed_ips.#", "1"),
			resource.TestCheckResourceAttr(name, "endpoint_host", "192.0.2.2"),
			resource.TestCheckNoResourceAttr(name, "preshared_key"),
			checkType("wireguard_wgtest"),
			func(*terraform.State) error {
				section, err := client.GetSection(ctx, "network", "testing")
				if err != nil {
					return err
				}

				for _, option := range []string{"endpoint_port", "preshared_key", "route_allowed_ips"} {
					if _, ok := section[option]; ok {
						return fmt.Errorf("expected %s to be removed", option)
					}
				}

				return nil
			},
		),
	}

	moveToOtherInterface := resource.TestStep{
		Config: config("wgother", ""),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "interface", "wgother"),
			checkType("wireguard_wgother"),
		),
	}

	acceptancetest.TerraformSteps(
		t,
		create,
		importValidation,
		importWrongType,
		update,
		moveToOtherInterface,
	)
}
