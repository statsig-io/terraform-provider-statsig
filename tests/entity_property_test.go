package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccEntityPropertyFull(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{isWHN: true}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/entity_property_full.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyEntityPropertySetup(t, "statsig_entity_property.example", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/entity_property_full.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyEntityPropertySetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "my_entity_property_"+suffix, local["name"])

		assert.Equal(check, "A short description of this entity property.", local["description"])

		assert.Equal(check, "false", local["is_read_only"])

		assert.Equal(check, "SELECT * FROM `shoppy-sales.kenny_dev.users`", local["sql"])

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
