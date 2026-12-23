package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var (
	providerConfig = fmt.Sprintf(`
		provider "trocco" {
		  dev_base_url = "%s"
		}
	`, os.Getenv("TROCCO_TEST_URL"))

	testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
		"trocco": providerserver.NewProtocol6WithError(New("test")()),
	}
)

// testResourceIDOverride maps a resource ID hard-coded in the test
// configurations to the environment variable that can replace it.
type testResourceIDOverride struct {
	attribute string
	defaultID string
	envVar    string
}

// testResourceIDOverrides lists the resource IDs that the test configurations
// refer to without creating them. They belong to a specific TROCCO account, so
// they have to be replaced to run the acceptance tests against another
// environment. Each entry falls back to the ID written in the configurations,
// which keeps the tests running against the current account when no
// environment variable is set.
var testResourceIDOverrides = []testResourceIDOverride{
	{"user_id", "10626", "TROCCO_TEST_USER_ID"},
	{"user_id", "10652", "TROCCO_TEST_USER_ID_2"},
	{"user_id", "10653", "TROCCO_TEST_USER_ID_3"},
	{"hubspot_connection_id", "388", "TROCCO_TEST_HUBSPOT_CONNECTION_ID"},
	{"yahoo_ads_api_connection_id", "540", "TROCCO_TEST_YAHOO_ADS_API_CONNECTION_ID"},
	{"google_ads_connection_id", "794", "TROCCO_TEST_GOOGLE_ADS_CONNECTION_ID"},
	{"facebook_ads_insights_connection_id", "922", "TROCCO_TEST_FACEBOOK_ADS_INSIGHTS_CONNECTION_ID"},
	{"redshift_connection_id", "301", "TROCCO_TEST_REDSHIFT_CONNECTION_ID"},
	{"connection_id", "256", "TROCCO_TEST_REDSHIFT_DATA_CHECK_CONNECTION_ID"},
}

// testResourceIDAssignment matches an attribute assigned a numeric ID in a
// Terraform configuration, such as `user_id = 10626`. The attribute name is
// part of the pattern so that, for example, connection_id = 256 is not
// confused with redshift_connection_id = 256.
var testResourceIDAssignment = regexp.MustCompile(`\b(\w+)(\s*=\s*)(\d+)\b`)

// testResourceID returns the ID the tests have to refer to for the given
// environment variable: its value when it is set, and the ID written in the
// test configurations otherwise. Both the replacement below and the checks
// comparing an attribute against one of these IDs go through it, so that they
// agree on the account the tests run against.
func testResourceID(envVar string) string {
	for _, o := range testResourceIDOverrides {
		if o.envVar != envVar {
			continue
		}
		if id := os.Getenv(envVar); id != "" {
			return id
		}
		return o.defaultID
	}
	panic("no test resource ID is registered for " + envVar)
}

// ReplaceTestResourceIDs rewrites the resource IDs in a Terraform
// configuration with the ones given through the environment variables listed
// in testResourceIDOverrides. A configuration is returned unchanged when none
// of the variables is set. Every assignment is examined once against the
// configuration as it was given, so a replaced ID is never replaced again by
// another entry whose default it happens to equal.
func ReplaceTestResourceIDs(config string) string {
	return testResourceIDAssignment.ReplaceAllStringFunc(config, func(assignment string) string {
		parts := testResourceIDAssignment.FindStringSubmatch(assignment)
		attribute, separator, id := parts[1], parts[2], parts[3]

		for _, o := range testResourceIDOverrides {
			if o.attribute != attribute || o.defaultID != id {
				continue
			}
			return attribute + separator + testResourceID(o.envVar)
		}
		return assignment
	})
}

// clearTestResourceIDEnv removes the override variables from the environment,
// so that a subtest sees the same configuration whether or not the environment
// running the tests has them set. The values are restored when the subtest
// ends.
func clearTestResourceIDEnv(t *testing.T) {
	t.Helper()

	for _, o := range testResourceIDOverrides {
		t.Setenv(o.envVar, "")
	}
}

func TestReplaceTestResourceIDs(t *testing.T) {
	config := `
	  user_id = 10626
	  user_id = 10652
	  connection_id = 256
	  redshift_connection_id = 301
	  port = 10626
	`

	t.Run("keeps the configuration as it is when no environment variable is set", func(t *testing.T) {
		clearTestResourceIDEnv(t)

		if got := ReplaceTestResourceIDs(config); got != config {
			t.Errorf("expected the configuration to be unchanged, got:\n%s", got)
		}
	})

	t.Run("keeps the configuration as it is when the ID is the default one", func(t *testing.T) {
		clearTestResourceIDEnv(t)
		t.Setenv("TROCCO_TEST_USER_ID", "10626")

		if got := ReplaceTestResourceIDs(config); got != config {
			t.Errorf("expected the configuration to be unchanged, got:\n%s", got)
		}
	})

	t.Run("replaces only the IDs the environment variables refer to", func(t *testing.T) {
		clearTestResourceIDEnv(t)
		t.Setenv("TROCCO_TEST_USER_ID", "111")
		t.Setenv("TROCCO_TEST_REDSHIFT_DATA_CHECK_CONNECTION_ID", "999")

		got := ReplaceTestResourceIDs(config)

		for _, want := range []string{"user_id = 111", "connection_id = 999"} {
			if !strings.Contains(got, want) {
				t.Errorf("expected %q in:\n%s", want, got)
			}
		}
		// The other IDs have no environment variable set.
		for _, want := range []string{"user_id = 10652", "redshift_connection_id = 301"} {
			if !strings.Contains(got, want) {
				t.Errorf("expected %q to be left as it is, got:\n%s", want, got)
			}
		}
		// An attribute with another name keeps its value even when the value
		// itself matches, and redshift_connection_id is not mistaken for
		// connection_id.
		if !strings.Contains(got, "port = 10626") {
			t.Errorf("expected port to be left as it is, got:\n%s", got)
		}
		if strings.Contains(got, "redshift_connection_id = 999") {
			t.Errorf("expected redshift_connection_id to be left as it is, got:\n%s", got)
		}
	})

	t.Run("leaves a replaced ID alone when it is another entry's default", func(t *testing.T) {
		clearTestResourceIDEnv(t)
		// 10652 is the default of TROCCO_TEST_USER_ID_2, so a second pass
		// would rewrite the user_id replaced here.
		t.Setenv("TROCCO_TEST_USER_ID", "10652")
		t.Setenv("TROCCO_TEST_USER_ID_2", "20000")

		got := ReplaceTestResourceIDs(config)

		if strings.Count(got, "user_id = 10652") != 1 {
			t.Errorf("expected user_id = 10626 to become 10652 and stay there, got:\n%s", got)
		}
		if !strings.Contains(got, "user_id = 20000") {
			t.Errorf("expected user_id = 10652 to become 20000, got:\n%s", got)
		}
	})

	t.Run("reports the ID the tests have to compare against", func(t *testing.T) {
		clearTestResourceIDEnv(t)

		if got := testResourceID("TROCCO_TEST_HUBSPOT_CONNECTION_ID"); got != "388" {
			t.Errorf("expected the ID written in the configurations, got %q", got)
		}

		t.Setenv("TROCCO_TEST_HUBSPOT_CONNECTION_ID", "777")

		if got := testResourceID("TROCCO_TEST_HUBSPOT_CONNECTION_ID"); got != "777" {
			t.Errorf("expected the ID the environment variable holds, got %q", got)
		}
	})
}

// LoadTextFile reads a file from the filesystem and returns its content as a string.
func LoadTextFile(filePath string) string {
	// Validate that the file path is within the testdata directory
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, "testdata/") {
		panic("Invalid file path: only testdata/ files are allowed")
	}

	content, err := os.ReadFile(filePath) // #nosec G304 - Path validated above
	if err != nil {
		panic("Error loading file: " + err.Error())
	}
	return ReplaceTestResourceIDs(string(content))
}
