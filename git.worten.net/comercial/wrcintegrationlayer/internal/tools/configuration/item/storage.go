package item

import (
	"fmt"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration"
)

// Storage contains the internal db storage information.
type Storage struct {
	Address  string
	Port     string
	Database string
	User     string
	Password string
	//CertPath string
}

// ReadStorage returns storage configurations.
func ReadStorage(c configuration.Configurator, storage string) Storage {
	return Storage{
		Address:  c.String(fmt.Sprintf("storage.%s.addr", storage)),
		Port:     c.String(fmt.Sprintf("storage.%s.port", storage)),
		Database: c.String(fmt.Sprintf("storage.%s.database", storage)),
		User:     c.String(fmt.Sprintf("storage.%s.user", storage)),
		Password: c.String(fmt.Sprintf("storage.%s.password", storage)),
		//CertPath: c.String(fmt.Sprintf("storage.%s.cert_path", storage)),
	}
}
