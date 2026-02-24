package transaction

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

// CloseFunc function to close a given stmt
type CloseFunc func(err *error)

// Scanner implements Scan
type Scanner interface {
	Scan(args ...interface{}) error
}

// ErrRow allows to send back the error associated with a transaction
type ErrRow struct {
	err error
}

// Scan comply with row's Scanner
func (r ErrRow) Scan(_ ...interface{}) error {
	return r.err
}

// Transaction represents a transaction in SQL
type Transaction struct {
	Tx  *sql.Tx
	err error
}

// NewTransaction returns a new Transaction
func NewTransaction(ctx context.Context, pool *sql.DB) (*Transaction, error) {
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return nil, errors.Wrap(err, "could not begin transaction")
	}

	return &Transaction{tx, nil}, nil
}

// Finish commits or rollback the internal transaction
func (t *Transaction) Finish(ctx context.Context) error {
	var err, tErr error

	if t.Tx == nil {
		return nil
	}
	defer func() {
		t.Tx = nil
	}()

	if err = t.Err(); err != nil {
		if tErr = t.Tx.Rollback(); tErr != nil {
			err = errors.Wrap(err, tErr.Error())
		}

		return err
	}

	return t.Tx.Commit()
}

// PrepareContext prepares a statement with the transaction
func (t *Transaction) PrepareContext(ctx context.Context, query string) (*sql.Stmt, CloseFunc, error) {
	if t.Tx == nil {
		return nil, nil, errors.New("missing transaction")
	}

	if t.err != nil {
		return nil, nil, errors.Wrap(t.err, "cannot prepare statement")
	}

	stmt, err := t.Tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, nil, errors.Wrap(err, "could not prepare statement")
	}

	return stmt, func(err *error) {
		sErr := stmt.Close()
		if sErr != nil && *err == nil {
			*err = errors.Wrap(sErr, "could not close statement")
		}
	}, nil
}

// QueryRowContext returns the result of querying the given SQL
func (t *Transaction) QueryRowContext(ctx context.Context, query string, args ...interface{}) Scanner {
	if t.Tx == nil {
		return nil
	}

	if t.err != nil {
		return &ErrRow{t.err}
	}

	return t.Tx.QueryRowContext(ctx, query, args...)
}

// QueryContext returns the result of querying the given SQL
func (t *Transaction) QueryContext(ctx context.Context, query string, args ...interface{}) (result *sql.Rows, err error) {
	if t.Tx == nil {
		return nil, errors.New("missing transaction")
	}

	if t.err != nil {
		return nil, t.err
	}

	return t.Tx.QueryContext(ctx, query, args...)
}

// ExecContext returns the result of the execution of the given SQL
func (t *Transaction) ExecContext(ctx context.Context, sql string, args ...interface{}) (result sql.Result, err error) {
	if t.Tx == nil {
		return nil, errors.New("missing transaction")
	}

	if t.err != nil {
		return nil, t.err
	}

	return t.Tx.ExecContext(ctx, sql, args...)
}

// Err returns the stored err
func (t Transaction) Err() error {
	return t.err
}
