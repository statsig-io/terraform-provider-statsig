package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccRole(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/role.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyRoleSetup(t, "statsig_role.example", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/role.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyRoleSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "Custom Role "+suffix, local["name"])
		assert.Equal(check, "false", local["permissions.invitation_access"])
		assert.Equal(check, "false", local["permissions.create_configs"])
		assert.Equal(check, "false", local["permissions.edit_or_delete_configs"])
		assert.Equal(check, "false", local["permissions.delete_configs"])
		assert.Equal(check, "false", local["permissions.launch_to_production"])
		assert.Equal(check, "false", local["permissions.launch_or_disable_configs"])
		assert.Equal(check, "false", local["permissions.start_experiments"])
		assert.Equal(check, "false", local["permissions.create_or_edit_templates"])
		assert.Equal(check, "false", local["permissions.create_or_edit_dashboards"])
		assert.Equal(check, "false", local["permissions.create_teams"])
		assert.Equal(check, "false", local["permissions.edit_dynamic_config_schemas"])
		assert.Equal(check, "false", local["permissions.create_release_pipelines"])
		assert.Equal(check, "false", local["permissions.approve_required_review_release_pipeline_phase"])
		assert.Equal(check, "false", local["permissions.self_approve_review"])
		assert.Equal(check, "false", local["permissions.approve_reviews"])
		assert.Equal(check, "false", local["permissions.bypass_reviews_for_overrides"])
		assert.Equal(check, "false", local["permissions.bypass_precommit_webhook"])
		assert.Equal(check, "false", local["permissions.metric_management"])
		assert.Equal(check, "false", local["permissions.verify_metrics"])
		assert.Equal(check, "false", local["permissions.use_metrics_explorer"])
		assert.Equal(check, "false", local["permissions.local_metrics"])
		assert.Equal(check, "false", local["permissions.manage_alerts"])
		assert.Equal(check, "false", local["permissions.integrations_edit_access"])
		assert.Equal(check, "false", local["permissions.source_connection_and_creation"])
		assert.Equal(check, "false", local["permissions.data_warehouse_ingestion_and_exports_edit_access"])
		assert.Equal(check, "false", local["permissions.edit_and_tag_configs_with_core_tag"])
		assert.Equal(check, "false", local["permissions.reset_experiments"])
		assert.Equal(check, "false", local["permissions.event_dimensions_access"])
		assert.Equal(check, "false", local["permissions.manual_whn_reload"])
		assert.Equal(check, "false", local["permissions.whn_connection"])

		return check.Err()
	}
}
