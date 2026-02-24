package item

import (
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/configuration"
)

// Topic contains the internal topic information.
type Topic struct {
	Name      string
	Topic     string
	Endpoints []string
	User      string
	Password  string
}

// ReadTopic returns topic configurations.
func ReadTopic(c configuration.Configurator) Topic {
	return Topic{
		Name:      c.String("worker.name"),
		Topic:     c.String("worker.topic"),
		Endpoints: c.StringSlice("worker.endpoints"),
		User:      c.String("worker.user"),
		Password:  c.String("worker.password"),
	}
}
