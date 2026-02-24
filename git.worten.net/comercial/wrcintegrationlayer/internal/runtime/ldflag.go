package runtime

import "context"

var version string

// GetVersion returns version
func GetVersion(_ context.Context) string {
	return version
}
