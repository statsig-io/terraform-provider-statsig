package tests

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An Optional+Computed attribute the configuration never mentions is unknown in
// the plan, and the request used to carry its Go zero value: "", false, []. The
// Console API reads a present field as an instruction to set it, so editing one
// attribute could clear another that was set in the Statsig Console. Repairing
// the update URL is what made those requests land, so these run against the fake
// Console API, which keeps a field it is not sent.
//
// They need no Statsig credentials.

func gateWithoutIsEnabledConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_gate" "regression" {
  name        = "regression_gate"
  description = %q
  id_type     = "userID"
}
`, description)
}

func keysWithoutScopesConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_keys" "regression" {
  description  = %q
  type         = "SERVER"
  environments = ["production"]
}
`, description)
}

// metricWarehouseNativeConfig omits warehouse_native.metric_dimension_columns
// and warehouse_native.denominator_criteria, the same as the example config in
// test_resources/metric_warehouse_native.tf.
func metricWarehouseNativeConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_metric" "regression" {
  id          = "regression_wn_metric"
  name        = "Regression Warehouse Native Metric"
  description = %q
  type        = "user_warehouse"
  unit_types  = ["userID"]
  warehouse_native = {
    metric_source_name = "shoppy_events"
    aggregation        = "count"
  }
}
`, description)
}

// eventCountMetricConfig has no warehouse_native block, so the request must
// not carry one: the Console API rejects a warehouseNative object without a
// metricSourceName.
func eventCountMetricConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_metric" "custom_event_count_metric" {
  description    = %q
  directionality = "decrease"
  is_permanent   = false
  is_read_only   = false
  is_verified    = false
  metric_events  = [{ criteria = [], name = "test_event_1" }]
  name           = "Custom Event Count Metric"
  type           = "event_count_custom"
  unit_types     = ["userID"]
}
`, description)
}

func gateWithRuleConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_gate" "regression" {
  name        = "regression_gate"
  description = %q
  id_type     = "userID"
  rules = [{
    name            = "everyone"
    pass_percentage = 100
    conditions      = [{ type = "public" }]
  }]
}
`, description)
}

// gateWithEmptyRuleListsConfig states the empty lists that gateWithRuleConfig
// omits, which is the difference between "leave this alone" and "clear this".
func gateWithEmptyRuleListsConfig(description string) string {
	return fmt.Sprintf(`
resource "statsig_gate" "regression" {
  name        = "regression_gate"
  description = %q
  id_type     = "userID"
  rules = [{
    name            = "everyone"
    pass_percentage = 100
    environments    = []
    conditions      = [{ type = "public", target_value = [] }]
  }]
}
`, description)
}

func TestAccUnrelatedEditKeepsConsoleSetValues(t *testing.T) {
	t.Run("an enabled gate stays enabled", func(t *testing.T) {
		api := startFakeConsoleAPI(t)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: gateWithoutIsEnabledConfig("first")},
				{
					PreConfig: func() {
						api.setRecordField("gates", "regression_gate", "isEnabled", true)
					},
					Config: gateWithoutIsEnabledConfig("second"),
					Check: checkRecordField(api, "gates", "regression_gate", "isEnabled", true,
						"editing the description disabled a gate the config never mentions"),
				},
			},
		})
	})

	t.Run("a key keeps the scopes it was granted", func(t *testing.T) {
		api := startFakeConsoleAPI(t)
		granted := []interface{}{"gates:read"}

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: keysWithoutScopesConfig("first")},
				{
					PreConfig: func() {
						api.setRecordField("keys", fakeGeneratedKey, "scopes", granted)
					},
					Config: keysWithoutScopesConfig("second"),
					Check: checkRecordField(api, "keys", fakeGeneratedKey, "scopes", granted,
						"editing the description revoked scopes the config never mentions"),
				},
			},
		})
	})

	t.Run("a key edit does not resend the target apps", func(t *testing.T) {
		api := startFakeConsoleAPI(t)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: keysWithoutScopesConfig("first")},
				{
					PreConfig: func() {
						api.setRecordField("keys", fakeGeneratedKey, "primaryTargetApp", "My Edge App")
						api.setRecordField("keys", fakeGeneratedKey, "secondaryTargetApps", []interface{}{"My Other App"})
					},
					Config: keysWithoutScopesConfig("second"),
				},
			},
		})

		body := lastRequestBody(t, api, "PATCH /console/v1/keys/"+fakeGeneratedKey)
		assert.NotContains(t, body, "targetAppID")
		assert.NotContains(t, body, "secondaryTargetAppIDs")
	})
}

// The rule reaches nested attributes too, so the update request has to leave
// out a nested attribute the configuration never mentions. These read the
// request the provider built rather than the fake's records, because a nested
// field is only visible in the body: the fake replaces a whole nested object
// the way the Console API does.
//
// A list of strings nested in another attribute, such as a rule's
// environments, is not covered yet. The generated ToObjectValue turns the null
// the API answers with into an empty list in state, so the next update sends
// []. The fix is in generated code and comes with the OpenAPI spec refresh.
func TestAccUnrelatedEditOmitsUnspecifiedNestedAttributes(t *testing.T) {
	t.Run("a warehouse native metric leaves out the criteria the config omits", func(t *testing.T) {
		api := startFakeConsoleAPI(t)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: metricWarehouseNativeConfig("first")},
				{Config: metricWarehouseNativeConfig("second")},
			},
		})

		body := lastRequestBody(t, api, "POST /console/v1/metrics/regression_wn_metric")

		var warehouseNative map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(body["warehouseNative"], &warehouseNative))

		assert.JSONEq(t, `"shoppy_events"`, string(warehouseNative["metricSourceName"]))
		assert.NotContains(t, warehouseNative, "denominatorCriteria",
			"editing the description sent denominatorCriteria, which clears it in the Statsig Console")
	})

	t.Run("an event metric leaves out the warehouse native block it does not use", func(t *testing.T) {
		api := startFakeConsoleAPI(t)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: eventCountMetricConfig("first")},
				{
					Config: eventCountMetricConfig("first"),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
					},
				},
				{Config: eventCountMetricConfig("second")},
			},
		})

		for _, entry := range []string{
			"POST /console/v1/metrics",
			"POST /console/v1/metrics/Custom Event Count Metric",
		} {
			assert.NotContains(t, lastRequestBody(t, api, entry), "warehouseNative",
				"%s sent a warehouseNative block the config never set", entry)
		}
	})

	t.Run("a gate rule leaves out the id the config omits", func(t *testing.T) {
		api := startFakeConsoleAPI(t)

		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccLocalProviders(),
			Steps: []resource.TestStep{
				{Config: gateWithRuleConfig("first")},
				{Config: gateWithRuleConfig("second")},
			},
		})

		rule, _ := gateRuleFromLastUpdate(t, api)

		assert.NotContains(t, rule, "id",
			"an empty rule id renames the rule the Console API matches on")
	})
}

// The other half of the rule: an empty value the configuration does state is an
// instruction to clear, so it still has to be sent. Without this the fix above
// could be "never send a nested list", which would break a deliberate clear.
func TestAccExplicitlyEmptyNestedAttributesAreStillSent(t *testing.T) {
	api := startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{Config: gateWithEmptyRuleListsConfig("first")},
			{Config: gateWithEmptyRuleListsConfig("second")},
		},
	})

	rule, condition := gateRuleFromLastUpdate(t, api)

	assert.JSONEq(t, `[]`, string(rule["environments"]),
		"an empty environments list the config states was not sent, so it cannot clear")
	assert.JSONEq(t, `[]`, string(condition["targetValue"]),
		"an empty target_value list the config states was not sent, so it cannot clear")
}

// gateRuleFromLastUpdate returns the single rule and its single condition from
// the last gate update, which is where a nested attribute is visible.
func gateRuleFromLastUpdate(t *testing.T, api *fakeConsoleAPI) (rule, condition map[string]json.RawMessage) {
	t.Helper()

	body := lastRequestBody(t, api, "PATCH /console/v1/gates/regression_gate")

	var rules []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body["rules"], &rules))
	require.Len(t, rules, 1)

	var conditions []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rules[0]["conditions"], &conditions))
	require.Len(t, conditions, 1)

	return rules[0], conditions[0]
}

// lastRequestBody decodes the body of the last request matching
// "METHOD /path", which in these tests is the update.
func lastRequestBody(t *testing.T, api *fakeConsoleAPI, entry string) map[string]json.RawMessage {
	t.Helper()

	bodies := api.requestBodiesFor(entry)
	require.NotEmpty(t, bodies, "%s was never requested", entry)

	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(bodies[len(bodies)-1], &body))
	return body
}

// checkRecordField reads the fake Console API rather than Terraform state, so
// the assertion is about what the remote still holds. It runs as a step check
// because the harness destroys the resource once the last step finishes.
func checkRecordField(
	api *fakeConsoleAPI,
	collection string,
	id string,
	field string,
	want interface{},
	message string,
) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := api.recordField(collection, id, field)
		if !reflect.DeepEqual(want, got) {
			return fmt.Errorf("%s: %s is %v, want %v", message, field, got, want)
		}
		return nil
	}
}
