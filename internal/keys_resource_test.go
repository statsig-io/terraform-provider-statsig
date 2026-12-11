package statsig

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/statsig-io/terraform-provider-statsig/internal/resource_keys"
	"github.com/stretchr/testify/require"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/stretchr/testify/assert"
)

func TestKeysSchemaHidesKeyAndKeepsItStable(t *testing.T) {
	var resp resource.SchemaResponse
	NewKeysResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)

	key := resp.Schema.Attributes["key"].(schema.StringAttribute)
	assert.True(t, key.Sensitive)
	assert.NotEmpty(t, key.PlanModifiers, "key must keep its state value in the plan")
}

func TestRedactKeyKeepsTheNotFoundMark(t *testing.T) {
	var diags diag.Diagnostics
	diags.Append(notFoundDiagnostic{diag.NewErrorDiagnostic("API Error (404): no secret-x", "key secret-x")})

	out := redactKey("secret-x", diags)

	assert.True(t, isNotFound(out))
	assert.NotContains(t, out[0].Summary()+out[0].Detail(), "secret-x")
}

func TestKeysClientReadRedactsKeyEchoedByServer(t *testing.T) {
	transport, _ := newTestTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		writeConsoleResponse(w, http.StatusInternalServerError, map[string]interface{}{
			"message": "lookup failed for secret-x",
		})
	})
	key := &resource_keys.KeysModel{Key: types.StringValue("secret-x")}

	diags := newKeysClient(transport).read(context.Background(), key)

	require.True(t, diags.HasError())
	text := diags.Errors()[0].Summary() + diags.Errors()[0].Detail()
	assert.Contains(t, text, "500")
	assert.NotContains(t, text, "secret-x")
}
