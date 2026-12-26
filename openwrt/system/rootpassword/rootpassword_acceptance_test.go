//go:build acceptance.test

package rootpassword_test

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

func TestResourceAcceptance(t *testing.T) {
	ctx := context.Background()
	openWrtServer := acceptancetest.RunOpenWrtServer(ctx, *dockerPool, t)
	client := openWrtServer.LuCIRPCClient(ctx, t)

	login := func(password string) error {
		_, err := lucirpc.NewClient(
			ctx,
			openWrtServer.Scheme,
			openWrtServer.Hostname,
			openWrtServer.HTTPPort,
			openWrtServer.Username,
			password,
		)
		return err
	}
	config := func(password string) string {
		return fmt.Sprintf(`
%s

resource "openwrt_system_root_password" "testing" {
	password = %q
}
`,
			openWrtServer.ProviderBlock(),
			password,
		)
	}

	// The provider uses the password before it has been set.
	password := `p"a$b'c d\e<&>%s;é`
	openWrtServer.Password = password

	acceptancetest.TerraformSteps(
		t,
		resource.TestStep{
			Config:      config("two\nlines"),
			ExpectError: regexp.MustCompile("Invalid password"),
		},
		resource.TestStep{
			Config: config(password),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("openwrt_system_root_password.testing", "id", "root"),
				resource.TestCheckResourceAttr("openwrt_system_root_password.testing", "password", password),
				func(*terraform.State) error {
					err := login(password)
					if err != nil {
						return err
					}

					for _, wrong := range []string{"", "wrong"} {
						if login(wrong) == nil {
							return fmt.Errorf("expected password %q to be rejected", wrong)
						}
					}

					return nil
				},
			),
		},
	)

	// Destroying the resource keeps the password.
	assert.NilError(t, login(password))
	assert.ErrorContains(t, login(""), "login")

	// The password can be changed with a client that is already logged in.
	assert.NilError(t, client.SetPassword(ctx, "root", "-changed"))
	assert.NilError(t, login("-changed"))
	assert.ErrorContains(t, login(password), "login")
	matches, err := client.CheckPassword(ctx, "root", password)
	assert.NilError(t, err)
	assert.Check(t, !matches)
}
