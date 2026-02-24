package item

import (
	"fmt"
	"time"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration"
)

// Topic contains the internal topic information.
type Topic struct {
	Name        string
	Topic       string
	Compression bool
	Endpoints   []string
	BatchSize   int
	FlushAfter  time.Duration
	User        string
	Pwd         string
	NoHeaders   bool
}

// ReadTopic returns topics configurations.
func ReadTopic(c configuration.Configurator, prefix, topic string) (topics Topic, err error) {
	flushAfter, err := time.ParseDuration(c.String(fmt.Sprintf("%s.%s.flush_after", prefix, topic)))
	if err != nil {
		return Topic{}, err
	}

	return Topic{
		Name:        c.String(fmt.Sprintf("%s.%s.name", prefix, topic)),
		Topic:       c.String(fmt.Sprintf("%s.%s.topic", prefix, topic)),
		Compression: c.Bool(fmt.Sprintf("%s.%s.compression", prefix, topic)),
		Endpoints:   c.StringSlice(fmt.Sprintf("%s.%s.endpoints", prefix, topic)),
		BatchSize:   c.Int(fmt.Sprintf("%s.%s.batch_size", prefix, topic)),
		FlushAfter:  flushAfter,
		User:        c.String(fmt.Sprintf("%s.%s.user", prefix, topic)),
		Pwd:         c.String(fmt.Sprintf("%s.%s.pwd", prefix, topic)),
	}, nil
}
