package mapper

type salesTransactionMapper struct {
}

/*
func NewTransactionReturnPurchaseMapper() (TransactionReturnPurchaseMapper, error) {
	var childRule port.IdempotencyRule[structure.UnifoTransaction]

	for _, r := range rules {
		if r.IdempotencyName() == enum.IdemTrnInvoiceNo {
			childRule = r
			break
		}
	}

	if childRule == nil {
		return TransactionReturnPurchaseMapper{}, fmt.Errorf("Missing rules.")
	}

	return TransactionReturnPurchaseMapper{
		existenceRepo: existenceRepo,
		refRepo:       refRepo,
		refParentRepo: refParentRepo,
		transactionMapper: transactionMapper{
			assetRule:    assetRule,
			movementRule: movementRule,
			childRule:    childRule,
		},
	}, nil
}
*/
