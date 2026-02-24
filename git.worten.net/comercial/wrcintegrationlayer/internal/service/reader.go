package service

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/configuration/item"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"

	wrcsalesordero3 "git.worten.net/digital/backend/wrcintegrationlayer/internal/domain/wrcsalesordero3"
	wrcsalespostransactions "git.worten.net/digital/backend/wrcintegrationlayer/internal/domain/wrcsalespostransactions"
	oracle "git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/database"

	repository "git.worten.net/digital/backend/wrcintegrationlayer/internal/repository/oracle"

	envelope "git.worten.net/wise/message-envelope"
	"git.worten.net/wise/messaging/v5"
	JSONlog "go.worten.net/digital/packages/json-log"
)

var count, countST int = 0, 0
var CountCons, CountConsST int = 0, 0

// ReadMsg function
// func ReadMsg(configConsumer item.Topic, databaseOracle item.Storage) {
func ReadMsg(configConsumer item.Topic, client oracle.SqlDB) {
	count++
	logger, err := util.NewLog()
	if err != nil {
		panic(err)
	}

	// FIXME: stupid code to avoid problems with log!!!
	level := JSONlog.InfoLevel
	if strings.ToLower(os.Getenv("env")) == "prd" || strings.ToLower(os.Getenv("ENV")) == "prd" {
		level = JSONlog.ErrorLevel
	}

	consumer, err := messaging.NewConsumer(messaging.ConsumerConfig{
		Type:             messaging.TypeKafka,
		CompressEnvelope: true,
		Topic:            configConsumer.Topic,
		Name:             configConsumer.Name,
		Endpoints:        configConsumer.Endpoints,
		Logger:           JSONlog.New(JSONlog.Conf{Level: level, Writer: os.Stdout}),
		User:             configConsumer.User,
		Password:         configConsumer.Password,
	})
	logger.Debug("Criei consumer " + strconv.Itoa(count))

	if err != nil {
		logger.Error("Erro ao criar consumer " + strconv.Itoa(count))
		logger.Error(err.Error())
		panic(err)
	}

	salesOrderRep := repository.NewWrcSalesOrderO3(client.DB)

	ctx := context.Background()
	logger.Debug("Chamada do Consumer " + strconv.Itoa(count))
	// countCons = 0
	dateInit := "2022-01-31"
	err = consumer.Consume(ctx, func(ctx context.Context, message envelope.Message) error {
		datePubl := message.PublishedAt.UTC().Format("2006-01-02")
		filtroData := dateInit <= datePubl
		logger.Debug("Filtro Data [" + strconv.FormatBool(filtroData) + " ] Data Corte [ " + dateInit + " ] | Data Publicacao [ " + datePubl + " ] MessageID [" + string(message.ID) + " ] OffSet [" + strconv.FormatUint(message.Stream.Offset, 10) + "]")
		if filtroData &&
			(message.Stream.Intent == "item_paid" || message.Stream.Intent == "item_cancelled" || message.Stream.Intent == "item_returned") {
			// || message.Stream.Intent == "order_payment_captured" {
			var salesOrder wrcsalesordero3.SalesOrderO3
			err = json.Unmarshal(message.Payload.Raw, &salesOrder)
			if err != nil {
				return err
			}
			salesOrder.MessageID = string(message.ID)
			salesOrder.ProcessItems()
			if len(salesOrder.ProcessedItems) > 0 {
				err := salesOrderRep.Insert(ctx, salesOrder)
				if err != nil {
					logger.WithError(err).Error("Falha ao inserir msg : " + string(message.ID))
					return err
				}
			}
			logger.Info("msg [" + strconv.Itoa(CountCons) + "] Intent [" + message.Stream.Intent + "] processada | ID -> " + string(message.ID))
		}
		// logger.Info("msg lidas [" + strconv.Itoa(CountCons) + "]")
		CountCons++
		return nil
	})
	logger.Debug("Sai do Consumer " + strconv.Itoa(count))
	if err != nil {
		logger.Error(err.Error())
		panic(err)
	}

	logger.Debug("finalizando cron sem erro")
}

//Function ReadSTMsg consume the WOSA messages and makes the insert in the oracle database
func ReadSTMsg(configConsumer item.Topic, client oracle.SqlDB) {
	count++
	logger, err := util.NewLog()
	if err != nil {
		panic(err)
	}

	level := JSONlog.InfoLevel
	if strings.ToLower(os.Getenv("env")) == "prd" || strings.ToLower(os.Getenv("ENV")) == "prd" {
		level = JSONlog.ErrorLevel
	}

	consumer, err := messaging.NewConsumer(messaging.ConsumerConfig{
		Type:             messaging.TypeKafka,
		CompressEnvelope: true,
		Topic:            configConsumer.Topic,
		Name:             configConsumer.Name,
		Endpoints:        configConsumer.Endpoints,
		Logger:           JSONlog.New(JSONlog.Conf{Level: level, Writer: os.Stdout}),
		User:             configConsumer.User,
		Password:         configConsumer.Password,
	})

	logger.WithDetails(
		JSONlog.NewDetail("Consumer_Created", strconv.Itoa(countST)),
	)

	if err != nil {
		logger.Error("Erro ao criar consumer " + strconv.Itoa(countST))
		logger.Error(err.Error())
		panic(err)
	}

	salesTransactionRep := repository.NewWrcSalesPosTransactions(client.DB)

	ctx := context.Background()

	logger.WithDetails(
		JSONlog.NewDetail("Calling_consumer ", strconv.Itoa(countST)),
	)

	dateInit := "2021-06-20"

	err = consumer.Consume(ctx, func(ctx context.Context, message envelope.Message) error {

		datePubl := message.PublishedAt.UTC().Format("2006-01-02")

		logger.WithDetails(
			JSONlog.NewDetail("Cort_date", dateInit),
			JSONlog.NewDetail("Pub_date", datePubl),
			JSONlog.NewDetail("MessageID", string(message.ID)),
			JSONlog.NewDetail("OffSet", strconv.FormatUint(message.Stream.Offset, 10)),
		).Debug("Message Consumed")

		var salesTransaction wrcsalespostransactions.SalesPosTransactions

		err = json.Unmarshal(message.Payload.Raw, &salesTransaction)
		if err != nil {
			return err
		}

		salesTransaction.MessageID = string(message.ID)

		salesTransaction.ProcessProducts()

		if len(salesTransaction.ProcessedProducts) > 0 {
			err := salesTransactionRep.Insert(ctx, salesTransaction)
			if err != nil {
				logger.WithError(err).Error("Error inserting msg : " + string(message.ID))
				return err
			}
		}

		logger.WithDetails(
			JSONlog.NewDetail("msg", strconv.Itoa(CountConsST)),
			JSONlog.NewDetail("Processed_Intent", message.Stream.Intent),
			JSONlog.NewDetail("ID", string(message.ID)),
		).Debug("Message was processed and inserted in the database")

		CountConsST++
		return nil
	})

	logger.Debug("Leaving the consumer " + strconv.Itoa(countST))
	if err != nil {
		logger.Error(err.Error())

		panic(err)
	}
	logger.Debug("Finishing cron without errors")
}
