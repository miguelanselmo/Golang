package port

import (
	"context"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/structure"
)

type MetatadaSetter[T StreamTypes] interface {
	SetMetadata(structure.Metadata)
	*T
}

type StreamTypes interface {
	structure.UnifoTransaction
}

type StreamService[T StreamTypes] interface {
	Process(context.Context, []T) error
}

type PersistTypes interface {
	structure.UnifoTransaction
}
