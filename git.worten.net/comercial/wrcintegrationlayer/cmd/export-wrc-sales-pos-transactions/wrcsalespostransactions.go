package main

import (
	"os"
	"os/signal"
	"strconv"
	"strings"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/configuration/client"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/configuration/item"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/service"
	oracle "git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/database"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
	log "go.worten.net/digital/packages/json-log"
)

func main() {
	logger, err := util.NewLog()
	if err != nil {
		panic(err)
	}
	cc, err := client.NewConfigurations("./config/config_sales_pos_transactions.toml")
	if err != nil {
		logger.Error(err.Error())
		panic(err)
	}
	logger.Debug("Config file opened", cc)

	configConsumer := item.ReadTopic(cc)
	logger.Debug("configConsumer.Name:" + configConsumer.Name)
	logger.Debug("configConsumer.Topic:" + configConsumer.Topic)
	logger.Debug("configConsumer.User:" + configConsumer.User)
	logger.Debug("configConsumer.Endpoints:" + strings.Join(configConsumer.Endpoints, ""))

	databaseOracle := item.ReadStorage(cc)
	logger.Debug(databaseOracle.Address)

	clientConfig := oracle.ClientConfig{
		User:     databaseOracle.User,
		Password: databaseOracle.Password,
		Addr:     databaseOracle.Address,
		Port:     databaseOracle.Port,
		Database: databaseOracle.Database}

	client, err := oracle.NewSqlDB(clientConfig)
	if err != nil {
		logger.Error("Error creating the connection")
		panic(err)
	}
	defer client.Close()
	logger.Info("Connection created")

	service.ReadSTMsg(configConsumer, client)
	logger.WithDetails(
		log.NewDetail("Messages", strconv.Itoa(service.CountCons)),
	)
	s := make(chan os.Signal)
	signal.Notify(s, os.Interrupt)
	<-s //nolint
	close(s)
}
