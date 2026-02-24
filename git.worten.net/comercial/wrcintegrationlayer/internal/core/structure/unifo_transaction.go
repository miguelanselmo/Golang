package structure

import (
	"time"
)

type UnifoTransaction struct {
	CompanyBuGroup                 string         `json:"companyBuGroup"`
	TransactionID                  string         `json:"transactionId"`
	TransactionType                string         `json:"transactionType"`
	PurchaseStore                  string         `json:"purchaseStore"`
	PurchaseStoreName              string         `json:"purchaseStoreName"`
	PurchaseTime                   time.Time      `json:"purchaseTime"`
	TotalValueTicket               string         `json:"totalValueTicket"`
	AmountDirectDiscountPurchase   string         `json:"amountDirectDiscountPurchase"`
	AmountIndirectDiscountPurchase string         `json:"amountIndirectDiscountPurchase"`
	DiscountUsedCard               string         `json:"discountUsedCard"`
	DiscountUsedCoupon             string         `json:"discountUsedCoupon"`
	LoyaltyCardID                  string         `json:"loyaltyCardId"`
	FiscalNumber                   string         `json:"fiscalNumber"`
	TransactionSequence            string         `json:"transactionSequence"`
	WorkstationID                  string         `json:"workstationId"`
	AuditTrailNumber               string         `json:"auditTrailNumber"`
	NetTotalValueTicket            string         `json:"netTotalValueTicket"`
	OpenBusinessYear               string         `json:"openBusinessYear"`
	OpenBusinessMonth              string         `json:"openBusinessMonth"`
	OpenBusinessDay                string         `json:"openBusinessDay"`
	InvoiceNo                      string         `json:"invoiceNo"`
	OperatorID                     string         `json:"operatorId"`
	Product                        []UnifoProduct `json:"products"`
	Payment                        []UnifoPayment `json:"payment"`
	AssociatedInvoiceNo            string         `json:"associatedInvoiceNo"`
	Metadata                       Metadata
}

func (u *UnifoTransaction) SetMetadata(m Metadata) {
	u.Metadata = m
}

//Product Product
type UnifoProduct struct {
	WocProcess           string `json:"wocProcess"`
	SkuProduct           string `json:"skuProduct"`
	Quantity             string `json:"quantity"`
	SkuValue             string `json:"skuValue"`
	SkuValueWithDiscount string `json:"skuValueWithDiscount"`
	SkuImmediateDiscount string `json:"skuImmediateDiscount"`
	SkuDeferredDiscount  string `json:"skuDeferredDiscount"`
	ProductCode          string `json:"productCode"`
	ItemType             string `json:"itemType,omitempty"`
	ItemTaxPercent       string `json:"itemTaxPercent"`
	ItemNetTotalPrice    string `json:"itemNetTotalPrice"`
	ItemTotalTaxPayable  string `json:"itemTotalTaxPayable"`
	WarrantyUniqueId     string `json:"warrantyUniqueId"`
	SerialNumber         string `json:"serialNumber"`
}

type UnifoPayment struct {
	PaymentMethod string `json:"paymentMethod"`
	PaymentValue  string `json:"paymentValue"`
}
