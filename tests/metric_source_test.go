package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccMetricSourceQuery(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{isWHN: true}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/metric_source_query.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyMetricSourceBaseSetup(t, "statsig_metric_source.query"),
					verifyMetricSourceQuerySetup(t, "statsig_metric_source.query", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/metric_source_query.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccMetricSourceTable(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{isWHN: true}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/metric_source_table.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyMetricSourceBaseSetup(t, "statsig_metric_source.table"),
					verifyMetricSourceTableSetup(t, "statsig_metric_source.table", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/metric_source_table.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyMetricSourceBaseSetup(t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "A short description of this metric source.", local["description"])

		assert.Equal(check, "false", local["is_read_only"])

		assert.Equal(check, "1", local["id_type_mapping.#"])
		assert.Equal(check, "userID", local["id_type_mapping.0.statsig_unit_id"])
		assert.Equal(check, "user_id", local["id_type_mapping.0.column"])

		assert.Equal(check, "ts", local["timestamp_column"])

		assert.Equal(check, "1", local["tags.#"])
		assert.Equal(check, "test-tag", local["tags.0"])

		assert.Equal(check, "SDK_KEY", local["owner.owner_type"])

		return check.Err()
	}
}

func verifyMetricSourceQuerySetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "query_metric_source_"+suffix, local["name"])

		assert.Equal(check, "query", local["source_type"])

		assert.Equal(check, "SELECT * FROM `shoppy-sales.kenny_dev.shoppy-events`", local["sql"])

		return check.Err()
	}
}

func verifyMetricSourceTableSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "table_metric_source_"+suffix, local["name"])

		assert.Equal(check, "table", local["source_type"])

		assert.Equal(check, "`shoppy-sales.kenny_dev.shoppy-events`", local["table_name"])

		assert.Equal(check, "1", local["custom_field_mapping.#"])
		assert.Equal(check, "price_usd_cents", local["custom_field_mapping.0.key"])
		assert.Equal(check, "price_usd/100", local["custom_field_mapping.0.formula"])

		return check.Err()
	}
}
