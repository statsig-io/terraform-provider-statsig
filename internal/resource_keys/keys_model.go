package resource_keys

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/statsig-io/terraform-provider-statsig/internal/utils"
)

// API data model for KeysModel (NOTE: see if we can get Terraform to also codegen this from OpenAPI)
//
// Every field is raw JSON so the request can leave out an attribute the
// configuration never mentioned. See utils.APIField.
type KeysAPIInputModel struct {
	Description           json.RawMessage `json:"description,omitempty"`
	Environments          json.RawMessage `json:"environments,omitempty"`
	Scopes                json.RawMessage `json:"scopes,omitempty"`
	SecondaryTargetAppIds json.RawMessage `json:"secondaryTargetAppIDs,omitempty"`
	TargetAppId           json.RawMessage `json:"targetAppID,omitempty"`
	Type                  json.RawMessage `json:"type,omitempty"`
}

type KeysAPIOutputModel struct {
	Description         string   `json:"description"`
	Environments        []string `json:"environments"`
	Key                 string   `json:"key"`
	Scopes              []string `json:"scopes"`
	SecondaryTargetApps []string `json:"secondaryTargetApps"`
	PrimaryTargetApp    string   `json:"primaryTargetApp"`
	Type                string   `json:"type"`
}

func KeyToAPIInputModel(ctx context.Context, key *KeysModel) KeysAPIInputModel {
	return KeysAPIInputModel{
		Description:           utils.StringAPIField(key.Description),
		Environments:          utils.StringSliceAPIField(ctx, key.Environments),
		Scopes:                utils.StringSliceAPIField(ctx, key.Scopes),
		SecondaryTargetAppIds: omitEmpty(utils.StringSliceAPIField(ctx, key.SecondaryTargetAppIds)),
		TargetAppId:           omitEmpty(utils.StringAPIField(key.TargetAppId)),
		Type:                  utils.StringAPIField(key.Type),
	}
}

// The target app fields keep the rule they had before: an empty value is left
// out rather than sent as a clear. The keys endpoints store an empty
// targetAppID as an identifier, and target app handling is being reworked on
// its own.
func omitEmpty(field json.RawMessage) json.RawMessage {
	if string(field) == `""` || string(field) == `[]` {
		return nil
	}
	return field
}

func KeyFromAPIInputModel(ctx context.Context, diags diag.Diagnostics, key *KeysModel, res KeysAPIOutputModel) {
	key.Key = utils.StringToNilableValue(res.Key)
	key.Type = utils.StringToNilableValue(res.Type)
	key.Description = utils.StringToNilableValue(res.Description)
	key.TargetAppId = utils.StringToNilableValue(res.PrimaryTargetApp)
	key.Environments = utils.StringSliceToListValue(ctx, diags, res.Environments)
	key.Scopes = utils.StringSliceToListValue(ctx, diags, res.Scopes)
	key.SecondaryTargetAppIds = utils.StringSliceToListValue(ctx, diags, res.SecondaryTargetApps)
}
