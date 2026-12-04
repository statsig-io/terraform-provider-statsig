package tests

import (
	"errors"
	"fmt"
	"os"
	"testing"

	provider "github.com/statsig-io/terraform-provider-statsig/internal"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// checkRecorder lets testify assertions report through the step check's error.
// Reporting only to testing.T fails the test but lets Terraform keep running.
type checkRecorder struct {
	errors []error
}

func (c *checkRecorder) Errorf(format string, args ...interface{}) {
	c.errors = append(c.errors, errors.New(fmt.Sprintf(format, args...)))
}

func (c *checkRecorder) Err() error {
	return errors.Join(c.errors...)
}

func checkStateResource(s *terraform.State, name string) (*terraform.ResourceState, error) {
	if s == nil || s.RootModule() == nil {
		return nil, fmt.Errorf("resource %q not found: missing root module", name)
	}
	rs := s.RootModule().Resources[name]
	if rs == nil || rs.Primary == nil {
		return nil, fmt.Errorf("resource %q not found in state", name)
	}
	return rs, nil
}

func checkStateOutput(s *terraform.State, name string) (*terraform.OutputState, error) {
	if s == nil || s.RootModule() == nil {
		return nil, fmt.Errorf("output %q not found: missing root module", name)
	}
	o := s.RootModule().Outputs[name]
	if o == nil {
		return nil, fmt.Errorf("output %q not found in state", name)
	}
	return o, nil
}

type TestOptions struct {
	isWHN bool
}

func testAccProviders(t *testing.T, opts TestOptions) map[string]func() (tfprotov6.ProviderServer, error) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("live acceptance test requires TF_ACC=1")
	}
	return map[string]func() (tfprotov6.ProviderServer, error){
		"statsig": providerserver.NewProtocol6WithError(
			provider.NewTestProvider(getTestAPIKey(t, opts), getTier(t)),
		),
	}
}

// uniqueSuffix gives the test's resource names a random suffix through the
// "suffix" variable its config declares. The acceptance tests share one Console
// project, so a fixed name collides with a concurrent run, or with a resource a
// failed run left behind.
func uniqueSuffix(t *testing.T) string {
	suffix := acctest.RandString(8)
	t.Setenv("TF_VAR_suffix", suffix)
	return suffix
}

func getTestAPIKey(t *testing.T, opts TestOptions) string {
	var apiKeyEnv string
	if opts.isWHN {
		apiKeyEnv = "statsig_whn_console_key"
	} else {
		apiKeyEnv = "statsig_console_key"
	}

	apiKey, ok := os.LookupEnv(apiKeyEnv)
	if !ok {
		t.Fatalf("%s env var not provided", apiKeyEnv)
	}
	return apiKey
}

func getTier(t *testing.T) provider.ConsoleAPITier {
	tier, ok := os.LookupEnv("TIER")
	if tier == string(provider.ProdTier) || !ok {
		return provider.ProdTier
	}
	if tier == string(provider.StagingTier) {
		return provider.StagingTier
	}
	if tier == string(provider.LatestTier) {
		return provider.LatestTier
	}
	if tier == string(provider.LocalTier) {
		return provider.LocalTier
	}
	t.Fatal("Invalid value provided for TIER env var")
	return provider.ProdTier
}

func testAccExtractResourceAttr(name string, attr string, res *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resource, ok := s.RootModule().Resources[name]
		if !ok || resource == nil {
			return errors.New("resource not found")
		}
		*res = resource.Primary.Attributes[attr]
		return nil
	}
}
