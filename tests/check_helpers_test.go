package tests

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAcceptanceCheckReturnsError(t *testing.T) {
	const name = "statsig_tag.example"
	check := verifyTagSetup(t, name, "suffix")

	if err := check(terraform.NewState()); err == nil || !strings.Contains(err.Error(), name) {
		t.Fatalf("missing resource check returned %v", err)
	}

	state := terraform.NewState()
	state.RootModule().Resources[name] = &terraform.ResourceState{
		Primary: &terraform.InstanceState{Attributes: map[string]string{
			"name":        "wrong name",
			"description": "A short description of what this tag is used for.",
			"is_core":     "false",
		}},
	}
	if err := check(state); err == nil || !strings.Contains(err.Error(), "New Tag suffix") {
		t.Fatalf("mismatched attribute check returned %v", err)
	}
}
