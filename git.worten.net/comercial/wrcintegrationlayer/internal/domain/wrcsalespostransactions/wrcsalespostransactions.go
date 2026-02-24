package wrcsalespostransactions

import (
	"fmt"
	"time"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
	"github.com/shopspring/decimal"
)

//maxSKULength sais the max length that a SKU can have
const maxSKULength = 8

//SalesTransactiono3 represnts a sales transaction json
type SalesPosTransactions struct {
	Products          []Product `json:"products"`
	Store             string    `json:"purchaseStore"`
	Date              time.Time `json:"purchaseTime"`
	TransactionType   string    `json:"transactionType"`
	InvoiceNo         string    `json:"invoiceNo"`
	ProcessedProducts map[string]Product
	MessageID         string
}

//Product represents a product inside a sales transaction json
type Product struct {
	SKU       string `json:"skuProduct"`
	Quantity  string `json:"quantity"`
	Retail    string `json:"skuValueWithDiscount"`
	PVP       string `json:"skuValue"`
	PCL       string `json:"itemNetTotalPrice"`
	Tax       string `json:"itemTaxPercent"`
	TotalCost string
}

//Function Valid validates if the product SKU has the correct length
func (p Product) Valid() bool {
	return len(p.SKU) <= maxSKULength
}

//Function Process products convert values and add a product to the processedProducts map
func (s *SalesPosTransactions) ProcessProducts() error {
	log, err := util.NewLog()
	if err != nil {
		panic(err)
	}
	s.ProcessedProducts = make(map[string]Product)

	for _, product := range s.Products {
		quantity, totalCost, err := product.convertValues()
		if err != nil {
			log.WithError(err).Error("Could not convert Values", product)
			return err
		}

		product.TotalCost = totalCost.StringFixed(2)

		err = s.addProduct(product, quantity, totalCost)
		if err != nil {
			log.WithError(err).Error("Could not add Product", product)
			return err
		}
	}

	return nil
}

//Function addProduct add a product verify if a product already is added and if not add the product to the processedProducts map
func (s *SalesPosTransactions) addProduct(product Product, quantity, totalCost decimal.Decimal) error {
	if p, ok := s.ProcessedProducts[product.SKU]; ok {
		q, err := decimal.NewFromString(p.Quantity)
		if err != nil {
			return fmt.Errorf("error parsing summed quantity: %s, %w", p.Quantity, err)
		}

		tc, err := decimal.NewFromString(p.TotalCost)
		if err != nil {
			return fmt.Errorf("error parsing summed TotalCost: %s, %w", p.TotalCost, err)
		}

		product.Quantity = q.Add(quantity).StringFixed(3)
		product.TotalCost = tc.Add(totalCost).StringFixed(2)
	}

	s.ProcessedProducts[product.SKU] = product

	return nil
}

//Function convertValues convert quantity and create a total cost to be added to the database
func (p Product) convertValues() (quantity, totalCost decimal.Decimal, err error) {
	pvp, err := decimal.NewFromString(p.PVP)
	if err != nil {
		return decimal.Decimal{}, decimal.Decimal{}, fmt.Errorf("error parsing pvp: %s, %w", p.PVP, err)
	}
	quantity, err = decimal.NewFromString(p.Quantity)
	if err != nil {
		return decimal.Decimal{}, decimal.Decimal{}, fmt.Errorf("error parsing quantity: %s, %w", p.Quantity, err)
	}

	return quantity, quantity.Mul(pvp), nil
}

//Function SaleType sais what is the type of the sale
func (s SalesPosTransactions) SaleType() string {
	if s.TransactionType != "" {
		return string(s.TransactionType[0])
	}
	return ""
}
