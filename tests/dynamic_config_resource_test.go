package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccDynamicConfig(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_basic.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyDynamicConfigSetup(t, "statsig_dynamic_config.example", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_basic.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyDynamicConfigSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "test_dynamic_config_"+suffix, local["id"])
		assert.Equal(check, "test_dynamic_config_"+suffix, local["name"])
		assert.Equal(check, "userID", local["id_type"])
		assert.Equal(check, "A test dynamic config", local["description"])
		assert.Equal(check, "true", local["is_enabled"])
		assert.Equal(check, "{}", local["default_value_json5"])

		return check.Err()
	}
}

func TestAccDynamicConfigTemplate(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_template.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyDynamicConfigSetup(t, "statsig_dynamic_config.example_template", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_template.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccDynamicConfigFull(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_full.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyDynamicConfigFullSetup(t, "statsig_dynamic_config.my_dynamic_config", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/dynamic_config_full.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyDynamicConfigFullSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "my_dynamic_config_"+suffix, local["id"])

		assert.Equal(check, "my_dynamic_config_"+suffix, local["name"])

		assert.Equal(check, "A short description of what this Dynamic Config is used for.", local["description"])

		assert.Equal(check, "userID", local["id_type"])

		assert.Equal(check, "public", local["rules.0.conditions.0.type"])
		assert.Equal(check, "", local["rules.0.conditions.0.target_value"])
		assert.Equal(check, "", local["rules.0.conditions.0.operator"])
		assert.Equal(check, "", local["rules.0.conditions.0.field"])

		assert.Equal(check, "user_id", local["rules.0.conditions.1.type"])
		assert.Equal(check, "1", local["rules.0.conditions.1.target_value.0"])
		assert.Equal(check, "2", local["rules.0.conditions.1.target_value.1"])
		assert.Equal(check, "any", local["rules.0.conditions.1.operator"])
		assert.Equal(check, "", local["rules.0.conditions.1.field"])

		return check.Err()
	}
}
