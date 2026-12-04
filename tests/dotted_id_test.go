package tests

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// The Console API accepts periods in dynamic config names and ids and in gate
// ids, and customers use them as namespace separators. The provider's
// validators rejected them at plan time with "Invalid Attribute Value Match".
//
// They run against the fake Console API, so they need no Statsig credentials.

const dottedId = "workspace_shell_manifest.app_52927.core_apps_viewer"

func dottedDynamicConfigConfig() string {
	return fmt.Sprintf(`
resource "statsig_dynamic_config" "dotted" {
  id                  = %[1]q
  name                = %[1]q
  id_type             = "userID"
  is_enabled          = true
  rules               = []
  default_value       = {}
  default_value_json5 = "{}"
}
`, dottedId)
}

func dottedGateConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_gate" "dotted" {
  id          = %[1]q
  name        = %[1]q
  description = %[2]q
  is_enabled  = true
  id_type     = "userID"
}
`, dottedId, description)
}

func TestAccDynamicConfigAcceptsDottedIdAndName(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{
				Config:             dottedDynamicConfigConfig(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccGateAcceptsDottedId(t *testing.T) {
	api := startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{Config: dottedGateConfig("first")},
			{Config: dottedGateConfig("second")},
		},
	})

	log := api.requestLog()
	assert.Contains(t, log, "PATCH /console/v1/gates/"+dottedId)
	assert.Contains(t, log, "DELETE /console/v1/gates/"+dottedId)
}
