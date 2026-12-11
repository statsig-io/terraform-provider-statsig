package statsig

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// useStateForUnknown keeps a computed id known in the plan after create.
// Without it the framework marks an id the config leaves unset as unknown on
// every update, the client sends an empty id, and the request is aimed at the
// collection instead of the resource.
//
// It is applied here rather than in the generated schema so that regenerating
// from the OpenAPI spec does not drop it.
func useStateForUnknown(s schema.Schema, name string) {
	attribute := s.Attributes[name].(schema.StringAttribute)
	attribute.PlanModifiers = append(attribute.PlanModifiers, stringplanmodifier.UseStateForUnknown())
	s.Attributes[name] = attribute
}

// sensitive hides a secret string attribute in plan and apply output. It is
// applied here for the same reason as useStateForUnknown.
func sensitive(s schema.Schema, name string) {
	attribute := s.Attributes[name].(schema.StringAttribute)
	attribute.Sensitive = true
	s.Attributes[name] = attribute
}
