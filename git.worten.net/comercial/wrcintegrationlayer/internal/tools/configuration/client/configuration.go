package client

import (
	"io/ioutil"
	"os"
	"strings"
	"time"

	"go.worten.net/digital/packages/config"
)

// ConfigurationClient allows the configuration of the system
type ConfigurationClient struct {
	client  *config.Client
	profile string
}

// StringMap returns a string map configuration.
func (c ConfigurationClient) StringMap(key string) map[string]interface{} {
	result := c.client.StringMap(key)

	return result
}

// Int returns a int configuration.
func (c ConfigurationClient) Int(key string) int {
	result := c.client.Int(key)

	return result
}

// Bool returns a bool configuration.
func (c ConfigurationClient) Bool(key string) bool {
	result := c.client.Bool(key)

	return result
}

// String returns a string configuration.
func (c ConfigurationClient) String(key string) string {
	result := c.client.String(key)
	if result != "env" && strings.HasPrefix(result, "env") {
		result = result[4:]
		result = os.Getenv(result)
	}

	return result
}

// StringSlice returns a string configuration
func (c ConfigurationClient) StringSlice(key string) []string {
	results := c.client.StringSlice(key)

	for i := range results {
		if results[i] != "env" && strings.HasPrefix(results[i], "env") {
			results[i] = results[i][4:]
			results[i] = os.Getenv(results[i])
		}
	}
	return results
}

// Duration returns a time duration configuration value for the given key
func (c ConfigurationClient) Duration(key string, defValue time.Duration) time.Duration {
	result, err := time.ParseDuration(c.client.String(key))
	if err != nil {
		result = defValue
	}

	return result
}

// NewConfigurations returns configurations.
func NewConfigurations(path string) (c ConfigurationClient, err error) {
	c.profile = os.Getenv("ENV")

	rawBasePayload, err := ioutil.ReadFile(path) // nolint: gosec
	if err != nil {
		return c, err
	}

	c.client, err = newConfiguration(string(rawBasePayload), c.profile)
	if err != nil {
		return c, err
	}
	return
}

func newConfiguration(rawPayload, profile string) (*config.Client, error) {
	cfg, err := config.NewClient(
		config.ClientConfig{
			Payload:       rawPayload,
			Format:        "toml",
			Order:         []string{"environment"},
			ActiveProfile: profile,
			Profile: map[string]map[string]string{
				"local": {"environment": "local"},
				"dev":   {"environment": "dev"},
				"prd":   {"environment": "prd"},
			},
		})
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
