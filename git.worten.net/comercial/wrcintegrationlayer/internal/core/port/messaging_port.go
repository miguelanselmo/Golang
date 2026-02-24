package port

import (
	"context"

	"git.worten.net/fcd/packages/speedy-gonzales"
)

type Reader interface {
	Handle(context.Context, []*speedyGonzales.Message) error
}
