package tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccUnitIdType(t *testing.T) {
	suffix := uniqueSuffix(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviders(t, TestOptions{}),
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("test_resources/unit_id_type.tf"),
				Check: resource.ComposeTestCheckFunc(
					verifyUnitIdTypeSetup(t, "statsig_unit_id_type.example", suffix),
				),
			},
			{
				ConfigFile: config.StaticFile("test_resources/unit_id_type.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func verifyUnitIdTypeSetup(t *testing.T, name string, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		check := &checkRecorder{}
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes

		assert.Equal(check, "test_unit_id_type_"+suffix, local["name"])
		assert.Equal(check, "A test unit ID type", local["description"])

		return check.Err()
	}
}
