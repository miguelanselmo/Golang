package oracle

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	wrcsalesordero3 "git.worten.net/digital/backend/wrcintegrationlayer/internal/domain/wrcsalesordero3"

	util "git.worten.net/digital/backend/wrcintegrationlayer/internal/util"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/repository/transaction"

	"github.com/pkg/errors"
)

type WrcSalesOrderO3 struct {
	transaction.QueryCloser
}

// NewWrcSalesOrderO3 returns a configured Sales Order repository.
func NewWrcSalesOrderO3(db *sql.DB) WrcSalesOrderO3 {
	return WrcSalesOrderO3{ //db: db,
		transaction.QueryCloser{Pool: db},
	}
}

// Insert a sales order in wrc oracle db.
func (w WrcSalesOrderO3) Insert(ctx context.Context, order wrcsalesordero3.SalesOrderO3) error {
	log, err := util.NewLog()
	if err != nil {
		fmt.Println(err.Error())
	}

	for _, item := range order.ProcessedItems {
		created, err := item.CreatedDate()
		if err != nil {
			log.WithError(err).Error("Error in format date")
			errors.Wrapf(err, "Error in format date")
		}
		// dataTable := "INSERT INTO STGWRC.ST_ODI_SALES_ORDERS_RMS (SEQ_NO, CHANNEL_ORDER_NO, ORIGIN, PAYMENT_IND, SKU, STORE, CREATE_DATE, QUANTITY, ST_CREATE_DATE, ST_STATUS_WRC) VALUES (STGWRC.ST_ODI_SALES_ORDER_RMS_SEQ.NEXTVAL, "
		// dataTable += item.Number + ", '" + item.Origin + "', '" + item.StatusPaid + "', " + item.ProductID + ", " + strconv.Itoa(item.Store) + ", " + util.FormatDate(created) + ", " + fmt.Sprintf("%f", item.Quantity)
		// dataTable += ", SYSDATE, 'N')"

		dataTable := "INSERT INTO STGWRC.ST_ODI_SALES_ORDERS_RMS (SEQ_NO, CHANNEL_ORDER_NO, ORIGIN, PAYMENT_IND, IS_CANCELED, IS_RETURNED, SKU, STORE, CREATE_DATE, QUANTITY, ST_CREATE_DATE, ST_STATUS_WRC) VALUES (STGWRC.ST_ODI_SALES_ORDER_RMS_SEQ.NEXTVAL, "
		dataTable += item.Number + ", '" + item.Origin + "', '" + item.StatusPaid + "', '" + item.StatusCancelled + "', '" + item.StatusReturned + "', " + item.ProductID + ", " + strconv.Itoa(item.Store) + ", " + util.FormatDate(created) + ", " + fmt.Sprintf("%f", item.Quantity)
		dataTable += ", SYSDATE, 'N')"

		err = transaction.InTransaction(ctx, w.Pool, func(ctx context.Context, tx *transaction.Transaction) error {
			_, err = tx.ExecContext(ctx, dataTable)

			if err != nil {
				log.WithError(err).Error("Could not insert message with ID %s ", item.MessageID)
				return errors.Wrapf(err, "Could not insert message with ID %s ", item.MessageID)
			}
			return nil
		})
		if err != nil {
			log.WithError(err).Error("Error in the execution of Insert transaction")
		}
	}

	return nil

}
