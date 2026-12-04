package tests

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Tests that plan is empty after terraform refresh
func RefreshNoopPlanCheck() resource.TestStep {
	return resource.TestStep{
		RefreshState: true,
		RefreshPlanChecks: resource.RefreshPlanChecks{
			PostRefresh: []plancheck.PlanCheck{
				plancheck.ExpectEmptyPlan(),
			},
		},
	}
}

func DebugResourceCheckFunc(name string, localName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, err := checkStateResource(s, name)
		if err != nil {
			return err
		}
		o, err := checkStateOutput(s, localName)
		if err != nil {
			return err
		}
		local := rs.Primary.Attributes
		fmt.Printf("local: %+v\n", local)
		fmt.Printf("output: %+v\n", o)
		return nil
	}
}
