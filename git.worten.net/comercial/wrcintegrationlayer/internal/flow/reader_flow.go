package flow

import (
	"context"
	"fmt"
	"strconv"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/adapter/inbound"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/algorithm/json"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/enum"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/port"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/structure"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration/client"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration/item"
	oracle "git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/database"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
	"github.com/samber/do"
)

type ReaderFlow struct {
	config configuration.Configurator
}

func (f ReaderFlow) RegistryTools(ctx context.Context, injector *do.Injector) error {
	storage := item.ReadStorage(f.config, "oracle")

	intPort, _ := strconv.Atoi(storage.Port)

	conf := oracle.ClientConfig{

		User:     storage.User,
		Password: storage.Password,
		Addr:     storage.Address,
		Port:     intPort,
		Database: storage.Database,
	}
	db, err := oracle.NewSqlDB(conf)
	if err != nil {
		return err
	}

	do.ProvideValue(injector, db)

	return nil
}

func (ReaderFlow) RegistryInboundDependecies(ctx context.Context, config client.ConfigurationClient, injector *do.Injector) {

	// TODO:Mapeamento da mensagem para estrutura
	// TODO:Repositório
}

func (ReaderFlow) BuildInbound(injector *do.Injector, reader string) port.Reader {
	switch {
	case reader == enum.ReaderUnifoSalesTransaction:
		return inbound.NewStreamInbound[structure.UnifoTransaction](do.MustInvokeNamed[port.StreamService[structure.UnifoTransaction]](injector, util.BuildDependecyName(reader, enum.DependecyServiceStream)), json.NewDefaultUnmarshaler[structure.UnifoTransaction]())
	default:
		panic(fmt.Errorf("Invalid source reader."))
	}
}

func NewReaderFlow(config configuration.Configurator) ReaderFlow {
	return ReaderFlow{
		config: config,
	}
}
