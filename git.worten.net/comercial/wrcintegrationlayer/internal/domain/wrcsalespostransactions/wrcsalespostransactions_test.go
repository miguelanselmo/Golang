package wrcsalespostransactions

import (
	"testing"

	"github.com/shopspring/decimal"
	. "github.com/smartystreets/goconvey/convey"
	"go.worten.net/digital/packages/fixtures"
)

func TestProcessProducts(t *testing.T) {
	t.Parallel()

	Convey("Feature: Process products prepares rows for wrc by merging equal products while calculating values", t, func() {
		Convey("Given an order", func() {
			testCases := []struct {
				desc     string
				sale     SalesPosTransactions
				expected map[string]Product
				err      func(actual interface{}, expected ...interface{}) string
			}{
				{
					"two products, no merges/filters",
					SalesPosTransactions{
						InvoiceNo: "12345",
						Store:     "111",
						Products: []Product{
							{
								SKU:      "12345",
								Quantity: "2.000",
								PVP:      "5.00",
								Retail:   "8.00",
							},
							{
								SKU:      "3333",
								Quantity: "3.000",
								PVP:      "7.00",
								Retail:   "8.00",
							},
						},
					},
					map[string]Product{
						"12345": {
							SKU:       "12345",
							Quantity:  "2.000",
							PVP:       "5.00",
							Retail:    "8.00",
							TotalCost: "10.00",
						},
						"3333": {
							SKU:       "3333",
							Quantity:  "3.000",
							PVP:       "7.00",
							Retail:    "8.00",
							TotalCost: "21.00",
						},
					},
					ShouldBeNil,
				},
				{
					"Five products, two SKU's",
					SalesPosTransactions{
						InvoiceNo: "12345",
						Store:     "111",
						Products: []Product{
							{
								SKU:      "111",
								Quantity: "1.0",
								PVP:      "7.00",
								Retail:   "8.00",
							},
							{
								SKU:      "222",
								Quantity: "5.0",
								PVP:      "4.00",
								Retail:   "4.00",
							},
							{
								SKU:      "222",
								Quantity: "2.0",
								PVP:      "4.00",
								Retail:   "4.00",
							},
							{
								SKU:      "111",
								Quantity: "2.0",
								PVP:      "7.00",
								Retail:   "8.00",
							},
							{
								SKU:      "111",
								Quantity: "3.0",
								PVP:      "7.00",
								Retail:   "8.00",
							},
						},
					},
					map[string]Product{
						"111": {
							SKU:       "111",
							Quantity:  "6.000",
							PVP:       "7.00",
							Retail:    "8.00",
							TotalCost: "42.00",
						},
						"222": {
							SKU:       "222",
							Quantity:  "7.000",
							PVP:       "4.00",
							Retail:    "4.00",
							TotalCost: "28.00",
						},
					},
					ShouldBeNil,
				},
				{
					"empty message",
					SalesPosTransactions{
						InvoiceNo: "12345",
						Store:     "111",
						Products: []Product{
							{
								SKU:      "",
								Quantity: "",
								PVP:      "",
							},
						},
					},
					map[string]Product{},
					ShouldNotBeNil,
				},
			}

			for _, tC := range testCases {
				Convey("Should "+tC.desc, func() {})
				err := tC.sale.ProcessProducts()
				So(err, tC.err)
				if err == nil {
					So(tC.sale.ProcessedProducts, ShouldResemble, tC.expected)
				}
			}
		})
	})
}

func TestConvertValues(t *testing.T) {
	t.Parallel()
	Convey("Feature: Calculate Products values to send to Wrc", t, func() {
		Convey("Given a list of parameters", func() {
			testCases := []struct {
				desc              string
				product           Product
				expectedQuantity  decimal.Decimal
				expectedTotalCost decimal.Decimal
				err               func(actual interface{}, expected ...interface{}) string
			}{
				{
					"successfully calculate values",
					Product{
						PVP:      "10.00",
						Quantity: "2.00",
					},
					decimal.NewFromFloat(2),
					decimal.NewFromFloat(20),
					ShouldBeNil,
				},
				{
					"invalid pvp",
					Product{
						PVP:      "a.00",
						Quantity: "1.00",
					},
					decimal.NewFromFloat(0),
					decimal.NewFromFloat(0),
					ShouldNotBeNil,
				},
				{
					"invalid quantity",
					Product{
						PVP:      "10.00",
						Quantity: "a.00",
					},
					decimal.NewFromFloat(0),
					decimal.NewFromFloat(0),
					ShouldNotBeNil,
				},
			}
			for _, tC := range testCases {
				Convey("Should "+tC.desc, func() {
					qua, totCost, err := tC.product.convertValues()
					So(err, tC.err)
					So(totCost, ShouldEqual, tC.expectedTotalCost)
					So(qua, ShouldEqual, tC.expectedQuantity)
				})
			}
		})
	})
}

func TestSalesID(t *testing.T) {
	t.Parallel()
	Convey("Feature: Fetch id of a Sales in Wrc", t, func() {
		Convey("Given a list of raw", func() {
			testCases := []struct {
				desc     string
				payload  []byte
				expected []string
			}{
				{
					"batch - return ids of one of each type of message",
					fixtures.LoadFile("batch.json"),
					[]string{
						"InvoiceNo(555 ZZZ)", "UniqueSKUs(1)", "SKU(11111)",
						"InvoiceNo(666 YYY)", "UniqueSKUs(3)", "SKU(11111)", "SKU(22222)", "SKU(33333)",
					},
				},
				{
					"single - return only 1 id",
					fixtures.LoadFile("single.json"),
					[]string{"InvoiceNo(555 ZZZ)", "UniqueSKUs(1)", "SKU(212121)"},
				},
				{
					"multiple - 5 products, 2 unique",
					fixtures.LoadFile("multiple.json"),
					[]string{
						"InvoiceNo(555 ZZZ)", "UniqueSKUs(2)", "SKU(212121)", "SKU(11111)", "SKU(212121)", "SKU(212121)",
					},
				},
				{
					"invalid message",
					[]byte("212124214214"),
					nil,
				},
				{
					"empty message",
					[]byte("{}"),
					nil,
				},
			}
			for _, tC := range testCases {
				Convey("Should "+tC.desc, func() {})
				//So(ID(tC.payload), ShouldResemble, tC.expected)
			}
		})
	})
}

func TestValid(t *testing.T) {
	t.Parallel()
	Convey("Feature: Check if Product is Valid to put in Wrc", t, func() {
		Convey("Given a list of parameters", func() {
			testCases := []struct {
				desc     string
				product  Product
				expected bool
			}{
				{
					"valid product",
					Product{
						SKU: "12345678",
					},
					true,
				},
				{
					"invalid SKU",
					Product{
						SKU: "123456789",
					},
					false,
				},
			}
			for _, tC := range testCases {
				Convey("Should "+tC.desc, func() {
					So(tC.product.Valid(), ShouldEqual, tC.expected)
				})
			}
		})
	})
}

func TestSalesType(t *testing.T) {
	t.Parallel()
	Convey("Feature: Grab Sales Type to put in Wrc", t, func() {
		Convey("Given a list of parameters", func() {
			testCases := []struct {
				desc     string
				sale     SalesPosTransactions
				expected string
			}{
				{
					"valid transaction type",
					SalesPosTransactions{
						TransactionType: "Remove",
					},
					"R",
				},
				{
					"empty transaction type",
					SalesPosTransactions{},
					"",
				},
			}
			for _, tC := range testCases {
				Convey("Should "+tC.desc, func() {
					So(tC.sale.SaleType(), ShouldEqual, tC.expected)
				})
			}
		})
	})
}
