package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccEventCountMetric(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/metric_event_count.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyEventCountMetricSetup(t, "statsig_metric.custom_event_count_metric", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/metric_event_count.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyEventCountMetricSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "A short description of this metric.", local["description"])
		assert.Equal(check, "14", local["custom_roll_up_end"])
		assert.Equal(check, "0", local["custom_roll_up_start"])
		assert.Equal(check, "decrease", local["directionality"])
		assert.Equal(check, "false", local["is_permanent"])
		assert.Equal(check, "false", local["is_read_only"])
		assert.Equal(check, "false", local["is_verified"])
		assert.Equal(check, "1", local["metric_events.#"])
		assert.Equal(check, "test_event_1", local["metric_events.0.name"])
		assert.Equal(check, "0", local["metric_events.0.criteria.#"])
		assert.Equal(check, "Custom Event Count Metric "+suffix, local["name"])
		assert.Equal(check, "custom", local["rollup_time_window"])
		assert.Equal(check, "1", local["tags.#"])
		assert.Equal(check, "test-tag", local["tags.0"])
		assert.Equal(check, "event_count_custom", local["type"])
		assert.Equal(check, "1", local["unit_types.#"])
		assert.Equal(check, "userID", local["unit_types.0"])

		return check.Err()
	}
}

func TestAccWarehouseNativeMetric(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{isWHN: true}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/metric_warehouse_native.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyWarehouseNativeMetricSetup(t, "statsig_metric.warehouse_native_metric", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/metric_warehouse_native.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyWarehouseNativeMetricSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "A short description of this metric.", local["description"])
		assert.Equal(check, "increase", local["directionality"])
		assert.Equal(check, "false", local["is_permanent"])
		assert.Equal(check, "false", local["is_read_only"])
		assert.Equal(check, "false", local["is_verified"])
		assert.Equal(check, "shoppy_events", local["warehouse_native.metric_source_name"])
		assert.Equal(check, "count", local["warehouse_native.aggregation"])
		assert.Equal(check, "1", local["warehouse_native.criteria.#"])
		assert.Equal(check, "metadata", local["warehouse_native.criteria.0.type"])
		assert.Equal(check, "event", local["warehouse_native.criteria.0.column"])
		assert.Equal(check, "=", local["warehouse_native.criteria.0.condition"])
		assert.Equal(check, "1", local["warehouse_native.criteria.0.values.#"])
		assert.Equal(check, "add_to_cart", local["warehouse_native.criteria.0.values.0"])
		assert.Equal(check, "7", local["warehouse_native.cuped_attribution_window"])
		assert.Equal(check, "150", local["warehouse_native.cap"])
		assert.Equal(check, "Warehouse Native Metric "+suffix, local["name"])
		assert.Equal(check, "1", local["tags.#"])
		assert.Equal(check, "test-tag", local["tags.0"])
		assert.Equal(check, "user_warehouse", local["type"])
		assert.Equal(check, "1", local["unit_types.#"])
		assert.Equal(check, "userID", local["unit_types.0"])

		return check.Err()
	}
}
