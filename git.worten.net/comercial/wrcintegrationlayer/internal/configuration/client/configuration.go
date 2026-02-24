package client

import (
	"io/ioutil"
	"os"
	"strings"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/errors"
	"go.worten.net/digital/packages/config"
)

// ConfigurationClient allows the configuration of the system
type ConfigurationClient struct {
	client  *config.Client
	profile string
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

// StringSlice returns a string slice configuration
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

// StringMap returns a string map configuration
func (c ConfigurationClient) StringMap(key string) map[string]interface{} {
	return c.client.StringMap(key)
}

// Int returns a int configuration
func (c ConfigurationClient) Int(key string) int {
	return c.client.Int(key)
}

// NewConfigurations returns configurations.
func NewConfigurations(path string) (c ConfigurationClient, err error) {
	c.profile = os.Getenv("ENV")
	if c.profile == "" {
		c.profile = "local"
	}

	rawBasePayload, err := ioutil.ReadFile(path) // nolint: gosec
	if err != nil {
		return c, errors.Wrapf(err, "open file '%s' error", path)
	}

	c.client, err = newConfiguration(string(rawBasePayload), c.profile)
	if err != nil {
		return c, errors.Wrap(err, "error reading configurations")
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
				"pp":    {"environment": "pp"},
				"prd":   {"environment": "prd"},
			},
		})
	if err != nil {
		return nil, errors.Wrap(err, "error read configuration")
	}
	return cfg, nil
}
