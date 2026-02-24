package oracle

import (
	"context"
	"database/sql"
	"fmt"

	wrcsalespostransactions "git.worten.net/digital/backend/wrcintegrationlayer/internal/domain/wrcsalespostransactions"
	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/repository/transaction"

	"github.com/pkg/errors"
)

//WrcSalesTransactiono3 brings the transaction to make a query
type WrcSalesPosTransactions struct {
	transaction.QueryCloser
}

//NewWrcSalesTransaction03 returns a pool to make the INSERT in the oracle database
func NewWrcSalesPosTransactions(db *sql.DB) WrcSalesPosTransactions {
	return WrcSalesPosTransactions{
		transaction.QueryCloser{Pool: db},
	}
}

//Func Insert creates an Insert in the oracle database with the needed data
func (w WrcSalesPosTransactions) Insert(ctx context.Context, salesTransaction wrcsalespostransactions.SalesPosTransactions) error {
	log, err := util.NewLog()
	if err != nil {
		fmt.Println(err.Error())
	}

	for _, product := range salesTransaction.ProcessedProducts {
		if !product.Valid() {
			log.Debug("sku", product.SKU)
			log.Debug("invoice", salesTransaction.InvoiceNo)
			log.Debug("store", salesTransaction.Store)
			log.Info("skipped product sale")
			continue
		}

		dataTable := "INSERT INTO STGWRC.ST_ODI_SALES_RMS (SEQ_NO, SKU, DEPT, CLASS, SUBCLASS, SYSTEM_IND, STORE, SALES_DATE, UNITS, TOTAL_COST, TOTAL_RETAIL, SALES_TYPE, VAT_RATE, PVP, PCL, ORIG_MOV_TYPE, UNIFO_ID, ST_CREATE_DATE, ST_ERROR_MESSAGE_WRC, ST_STATUS_WRC, ST_PROCESS_DATE_WRC) VALUES (STGWRC.ST_ODI_SALES_RMS_SEQ.NEXTVAL, '"
		dataTable += product.SKU + "', " + "NULL" + ", " + "NULL" + ", " + "NULL" + ", " + "NULL" + ", '" + salesTransaction.Store + "', " + util.FormatDate(salesTransaction.Date) + ", '" + product.Quantity + "', '" + product.TotalCost + "', '" + product.Retail + "', '" + salesTransaction.SaleType() + "', '" + product.Tax + "', '" + product.PVP + "', '" + product.PCL + "', " + "1" + ", '" + salesTransaction.InvoiceNo + "', " + "SYSDATE" + ", " + "NULL" + ", " + "'N'" + ", " + "NULL"
		dataTable += ")"

		log.Debug("Successfull dataTable created", dataTable)

		err = transaction.InTransaction(ctx, w.Pool, func(ctx context.Context, tx *transaction.Transaction) error {
			_, err := tx.ExecContext(ctx, dataTable)

			if err != nil {
				log.WithError(err).Error("Could not insert message with ID %s", salesTransaction.InvoiceNo)
				return errors.Wrapf(err, "Could not insert message with ID %s ", salesTransaction.InvoiceNo)
			}
			return nil
		})
		if err != nil {
			log.WithError(err).Error("Error in the execution of Insert transaction")
		}
	}
	return nil
}
