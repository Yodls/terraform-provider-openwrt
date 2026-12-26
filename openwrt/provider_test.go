package openwrt_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/ORFops/terraform-provider-openwrt/openwrt"
	"gotest.tools/v3/assert"
)

func TestOpenWrtProviderConfigureDoesNotLogPassword(t *testing.T) {
	// Given
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"result": "abc123"}`)
	}))
	defer server.Close()
	address, err := url.Parse(server.URL)
	assert.NilError(t, err)
	port, err := strconv.Atoi(address.Port())
	assert.NilError(t, err)

	var logs bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &logs)
	openWrtProvider := openwrt.New("test", os.LookupEnv)
	schemaRes := &provider.SchemaResponse{}
	openWrtProvider.Schema(ctx, provider.SchemaRequest{}, schemaRes)
	req := provider.ConfigureRequest{
		Config: tfsdk.Config{
			Raw: tftypes.NewValue(schemaRes.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
				"hostname": tftypes.NewValue(tftypes.String, address.Hostname()),
				"password": tftypes.NewValue(tftypes.String, "secret-password"),
				"port":     tftypes.NewValue(tftypes.Number, port),
				"scheme":   tftypes.NewValue(tftypes.String, "http"),
				"username": tftypes.NewValue(tftypes.String, "root"),
			}),
			Schema: schemaRes.Schema,
		},
	}
	res := &provider.ConfigureResponse{}

	// When
	openWrtProvider.Configure(ctx, req, res)

	// Then
	assert.DeepEqual(t, res.Diagnostics, diag.Diagnostics(nil))
	assert.Check(t, strings.Contains(logs.String(), "Configured OpenWrt API client"))
	assert.Check(t, !strings.Contains(logs.String(), "secret-password"))
}

func TestOpenWrtProviderMetadataDoesNotSetVersion(t *testing.T) {
	// Given
	ctx := context.Background()
	openWrtProvider := openwrt.New("test", os.LookupEnv)
	req := provider.MetadataRequest{}
	res := &provider.MetadataResponse{}

	// When
	openWrtProvider.Metadata(ctx, req, res)

	// Then
	assert.DeepEqual(t, res.Version, "test")
}

func TestOpenWrtProviderMetadataSetsTypeName(t *testing.T) {
	// Given
	ctx := context.Background()
	openWrtProvider := openwrt.New("test", os.LookupEnv)
	req := provider.MetadataRequest{}
	res := &provider.MetadataResponse{}

	// When
	openWrtProvider.Metadata(ctx, req, res)

	// Then
	assert.DeepEqual(t, res.TypeName, "openwrt")
}

func TestOpenWrtProviderSchemaHostnameAttribute(t *testing.T) {
	attribute := "hostname"
	t.Run("exists", schemaAttributeExists(attribute))
	t.Run("is optional", schemaAttributeIsOptional(attribute))
}

func TestOpenWrtProviderSchemaPasswordAttribute(t *testing.T) {
	attribute := "password"
	t.Run("exists", schemaAttributeExists(attribute))
	t.Run("is optional", schemaAttributeIsOptional(attribute))
	t.Run("is sensitive", schemaAttributeIsSensitive(attribute))
}

func TestOpenWrtProviderSchemaPortAttribute(t *testing.T) {
	attribute := "port"
	t.Run("exists", schemaAttributeExists(attribute))
	t.Run("is optional", schemaAttributeIsOptional(attribute))
}

func TestOpenWrtProviderSchemaSchemeAttribute(t *testing.T) {
	attribute := "scheme"
	t.Run("exists", schemaAttributeExists(attribute))
	t.Run("is optional", schemaAttributeIsOptional(attribute))
}

func TestOpenWrtProviderSchemaUsernameAttribute(t *testing.T) {
	attribute := "username"
	t.Run("exists", schemaAttributeExists(attribute))
	t.Run("is optional", schemaAttributeIsOptional(attribute))
}

func TestOpenWrtProviderSchemaDoesNotUseInvalidAttributes(t *testing.T) {
	// Given
	ctx := context.Background()
	openWrtProvider := openwrt.New("test", os.LookupEnv)
	req := provider.SchemaRequest{}
	res := &provider.SchemaResponse{}
	openWrtProvider.Schema(ctx, req, res)

	// When
	diagnostics := res.Schema.Validate()

	// Then
	assert.DeepEqual(t, diagnostics, diag.Diagnostics{})
}

func schemaAttributeExists(
	attribute string,
) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		// Given
		ctx := context.Background()
		openWrtProvider := openwrt.New("test", os.LookupEnv)
		req := provider.SchemaRequest{}
		res := &provider.SchemaResponse{}

		// When
		openWrtProvider.Schema(ctx, req, res)

		// Then
		_, ok := res.Schema.Attributes[attribute]
		assert.Check(t, ok)
	}
}

func schemaAttributeIsOptional(
	attribute string,
) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		// Given
		ctx := context.Background()
		openWrtProvider := openwrt.New("test", os.LookupEnv)
		req := provider.SchemaRequest{}
		res := &provider.SchemaResponse{}

		// When
		openWrtProvider.Schema(ctx, req, res)

		// Then
		got := res.Schema.Attributes[attribute]
		assert.Check(t, got.IsOptional())
	}
}

func schemaAttributeIsSensitive(
	attribute string,
) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		// Given
		ctx := context.Background()
		openWrtProvider := openwrt.New("test", os.LookupEnv)
		req := provider.SchemaRequest{}
		res := &provider.SchemaResponse{}

		// When
		openWrtProvider.Schema(ctx, req, res)

		// Then
		got := res.Schema.Attributes[attribute]
		assert.Check(t, got.IsSensitive())
	}
}
