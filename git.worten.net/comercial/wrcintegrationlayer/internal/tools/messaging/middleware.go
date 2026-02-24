package kafka

import (
	"context"
	"runtime/debug"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/instrumentation"
	"git.worten.net/fcd/packages/log"
	speedyGonzales "git.worten.net/fcd/packages/speedy-gonzales"
)

func Middleware(handler speedyGonzales.Handler) speedyGonzales.Handler {
	return func(ctx context.Context, messages []*speedyGonzales.Message) (errProcess error) {
		defer func() {
			//runtime.GC() //TODO: parm this
			if p := recover(); p != nil {
				errProcess = log.Error(ctx).Stack(instrumentation.PANIC, "Panic: %v. Stack: %s", p, string(debug.Stack()))
				defer panic(errProcess)
			} else if errProcess != nil {
				log.Error(ctx).WithError(errProcess).Stack(instrumentation.ERROR_CONSUMER, "Erro to consume")
			}
		}()

		errProcess = handler(ctx, messages)
		return
	}
}
