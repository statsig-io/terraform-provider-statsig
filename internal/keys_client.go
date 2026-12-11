package statsig

import (
	"context"
	"strings"

	"github.com/statsig-io/terraform-provider-statsig/internal/resource_keys"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type keysClient struct {
	endpoint  string
	transport *Transport
}

func newKeysClient(transport *Transport) *keysClient {
	return &keysClient{
		endpoint:  "keys",
		transport: transport,
	}
}

func (c *keysClient) read(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	secret := key.Key.ValueString()
	return redactKey(secret, runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		res, err := c.transport.GetItem(c.endpoint, key.Key.ValueString(), &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, err
	}))
}

func (c *keysClient) create(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	return runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		res, err := c.transport.Post(c.endpoint, resource_keys.KeyToAPIInputModel(ctx, key), &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, err
	})
}

func (c *keysClient) update(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	secret := key.Key.ValueString()
	return redactKey(secret, runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		res, err := c.transport.Patch(c.endpoint, key.Key.ValueString(), resource_keys.KeyToAPIInputModel(ctx, key), &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, err
	}))
}

func (c *keysClient) delete(_ context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	secret := key.Key.ValueString()
	return redactKey(secret, runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		return c.transport.Delete(c.endpoint, key.Key.ValueString(), &data)
	}))
}

// redactKey keeps the key out of diagnostics in case the API echoes it in an
// error message. A diagnostic that carries the key is rebuilt without it.
func redactKey(secret string, diags diag.Diagnostics) diag.Diagnostics {
	if secret == "" || !diags.HasError() {
		return diags
	}
	var out diag.Diagnostics
	for _, d := range diags {
		redacted := diag.Diagnostic(diag.NewErrorDiagnostic(
			strings.ReplaceAll(d.Summary(), secret, "<redacted>"),
			strings.ReplaceAll(d.Detail(), secret, "<redacted>"),
		))
		if _, ok := d.(notFoundDiagnostic); ok {
			redacted = notFoundDiagnostic{redacted}
		}
		out.Append(redacted)
	}
	return out
}
