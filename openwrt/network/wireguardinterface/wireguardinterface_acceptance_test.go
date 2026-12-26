//go:build acceptance.test

package wireguardinterface_test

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
	privateKey      = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	otherPrivateKey = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
)

func TestDataSourceAcceptance(t *testing.T) {
	ctx := context.Background()
	openWrtServer := acceptancetest.RunOpenWrtServer(ctx, *dockerPool, t)
	client := openWrtServer.LuCIRPCClient(ctx, t)
	ok, err := client.CreateSection(ctx, "network", "interface", "wgtest", lucirpc.Options{
		"addresses":   lucirpc.ListString([]string{"10.64.0.2/32"}),
		"private_key": lucirpc.String(privateKey),
		"proto":       lucirpc.String("wireguard"),
	})
	assert.NilError(t, err)
	assert.Check(t, ok)

	acceptancetest.TerraformSteps(
		t,
		resource.TestStep{
			Config: fmt.Sprintf(`
%s

data "openwrt_network_wireguard_interface" "testing" {
	id = "wgtest"
}
`,
				openWrtServer.ProviderBlock(),
			),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_interface.testing", "addresses.#", "1"),
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_interface.testing", "addresses.0", "10.64.0.2/32"),
				resource.TestCheckResourceAttr("data.openwrt_network_wireguard_interface.testing", "private_key", privateKey),
			),
		},
	)
}

func TestResourceAcceptance(t *testing.T) {
	ctx := context.Background()
	openWrtServer := acceptancetest.RunOpenWrtServer(ctx, *dockerPool, t)
	client := openWrtServer.LuCIRPCClient(ctx, t)
	name := "openwrt_network_wireguard_interface.testing"

	create := resource.TestStep{
		Config: fmt.Sprintf(`
%s

resource "openwrt_network_wireguard_interface" "testing" {
	addresses   = ["10.64.0.2/32", "fc00::2/128"]
	auto        = true
	disabled    = false
	dns         = ["10.64.0.1"]
	fwmark      = "0x1"
	id          = "wgtest"
	ip6prefix   = ["fd00::/64"]
	listen_port = 51820
	metric      = 10
	mtu         = 1380
	nohostroute = true
	private_key = %q
	tunlink     = "wan"
}
`,
			openWrtServer.ProviderBlock(),
			privateKey,
		),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "addresses.0", "10.64.0.2/32"),
			resource.TestCheckResourceAttr(name, "addresses.1", "fc00::2/128"),
			resource.TestCheckResourceAttr(name, "auto", "true"),
			resource.TestCheckResourceAttr(name, "disabled", "false"),
			resource.TestCheckResourceAttr(name, "dns.0", "10.64.0.1"),
			resource.TestCheckResourceAttr(name, "fwmark", "0x1"),
			resource.TestCheckResourceAttr(name, "id", "wgtest"),
			resource.TestCheckResourceAttr(name, "ip6prefix.0", "fd00::/64"),
			resource.TestCheckResourceAttr(name, "listen_port", "51820"),
			resource.TestCheckResourceAttr(name, "metric", "10"),
			resource.TestCheckResourceAttr(name, "mtu", "1380"),
			resource.TestCheckResourceAttr(name, "nohostroute", "true"),
			resource.TestCheckResourceAttr(name, "private_key", privateKey),
			resource.TestCheckResourceAttr(name, "tunlink", "wan"),
			func(*terraform.State) error {
				section, err := client.GetSection(ctx, "network", "wgtest")
				if err != nil {
					return err
				}

				for option, expected := range map[string]string{
					".type": "interface",
					"proto": "wireguard",
				} {
					actual, err := section.GetString(option)
					if err != nil {
						return err
					}

					if actual != expected {
						return fmt.Errorf("expected %s to be %q, got %q", option, expected, actual)
					}
				}

				return nil
			},
		),
	}

	importValidation := resource.TestStep{
		ImportState:       true,
		ImportStateVerify: true,
		ResourceName:      name,
	}

	importWrongProtocol := resource.TestStep{
		ExpectError:   regexp.MustCompile("not a WireGuard interface"),
		ImportState:   true,
		ImportStateId: "loopback",
		ResourceName:  name,
	}

	// Also removes attributes.
	update := resource.TestStep{
		Config: fmt.Sprintf(`
%s

resource "openwrt_network_wireguard_interface" "testing" {
	addresses   = ["10.64.0.3/32"]
	id          = "wgtest"
	private_key = %q
}
`,
			openWrtServer.ProviderBlock(),
			otherPrivateKey,
		),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "addresses.#", "1"),
			resource.TestCheckResourceAttr(name, "addresses.0", "10.64.0.3/32"),
			resource.TestCheckNoResourceAttr(name, "dns.#"),
			resource.TestCheckNoResourceAttr(name, "mtu"),
			resource.TestCheckResourceAttr(name, "private_key", otherPrivateKey),
			func(*terraform.State) error {
				section, err := client.GetSection(ctx, "network", "wgtest")
				if err != nil {
					return err
				}

				for _, option := range []string{"dns", "fwmark", "listen_port", "mtu", "tunlink"} {
					if _, ok := section[option]; ok {
						return fmt.Errorf("expected %s to be removed", option)
					}
				}

				return nil
			},
		),
	}

	rename := resource.TestStep{
		Config: fmt.Sprintf(`
%s

resource "openwrt_network_wireguard_interface" "testing" {
	id          = "wgother"
	private_key = %q
}
`,
			openWrtServer.ProviderBlock(),
			otherPrivateKey,
		),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "id", "wgother"),
			func(*terraform.State) error {
				_, err := client.GetSection(ctx, "network", "wgtest")
				if err == nil {
					return fmt.Errorf("expected the old interface to be removed")
				}

				return nil
			},
		),
	}

	acceptancetest.TerraformSteps(
		t,
		create,
		importValidation,
		importWrongProtocol,
		update,
		rename,
	)
}

func TestResourceValidationAcceptance(t *testing.T) {
	step := func(id string, key string, expected string) resource.TestStep {
		return resource.TestStep{
			Config: fmt.Sprintf(`
resource "openwrt_network_wireguard_interface" "testing" {
	id          = %q
	private_key = %q
}
`,
				id,
				key,
			),
			ExpectError: regexp.MustCompile(expected),
			PlanOnly:    true,
		}
	}

	acceptancetest.TerraformSteps(
		t,
		step("a_name_that_is_too_long", privateKey, "must be 1 to 15 letters"),
		step("wg-test", privateKey, "must be 1 to 15 letters"),
		step("wgtest", "not a key", "must be a base64-encoded"),
	)
}
