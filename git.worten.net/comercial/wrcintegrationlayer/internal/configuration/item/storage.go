package item

import (
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/configuration"
)

// Storage contains the internal db storage information.
type Storage struct {
	Address  string
	Port     int
	Database string
	User     string
	Password string
	Name     string
}

// ReadStorage returns storage configurations.
func ReadStorage(c configuration.Configurator) Storage {
	return Storage{
		Address:  c.String("oracle.addrOracle"),
		Port:     c.Int("oracle.portOracle"),
		Database: c.String("oracle.databaseOracle"),
		User:     c.String("oracle.userOracle"),
		Password: c.String("oracle.passwordOracle"),
		Name:     c.String("oracle.name"),
	}
}
