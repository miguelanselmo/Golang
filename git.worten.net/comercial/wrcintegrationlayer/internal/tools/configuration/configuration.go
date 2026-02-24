package configuration

// Configurator is the contract to implement configurations
type Configurator interface {
	Int(key string) int
	Bool(key string) bool
	String(key string) string
	StringSlice(key string) []string
	StringMap(key string) map[string]interface{}
}
