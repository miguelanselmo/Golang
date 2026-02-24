package transaction

import (
	"context"
	"database/sql"
	"fmt"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
)

// Handler helper alias
type Handler func(context.Context, *Transaction) error

// InTransaction helper function to process functions inside a database transaction
func InTransaction(ctx context.Context, pool *sql.DB, handler Handler) (err error) {
	var tx *Transaction

	tx, err = NewTransaction(ctx, pool)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.err = fmt.Errorf("%+v", p)
		}

		tErr := tx.Finish(ctx)
		if err == nil && tErr != nil {
			err = tErr
		}
	}()
	log, err := util.NewLog()
	if err != nil {
		fmt.Println(err.Error())
	}
	log.Debug("Conexoes abertas [ %d ] \n", pool.Stats().OpenConnections)
	log.Debug("Conexoes em uso [ %d ] \n", pool.Stats().InUse)
	log.Debug("Conexoes em idle [ %d ] \n", pool.Stats().Idle)
	if err = handler(ctx, tx); err != nil {
		if tx.err == nil {
			tx.err = err
		}

		return err
	}

	return tx.Err()
}
