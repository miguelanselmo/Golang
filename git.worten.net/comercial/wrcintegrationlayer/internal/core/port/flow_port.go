package port

import (
	"context"
	"github.com/samber/do"
)

type Flow interface {
	RegistryTools(context.Context, *do.Injector) error
	RegistryInboundDependecies(*do.Injector, string)
	BuildInbound(*do.Injector, string) Reader
}
