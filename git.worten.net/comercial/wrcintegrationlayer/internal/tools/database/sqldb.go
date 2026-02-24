package oracle

import (
	"database/sql"
	"fmt"
	"time"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
	"github.com/pkg/errors"

	// oracle driver
	godror "github.com/godror/godror"
)

// ClientConfig has the information needed to initialize a client.
type ClientConfig struct {
	User     string
	Password string
	Addr     string
	Port     int
	Database string
}

// Client initialize a connection with the Oracle DB.
type SqlDB struct {
	DB *sql.DB
}

// Close connection.
func (c *SqlDB) Close() error {
	err := c.DB.Close()
	return errors.Wrap(err, "close connection error")
}

func (c *SqlDB) init(cfg ClientConfig) error {
	var err error
	c.DB, err = sql.Open("godror", c.connectionString(cfg))
	if err != nil {
		fmt.Println(godror.DriverName)
		return errors.Wrap(err, "sql open connection error")
	}

	if err := c.DB.Ping(); err != nil {
		return errors.Wrap(err, "ping error")
	}

	c.DB.SetMaxIdleConns(20)
	c.DB.SetMaxOpenConns(2)
	c.DB.SetConnMaxLifetime(1 * time.Minute)
	c.DB.SetConnMaxIdleTime(1 * time.Minute)
	return nil
}

func (SqlDB) connectionString(cfg ClientConfig) string {
	logger, err := util.NewLog()
	if err != nil {
		logger.Error(err.Error())
	}
	conectionString := fmt.Sprintf(
		"%s/%s@(DESCRIPTION=(ADDRESS=(PROTOCOL=TCP)(HOST=%s)(PORT=%d))(CONNECT_DATA=(SERVER=DEDICATED)(SERVICE_NAME=%s)))",
		cfg.User, cfg.Password, cfg.Addr, cfg.Port, cfg.Database,
	)
	logger.Debug("Conexao: " + conectionString)
	return conectionString
}

func (db SqlDB) Insert(query string, values []interface{}) (*sql.Rows, error) {

	rows, err := db.DB.Query(query, values...)
	if err != nil {
		logger, err := util.NewLog()
		if err != nil {
			logger.Error(err.Error())
		}
	}
	return rows, nil
}

// NewClient return a configured client.
func NewSqlDB(cfg ClientConfig) (SqlDB, error) {
	var c SqlDB
	logger, err := util.NewLog()
	if err != nil {
		logger.Error(err.Error())
	}
	if err := c.init(cfg); err != nil {
		logger.Error("Erro conexao")
		logger.Error(err.Error())
		return c, errors.Wrap(err, "new client error")
	}
	return c, nil
}
