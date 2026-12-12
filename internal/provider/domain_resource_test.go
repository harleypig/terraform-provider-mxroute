package provider

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// maintainerZones are the DNS zones behind the maintainer's live MXroute
// account. A test domain at or under one of them is refused unless it is an
// ephemeral e2e name (e2eDomainRE). Any other name passes, so a contributor
// can run the suite against a throwaway domain on their own account.
var maintainerZones = []string{"harleypig.com", "harleypig.dev", "harleydev.com"}

// e2eDomainRE matches e2e-<run>.harleydev.com, or a name under one: the only
// names in the maintainer's zones the suite may create and destroy.
var e2eDomainRE = regexp.MustCompile(
	`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)*e2e-[a-z0-9]([a-z0-9-]*[a-z0-9])?\.harleydev\.com$`)

// testDomainAllowed reports whether the acceptance suite may target domain.
func testDomainAllowed(domain string) bool {
	// Case and a trailing dot do not change which zone a name is in, so a
	// live name cannot pass by being spelled differently.
	name := strings.TrimSuffix(strings.ToLower(domain), ".")

	for _, zone := range maintainerZones {
		if name == zone || strings.HasSuffix(name, "."+zone) {
			return e2eDomainRE.MatchString(domain)
		}
	}

	return true
}

// testAccDomainFromEnv returns the domain named by the environment variable
// key. It skips the test when the variable is unset, and fails it when the
// name is one the suite must never touch.
func testAccDomainFromEnv(t *testing.T, key, skipMsg string) string {
	t.Helper()

	domain := os.Getenv(key)
	if domain == "" {
		t.Skip(skipMsg)
	}

	if !testDomainAllowed(domain) {
		t.Fatalf("%s=%q is a live name; in the maintainer's zones only e2e-<run>.harleydev.com names are test domains", key, domain)
	}

	return domain
}

// testAccTestDomain returns the throwaway domain acceptance tests may create
// and destroy.
func testAccTestDomain(t *testing.T) string {
	t.Helper()

	return testAccDomainFromEnv(t, "MXROUTE_TEST_DOMAIN",
		"MXROUTE_TEST_DOMAIN not set; skipping domain acceptance test")
}

// testAccUnverifiedDomain returns a domain that is NOT ownership-verified on the
// account, for the negative "verification required" test. It is a separate knob
// from testAccTestDomain because that one is verified (adds succeed): here we
// need one deliberately left unverified.
func testAccUnverifiedDomain(t *testing.T) string {
	t.Helper()

	return testAccDomainFromEnv(t, "MXROUTE_TEST_UNVERIFIED_DOMAIN",
		"MXROUTE_TEST_UNVERIFIED_DOMAIN not set; skipping unverified-domain 422 test")
}

// testAccCheckDomainDestroy confirms the domain is gone after the test.
func testAccCheckDomainDestroy(t *testing.T, domain string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		return checkGoneSingle[Domain](t, "/domains/"+domain, fmt.Sprintf("domain %q", domain))
	}
}

func TestAccDomainResource(t *testing.T) {
	domain := testAccTestDomain(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDomainDestroy(t, domain),
		Steps: []resource.TestStep{
			{
				Config: testAccDomainResourceConfig(domain),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_domain.test", "id", domain),
					resource.TestCheckResourceAttrSet("mxroute_domain.test", "mail_hosting"),
				),
			},
			{
				Config: testAccDomainResourceConfigMailHosting(domain, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "false"),
				),
			},
			{
				ResourceName:      "mxroute_domain.test",
				ImportState:       true,
				ImportStateId:     domain,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccDomainResource_unverified422 asserts that adding an UNVERIFIED domain
// fails with MXroute's HTTP 422 "Domain verification required". This is the
// negative path native `terraform test` can't express — its expect_failures
// catches only condition/validation failures, not a provider apply-error — so
// it lives here as scenario 6 of harleydev's e2e/mxroute.md, rerouted to Go.
func TestAccDomainResource_unverified422(t *testing.T) {
	domain := testAccUnverifiedDomain(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDomainDestroy(t, domain),
		Steps: []resource.TestStep{
			{
				Config:      testAccDomainResourceConfig(domain),
				ExpectError: regexp.MustCompile(`(?i)verification required`),
			},
		},
	})
}

func testAccDomainResourceConfig(domain string) string {
	return fmt.Sprintf(`
resource "mxroute_domain" "test" {
  domain = %[1]q
}
`, domain)
}

func testAccDomainResourceConfigMailHosting(domain string, mailHosting bool) string {
	return fmt.Sprintf(`
resource "mxroute_domain" "test" {
  domain       = %[1]q
  mail_hosting = %[2]t
}
`, domain, mailHosting)
}
