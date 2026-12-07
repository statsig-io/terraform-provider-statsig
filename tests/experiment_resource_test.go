package tests

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccExperimentFull(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/experiment_full.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyFullExperimentSetup(t, "statsig_experiment.full_experiment", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/experiment_full.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccExperimentUpdating(t *testing.T) {
	suffix := uniqueSuffix(t)
	key := "statsig_experiment.my_experiment"

	var testGroupID string
	var controlGroupID string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/experiment_basic.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(key, "id", "my_experiment_"+suffix),
					resource.TestCheckResourceAttr(key, "status", "setup"),
					testAccExtractResourceAttr(key, "groups.0.id", &testGroupID),
					testAccExtractResourceAttr(key, "groups.1.id", &controlGroupID),
				),
			},
			{
				PreConfig: func() {
					os.Setenv("TF_VAR_test_group_id", testGroupID)
					os.Setenv("TF_VAR_control_group_id", controlGroupID)
				},
				ConfigFile: config.StaticFile("test_resources/experiment_active.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(key, "id", "my_experiment_"+suffix),
					resource.TestCheckResourceAttr(key, "status", "active"),
					testAccExtractResourceAttr(key, "groups.0.id", &testGroupID),
					testAccExtractResourceAttr(key, "groups.1.id", &controlGroupID),
				),
			},
			{
				PreConfig: func() {
					os.Setenv("TF_VAR_test_group_id", testGroupID)
					os.Setenv("TF_VAR_control_group_id", controlGroupID)
				},
				ConfigFile: config.StaticFile("test_resources/experiment_decision_made.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyShippedExperimentSetup(t, key, &testGroupID, suffix),
				),
			},
		},
	})
}

func verifyShippedExperimentSetup(t *testing.T, name string, launchedGroupID *string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "my_experiment_"+suffix, local["id"])

		assert.Equal(check, "100", local["allocation"])

		assert.Equal(check, "decision_made", local["status"])

		assert.Equal(check, *launchedGroupID, local["launched_group_id"])

		return check.Err()
	}
}

func verifyFullExperimentSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "full_experiment_"+suffix, local["id"])

		assert.Equal(check, "full_experiment_"+suffix, local["name"])

		assert.Equal(check, "A short description of what we are experimenting on.", local["description"])

		assert.Equal(check, "userID", local["id_type"])

		assert.Equal(check, "12.3", local["allocation"])

		assert.Equal(check, "setup", local["status"])

		assert.Equal(check, "80", local["default_confidence_interval"])

		assert.Equal(check, "true", local["bonferroni_correction"])

		assert.Equal(check, "10", local["duration"])

		assert.Equal(check, "a_layer", local["layer_id"])

		assert.Equal(check, "targeting_gate", local["targeting_gate_id"])

		assert.Equal(check, "", local["launched_group_id"])

		assert.Equal(check, "test-tag-a", local["tags.0"])
		assert.Equal(check, "test-tag-b", local["tags.1"])

		assert.Equal(check, "0", local["primary_metric_tags.#"])

		assert.Equal(check, "0", local["secondary_metric_tags.#"])

		assert.Equal(check, "user", local["primary_metrics.0.type"])
		assert.Equal(check, "d1_retention_rate", local["primary_metrics.0.name"])

		assert.Equal(check, "user", local["secondary_metrics.0.type"])
		assert.Equal(check, "dau", local["secondary_metrics.0.name"])

		assert.Equal(check, "user", local["secondary_metrics.1.type"])
		assert.Equal(check, "new_dau", local["secondary_metrics.1.name"])

		assert.Equal(check, "Test A", local["groups.0.name"])
		assert.Equal(check, "33.3", local["groups.0.size"])
		assert.Equal(check, "test_a", local["groups.0.parameter_values.a_string"])

		assert.Equal(check, "Test B", local["groups.1.name"])
		assert.Equal(check, "33.3", local["groups.1.size"])
		assert.Equal(check, "test_b", local["groups.1.parameter_values.a_string"])

		assert.Equal(check, "Control", local["groups.2.name"])
		assert.Equal(check, "33.4", local["groups.2.size"])
		assert.Equal(check, "control", local["groups.2.parameter_values.a_string"])

		return check.Err()
	}
}
