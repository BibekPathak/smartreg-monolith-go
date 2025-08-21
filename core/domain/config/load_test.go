package config_test

import (
	"os"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
)

func TestMain(m *testing.M) {
	// setup here
	m.Run()
	// teardown here
}

func TestConfigLoads(t *testing.T) {
	smartregProperties, err := config.LoadConfig()
	if err != nil {
		t.Error("could not load smartreg properties")
	}

	if smartregProperties == nil {
		t.Error("smartregProperties cannot be nil")
	}
}

func TestDefaultConfigValue(t *testing.T) {
	smartregProperties, err := config.LoadConfig()
	if err != nil {
		t.Error("could not load smartreg properties")
	}

	expectedSecurityAdapter := config.JWT

	if smartregProperties.Security.Adapter != expectedSecurityAdapter {
		t.Errorf("Expected smartregProperties.Security.Adapter to be equal to %s. Found - %s", expectedSecurityAdapter, smartregProperties.Security.Adapter)
	}
}

func TestConfigEnvVarOverride(t *testing.T) {
	expectedSecurityAdapter := config.SAML
	os.Setenv("SMARTREG_SECURITY_ADAPTER", string(expectedSecurityAdapter))

	smartregProperties, err := config.LoadConfig()
	if err != nil {
		t.Error("could not load smartreg properties")
	}

	if smartregProperties.Security.Adapter != expectedSecurityAdapter {
		t.Errorf("Expected smartregProperties.Security.Adapter to be equal to %s. Found - %s", expectedSecurityAdapter, smartregProperties.Security.Adapter)
	}

	os.Unsetenv("SMARTREG_SECURITY_ADAPTER")
}
