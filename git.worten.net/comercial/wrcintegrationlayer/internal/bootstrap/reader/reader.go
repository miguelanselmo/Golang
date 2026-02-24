package reader

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/core/port"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/flow"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/configuration/client"
	kafka "git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/messaging"
	"git.worten.net/fcd/packages/log"
	"github.com/samber/do"
)

type Reader struct {
	ctx           context.Context
	cancel        context.CancelFunc
	injector      *do.Injector
	signal        chan os.Signal
	readerInbound map[string]readerInbound
}

type readerInbound struct {
	reader   port.Reader
	consumer *kafka.Consumer
}

// Start starts the reader
func (r *Reader) Start() {

	for index := range r.readerInbound {
		readerInbound := r.readerInbound[index]
		handler := kafka.Middleware(readerInbound.reader.Handle)
		readerInbound.consumer.GetConsumer().Consume(kafka.Middleware(handler))
	}

	<-r.signal
	r.cancel()
}

// Wait waits the worker to stop
func (r *Reader) Wait() {
	<-r.signal

	r.finish()
}

func (r Reader) finish() {
	defer close(r.signal)

	r.cancel()

	log.Alarm(r.ctx).Write("Stop application")
}

// New starts new readers with the past information
func New(path string, mode string, readers []string) *Reader {
	ctx, cancel := context.WithCancel(context.Background())

	r := &Reader{ctx: ctx, cancel: cancel, injector: do.New()}

	config, err := client.NewConfigurations(path)
	if err != nil {
		panic(err)
	}

	readerPack := flow.NewReaderFlow(config)

	err = readerPack.RegistryTools(r.ctx, r.injector) // Instanciar base de dados
	if err != nil {
		panic(err)
	}

	r.readerInbound = make(map[string]readerInbound)

	for _, reader := range readers {
		readerPack.RegistryInboundDependecies(r.ctx, config, r.injector) // Mapeamentos/ Repositórios, etc

		consumer, err := kafka.NewConsumer(r.ctx, config, reader)
		if err != nil {
			panic(err)
		}

		fmt.Println(consumer)

		r.readerInbound[reader] = readerInbound{
			reader:   readerPack.BuildInbound(r.injector, reader), // Devolve um novo inbound (leva o serviço e este leva o repositório)
			consumer: consumer,
		}

	}

	r.signal = make(chan os.Signal)
	signal.Notify(r.signal, os.Interrupt)

	return r
}
