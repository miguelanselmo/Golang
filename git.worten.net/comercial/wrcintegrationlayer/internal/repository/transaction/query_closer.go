package transaction

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

// QueryCloser wrap QueryContext to allow easy closing of rows
type QueryCloser struct {
	Pool *sql.DB
}

// QueryContext wrapper to allow closing the rows cleanly when finished
func (q QueryCloser) QueryContext(ctx context.Context, stmt string, args ...interface{}) (*sql.Rows, CloseFunc, error) {
	rows, err := q.Pool.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, nil, err
	}

	return rows, func(err *error) {
		rErr := rows.Close()
		if rErr != nil && *err == nil {
			*err = errors.Wrapf(rErr, "could not close rows")
		}
	}, nil
}

// PrepareContext wrapper to allow closing the statement cleanly when finished
func (q QueryCloser) PrepareContext(ctx context.Context, query string) (*sql.Stmt, CloseFunc, error) {
	stmt, err := q.Pool.PrepareContext(ctx, query)
	if err != nil {
		return nil, nil, err
	}

	return stmt, func(err *error) {
		rErr := stmt.Close()
		if rErr != nil && *err == nil {
			*err = errors.Wrapf(rErr, "could not close statement")
		}
	}, nil
}
