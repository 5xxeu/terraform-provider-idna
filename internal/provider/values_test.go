package provider

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Terraform and OpenTofu do not call a function on a value that is not known yet: the
// name is converted, or rejected, when the value is known
func TestFunctionUnknownValue(t *testing.T) {
	config := func(name string) string {
		return `
resource "terraform_data" "name" { input = "` + name + `" }
output "ascii" { value = provider::idna::to_ascii(terraform_data.name.output) }
`
	}
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_7_0)},
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("münchen.de"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("ascii", knownvalue.StringExact("xn--mnchen-3ya.de")),
				},
			},
			{
				Config:      config("a b.de"),
				ExpectError: regexp.MustCompile(`not\s+allowed\s+in\s+a\s+DNS\s+name`),
			},
		},
	})
}

func TestFunctionNullValue(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_7_0)},
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `output "x" { value = provider::idna::to_ascii(null) }`,
			ExpectError: regexp.MustCompile(`(?i)null`),
		}},
	})
}

// The diagnostic of a sensitive argument does not show the value. It comes from the
// environment, so it is not a part of the configuration that Terraform quotes
func TestFunctionSensitiveValue(t *testing.T) {
	t.Setenv("TF_VAR_name", "private-origin bad.example")
	var diagnostic string
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_7_0)},
		ProtoV6ProviderFactories: factories,
		ErrorCheck: func(err error) error {
			diagnostic = err.Error()
			return nil
		},
		Steps: []resource.TestStep{{
			Config: `
variable "name" {
  type      = string
  sensitive = true
}
output "x" {
  value     = provider::idna::to_ascii(var.name)
  sensitive = true
}
`,
		}},
	})
	if !strings.Contains(diagnostic, "label 1 of 2") {
		t.Fatalf("no diagnostic about the label: %q", diagnostic)
	}
	if strings.Contains(diagnostic, "private-origin") {
		t.Errorf("the diagnostic shows the sensitive value: %q", diagnostic)
	}
}
