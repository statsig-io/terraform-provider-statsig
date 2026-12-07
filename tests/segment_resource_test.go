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

func TestAccSegmentRuleBased(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/segment_rule_based.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyRuleBasedSegmentSetup(t, "statsig_segment.rule_based_segment", suffix),
					verifyRuleBasedSegmentOutput(t, "rule_based_segment"),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/segment_rule_based.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyRuleBasedSegmentOutput(t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		o, err := checkStateOutput(s, name)
		if err != nil {
			return err
		}

		rules := o.Value.(map[string]interface{})["rules"].([]interface{})
		mainRule := rules[0].(map[string]interface{})

		assert.Equal(check, "All Conditions", mainRule["name"])
		assert.Equal(check, "10", fmt.Sprint(mainRule["pass_percentage"]))

		conditions := mainRule["conditions"].([]interface{})

		assert.Equal(check, "user_id", conditions[0].(map[string]interface{})["type"])
		assert.Equal(check, "email", conditions[1].(map[string]interface{})["type"])
		assert.Equal(check, "custom_field", conditions[2].(map[string]interface{})["type"])
		assert.Equal(check, "app_version", conditions[3].(map[string]interface{})["type"])
		assert.Equal(check, "browser_name", conditions[4].(map[string]interface{})["type"])
		assert.Equal(check, "browser_version", conditions[5].(map[string]interface{})["type"])
		assert.Equal(check, "os_name", conditions[6].(map[string]interface{})["type"])
		assert.Equal(check, "os_version", conditions[7].(map[string]interface{})["type"])
		assert.Equal(check, "country", conditions[8].(map[string]interface{})["type"])
		assert.Equal(check, "environment_tier", conditions[9].(map[string]interface{})["type"])
		assert.Equal(check, "passes_segment", conditions[10].(map[string]interface{})["type"])
		assert.Equal(check, "fails_segment", conditions[11].(map[string]interface{})["type"])
		assert.Equal(check, "ip_address", conditions[12].(map[string]interface{})["type"])

		return check.Err()
	}
}

func verifyRuleBasedSegmentSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "rule_based_segment_"+suffix, local["id"])

		assert.Equal(check, "Rule Based Segment "+suffix, local["name"])

		assert.Equal(check, "A short description of this rule based segment", local["description"])

		assert.Equal(check, "rule_based", local["type"])

		assert.Equal(check, "userID", local["id_type"])

		assert.Equal(check, "user_id", local["rules.0.conditions.0.type"])
		assert.Equal(check, "1", local["rules.0.conditions.0.target_value.0"])
		assert.Equal(check, "2", local["rules.0.conditions.0.target_value.1"])
		assert.Equal(check, "any", local["rules.0.conditions.0.operator"])
		assert.Equal(check, "", local["rules.0.conditions.0.field"])

		assert.Equal(check, "test-tag", local["tags.0"])
		return check.Err()
	}
}

// statsig_segment had no ImportState, so an existing segment could not be
// brought under Terraform management. Runs against the fake Console API.
func TestAccSegmentImportState(t *testing.T) {
	startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{Config: segmentConfig("rule one")},
			{
				ResourceName:      "statsig_segment.regression",
				ImportState:       true,
				ImportStateId:     "regression_segment",
				ImportStateVerify: true,
			},
		},
	})
}
