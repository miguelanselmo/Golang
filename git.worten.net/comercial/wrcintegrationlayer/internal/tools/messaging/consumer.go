package kafka

import (
	"context"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration/item"
	"git.worten.net/fcd/packages/log"
	speedyGonzales "git.worten.net/fcd/packages/speedy-gonzales"
)

// Consumer is the struct to work with Consumer
type Consumer struct {
	name     string
	topic    string
	consumer speedyGonzales.Consumer
	user     string
	pwd      string
}

// GetName returns the name of consumer
func (r Consumer) GetName() string {
	return r.name
}

// GetTopic returns the name of topic
func (r Consumer) GetTopic() string {
	return r.topic
}

// GetConsumer returns the consumer to run
func (r Consumer) GetConsumer() speedyGonzales.Consumer {
	return r.consumer
}

//NewConsumer congis the consumer
func NewConsumer(ctx context.Context, config configuration.Configurator, topicName string) (c *Consumer, err error) {
	topicConfig, err := item.ReadTopic(config, "topics", topicName)
	if err != nil {
		return nil, err
	}

	c = &Consumer{
		name:  topicConfig.Name,
		topic: topicConfig.Topic,
		user:  topicConfig.User,
		pwd:   topicConfig.Pwd,
	}

	c.consumer, err = speedyGonzales.NewConsumer(ctx, speedyGonzales.ConsumerConfig{
		BootstrapServers: topicConfig.Endpoints,
		GroupId:          topicConfig.Name,
		User:             topicConfig.User,
		Password:         topicConfig.Pwd,
		Topic:            topicConfig.Topic,
		BatchSize:        topicConfig.BatchSize,
		FlushAfter:       topicConfig.FlushAfter,
		EverFlushAfter:   true,
	})

	if err != nil {
		return nil, err
	}

	log.Info(ctx).WithDetails(log.NewDetail("topic", topicConfig.Topic)).Write("started consumer")

	return
}
