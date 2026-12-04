package tests

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccGateFull(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/gate_full.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyFullGateSetup(t, "statsig_gate.my_gate", suffix),
					verifyGateOutput(t, "my_gate"),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/gate_full.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyGateOutput(t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		o, err := checkStateOutput(s, name)
		if err != nil {
			return err
		}

		rules := o.Value.(map[string]interface{})["rules"].([]interface{})
		mainRule := rules[0].(map[string]interface{})
		devRule := rules[1].(map[string]interface{})

		assert.Equal(check, "All Conditions", mainRule["name"])
		assert.Equal(check, "10", fmt.Sprint(mainRule["pass_percentage"]))

		assert.Equal(check, "Development Conditions", devRule["name"])
		assert.Equal(check, "10", fmt.Sprint(devRule["pass_percentage"]))
		assert.Equal(check, "development", devRule["environments"].([]interface{})[0])

		conditions := mainRule["conditions"].([]interface{})
		devConditions := devRule["conditions"].([]interface{})

		assert.Equal(check, "public", conditions[0].(map[string]interface{})["type"])
		assert.Equal(check, "user_id", conditions[1].(map[string]interface{})["type"])
		assert.Equal(check, "email", conditions[2].(map[string]interface{})["type"])
		assert.Equal(check, "custom_field", conditions[3].(map[string]interface{})["type"])
		assert.Equal(check, "app_version", conditions[4].(map[string]interface{})["type"])
		assert.Equal(check, "browser_name", conditions[5].(map[string]interface{})["type"])
		assert.Equal(check, "browser_version", conditions[6].(map[string]interface{})["type"])
		assert.Equal(check, "os_name", conditions[7].(map[string]interface{})["type"])
		assert.Equal(check, "os_version", conditions[8].(map[string]interface{})["type"])
		assert.Equal(check, "country", conditions[9].(map[string]interface{})["type"])
		assert.Equal(check, "passes_gate", conditions[10].(map[string]interface{})["type"])
		assert.Equal(check, "fails_gate", conditions[11].(map[string]interface{})["type"])
		assert.Equal(check, "time", conditions[12].(map[string]interface{})["type"])
		assert.Equal(check, "environment_tier", conditions[13].(map[string]interface{})["type"])
		assert.Equal(check, "passes_segment", conditions[14].(map[string]interface{})["type"])
		assert.Equal(check, "fails_segment", conditions[15].(map[string]interface{})["type"])
		assert.Equal(check, "ip_address", conditions[16].(map[string]interface{})["type"])
		assert.Equal(check, "public", devConditions[0].(map[string]interface{})["type"])

		return check.Err()
	}
}

func verifyFullGateSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "my_gate_"+suffix, local["id"])

		assert.Equal(check, "my_gate_"+suffix, local["name"])

		assert.Equal(check, "A short description of what this Gate is used for.", local["description"])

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

		assert.Equal(check, "true", local["measure_metric_lifts"])

		return check.Err()
	}
}

func TestAccGateTemplate(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/gate_template.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyGateTemplateSetup(t, "statsig_gate.my_gate_template", suffix),
					verifyGateOutput(t, "my_gate_template"),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/gate_template.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyGateTemplateSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "my_gate_template_"+suffix, local["id"])

		assert.Equal(check, "my_gate_template_"+suffix, local["name"])

		assert.Equal(check, "A short description of what this Gate is used for.", local["description"])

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

		assert.Equal(check, "true", local["measure_metric_lifts"])

		assert.Equal(check, "true", local["is_template"])

		return check.Err()
	}
}
