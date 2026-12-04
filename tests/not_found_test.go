package tests

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// A resource deleted in the Statsig Console answers 404. Read has to drop it
// from state so the next apply recreates it, and Delete has to treat it as
// already done, or plan and destroy fail until someone edits the state by hand.
//
// They run against the fake Console API, so they need no Statsig credentials.

func TestAccConsoleDeletedGateIsRecreated(t *testing.T) {
	api := startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{Config: gateConfig("first")},
			{
				PreConfig: func() { api.deleteRecord("gates", "regression_gate") },
				Config:    gateConfig("first"),
				Check:     checkHasRecord(api, "gates", "regression_gate", true),
			},
		},
	})

	assert.Equal(t, 2, countRequests(api.requestLog(), "POST /console/v1/gates"),
		"the second apply must create the gate again")
}

func TestAccDestroyAfterConsoleDelete(t *testing.T) {
	api := startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{Config: gateConfig("first")},
			{
				PreConfig: func() { api.deleteRecord("gates", "regression_gate") },
				Config:    gateConfig("first"),
				Destroy:   true,
			},
		},
	})
}

// The refresh before a destroy normally finds the resource gone first, so this
// one is deleted in the Console after that refresh, when only the DELETE can
// see it.
func TestAccDestroyWhenDeleteFindsNothing(t *testing.T) {
	api := startFakeConsoleAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccLocalProviders(),
		Steps: []resource.TestStep{
			{
				Config: gateConfig("first"),
				Check: func(*terraform.State) error {
					api.mu.Lock()
					defer api.mu.Unlock()
					api.deletedInConsole = true
					return nil
				},
			},
		},
		CheckDestroy: checkHasRecord(api, "gates", "regression_gate", false),
	})

	assert.Contains(t, api.requestLog(), "DELETE /console/v1/gates/regression_gate")
}

func checkHasRecord(api *fakeConsoleAPI, collection string, id string, want bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := api.hasRecord(collection, id); got != want {
			return fmt.Errorf("%s/%s exists: %v, want %v", collection, id, got, want)
		}
		return nil
	}
}

func countRequests(log []string, entry string) int {
	count := 0
	for _, request := range log {
		if request == entry {
			count++
		}
	}
	return count
}
