package config

import (
	"bytes"
	"fmt"
	"os"
	"regexp"

	"github.com/smarbltech/smartreg-monolith-go/core/resources"
	"github.com/spf13/viper"
)

// Regex for ${VAR:default}
var varDefaultPattern = regexp.MustCompile(`\$\{([^:}]+):([^}]+)\}`)

// Find all the strings that match the above pattern and split into VAR and default
// If the env var named VAR is set then replace the string with value of the env var
// Else replace with the default value
func substituteDefaults(s string) string {
	return varDefaultPattern.ReplaceAllStringFunc(s, func(m string) string {
		matches := varDefaultPattern.FindStringSubmatch(m)
		key := matches[1]
		def := matches[2]
		if val, ok := os.LookupEnv(key); ok && val != "" {
			return val
		}
		return def
	})
}

// Read smartreg.yml and return SmartregProperties struct with properties set
func LoadConfig() (*SmartregProperties, error) {
	// Read embedded YAML
	content, err := resources.GetResource("smartreg.yml")
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %v", err)
	}

	// First handle ${VAR:default} substitutions
	parsedConfig := substituteDefaults(string(content))

	// Load into Viper
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader([]byte(parsedConfig))); err != nil {
		return nil, fmt.Errorf("error loading config into viper: %w", err)
	}

	// Unmarshal into struct
	var cfg SmartregProperties
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	return &cfg, nil
}
