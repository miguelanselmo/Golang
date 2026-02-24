package inbound

import (
	"context"
	"os"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/structure"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/port"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/instrumentation"
	"git.worten.net/fcd/packages/log"
	speedyGonzales "git.worten.net/fcd/packages/speedy-gonzales"
)

type StreamInbound[
	T port.StreamTypes, PT port.MetatadaSetter[T],
] struct {
	service     port.StreamService[T]
	unmarshaler port.Unmarshaler[T]
}

func buildMetadataFromMessage(msg *speedyGonzales.Message) structure.Metadata {
	return structure.Metadata{
		Topic:       *msg.TopicPartition.Topic,
		Partition:   msg.TopicPartition.Partition,
		Offset:      int64(msg.TopicPartition.Offset),
		PublishedAt: msg.WOSA.PublishedAt,
		RequestID:   string(msg.WOSA.Tracing.RequestID),
		TracingID:   string(msg.WOSA.ID),
	}
}

func (s StreamInbound[T, PT]) Handle(ctx context.Context, messages []*speedyGonzales.Message) error {
	var objs []T = make([]T, 0, len(messages))

	for _, msg := range messages {
		var obj T

		if msg.WOSA.Payload.Raw == nil { 
			continue
		}

		err := s.unmarshaler.Unmarshal(msg.WOSA.Payload.Raw, &obj)
		if err != nil {
			if os.Getenv("env") != "prd" {
				log.Error(ctx).WithDetails(log.NewDetail("partition", msg.TopicPartition.Partition), log.NewDetail("offset", msg.TopicPartition.Offset)).WithError(err).Stack(instrumentation.ERROR_CONSUMER, "Erro to consume on stream") //TODO: change
				continue
			}
			return log.Error(ctx).WithDetails(log.NewDetail("partition", msg.TopicPartition.Partition), log.NewDetail("offset", msg.TopicPartition.Offset)).WithError(err).Stack(instrumentation.ERROR_CONSUMER, "Erro to consume on stream")
		}

		p := PT(&obj)
		p.SetMetadata(buildMetadataFromMessage(msg))

		objs = append(objs, obj)
	}

	if len(objs) == 0 {
		return nil
	}

	return s.service.Process(ctx, objs)
}

func NewStreamInbound[
	T port.StreamTypes, PT port.MetatadaSetter[T],
](service port.StreamService[T], unmarshaler port.Unmarshaler[T]) StreamInbound[T, PT] {
	return StreamInbound[T, PT]{
		service:     service,
		unmarshaler: unmarshaler,
	}
}
