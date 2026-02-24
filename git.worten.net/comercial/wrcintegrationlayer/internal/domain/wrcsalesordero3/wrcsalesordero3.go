package wrcsalesordero3

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.worten.net/digital/backend/wrcintegrationlayer/internal/util"
	"github.com/pkg/errors"
	log "go.worten.net/digital/packages/json-log"
)

// SalesOrderO3 represents a Sales Order structure to be sent to wrc.
type SalesOrderO3 struct {
	Summary        SalesOrderSummary         `json:"summary,omitempty"`
	Channel        SalesOrderChannel         `json:"channel,omitempty"`
	DeliveryGroups []SalesOrderDeliveryGroup `json:"delivery_groups,omitempty"`
	ProcessedItems []SalesOrderBD
	MessageID      string
}

type SalesOrderSummary struct {
	Number  string `json:"order_number,omitempty"`
	Created string `json:"created_at,omitempty"`
}

type SalesOrderChannel struct {
	Channel_ID string `json:"channel_id,omitempty"`
	Location   string `json:"location,omitempty"`
}

type SalesOrderDeliveryGroup struct {
	Items []SalesOrderItem `json:"items,omitempty"`
}

type SalesOrderItem struct {
	Item             string                     `json:"item,omitempty"`
	AvailabilityInfo SalesOrderAvailabilityInfo `json:"availability_info,omitempty"`
	ExplicitStatus   SalesOrderExplicitStatus   `json:"explicit_status,omitempty"`
	SellerName       string                     `json:"seller_name,omitempty"`
	Annotations      []SalesOrderAnnotations    `json:"annotations,omitempty"`
}

type SalesOrderAvailabilityInfo struct {
	AvailableLocation string `json:"available_location,omitempty"`
}

type SalesOrderExplicitStatus struct {
	Paid      SalesOrderExplicitStatusPaid      `json:"Paid,omitempty"`
	Cancelled SalesOrderExplicitStatusCancelled `json:"Cancelled,omitempty"`
	Returned  SalesOrderExplicitStatusReturned  `json:"Returned,omitempty"`
}

type SalesOrderExplicitStatusPaid struct {
	ACK bool `json:"ack,omitempty"`
}

type SalesOrderExplicitStatusCancelled struct {
	ACK bool `json:"ack,omitempty"`
}

type SalesOrderExplicitStatusReturned struct {
	ACK bool `json:"ack,omitempty"`
}

type SalesOrderAnnotations struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

// SalesOrderBD represents a Sales Order structure to be sent to BD.
type SalesOrderBD struct {
	Number          string
	StatusPaid      string
	StatusCancelled string
	StatusReturned  string
	ProductID       string
	Quantity        float64
	Store           int
	Created         string
	Origin          string
	ApplicationID   string
	IsMarketPlace   bool
	MessageID       string
}

// CreatedDate returns the createdDate in correct format in order to store in wrc.
func (s SalesOrderBD) CreatedDate() (created time.Time, err error) {
	if s.Created != "" {
		created, err = time.Parse(time.RFC3339, s.Created)
		if err != nil {
			created, err = time.Parse("2006-01-02T15:04:05", s.Created)
			if err != nil {
				return time.Time{}, errors.Wrap(err, "error parsing create date from message by RFC3339 and this format")
			}
		}
	}

	return
}

var filters = []struct { // nolint gochecknoglobals
	skip func(item SalesOrderItem) bool
	desc string
}{
	{IsMktProduct, "skipped marketPlace products"},
	{IsMktPlace, "skipped products is MarketPlace"},
}

// IsMktProduct *filter* returns true if product is from marketplace.
// Marketplace products have non-numeric sku's.
func IsMktProduct(item SalesOrderItem) bool {
	_, err := strconv.Atoi(item.Item)
	return err != nil
}

// IsMktPlace *filter* returns true if item is from marketplace.
// In this case it's a marketplace product.
func IsMktPlace(item SalesOrderItem) bool {
	for _, annotation := range item.Annotations {
		if strings.ToLower(annotation.Key) == "is_marketplace" && strings.ToLower(annotation.Value) == "true" {
			return true
		}
	}
	return false
}

// LogFilteredProductsLists logs lists of productIDs, one list for each active filter.
func (s *SalesOrderO3) LogFilteredProductsLists(logger log.Logger) {
	for _, filter := range filters {
		list := make([]string, 0)
		store := s.Channel.Location
		for _, group := range s.DeliveryGroups {
			for _, item := range group.Items {
				if !filter.skip(item) {
					continue
				}
				list = append(list, item.Item)
				// store = item.AvailabilityInfo.AvailableLocation
			}
		}
		if len(list) > 0 {
			logger.WithDetails(
				log.NewDetail("SKUList", list),
				log.NewDetail("number", s.Channel),
				log.NewDetail("created", s.Summary.Created),
				log.NewDetail("store", store),
			).Info(filter.desc)
		}
	}
}

// processItems merges items with the same product ID (sums quantities)
// and also exclude markeplace products.
func (s *SalesOrderO3) ProcessItems() {
	log, _ := util.NewLog()
	s.ProcessedItems = make([]SalesOrderBD, 0)
	for _, group := range s.DeliveryGroups {
		for _, item := range group.Items {
			if item.skipProduct() {
				continue
			}

			if i, ok := s.productAlreadyProcessed(item); ok {
				s.ProcessedItems[i].Quantity += 1
				continue
			}
			var processedItem SalesOrderBD
			processedItem.MessageID = s.MessageID
			processedItem.ApplicationID = s.Channel.Channel_ID
			processedItem.Number = s.Summary.Number
			if item.ExplicitStatus.Paid.ACK {
				processedItem.StatusPaid = "Y"
			} else {
				processedItem.StatusPaid = "N"
			}
			if item.ExplicitStatus.Cancelled.ACK {
				processedItem.StatusCancelled = "Y"
			} else {
				processedItem.StatusCancelled = "N"
			}
			if item.ExplicitStatus.Returned.ACK {
				processedItem.StatusReturned = "Y"
			} else {
				processedItem.StatusReturned = "N"
			}

			processedItem.ProductID = item.Item
			processedItem.Quantity = 1

			// store, _ := strconv.Atoi(item.AvailabilityInfo.AvailableLocation)
			store, _ := strconv.Atoi(s.Channel.Location)
			processedItem.Store = store

			processedItem.Created = s.Summary.Created
			processedItem.Origin = "O3"
			s.ProcessedItems = append(s.ProcessedItems, processedItem)

			log.Info("item Canceled [%v], processed [%s], MessageID [%s]", item.ExplicitStatus.Cancelled.ACK, processedItem.StatusCancelled, s.MessageID)
			log.Info("item returned [%v], processed [%s], MessageID [%s]", item.ExplicitStatus.Returned.ACK, processedItem.StatusReturned, s.MessageID)
			// if store == 1724 {
			// 	log.Info("Store [%d], SKU [%s], MessageID [%s]", store, item.Item, s.MessageID)
			// }
		}
	}
}

func (item SalesOrderItem) skipProduct() bool {
	for _, filter := range filters {
		if filter.skip(item) {
			return true
		}
	}
	return false
}

func (s SalesOrderO3) productAlreadyProcessed(item SalesOrderItem) (int, bool) {
	for i, element := range s.ProcessedItems {
		if element.ProductID == item.Item {
			return i, true
		}
	}

	return 0, false
}

// IsSalesTool determines if a message came from sales tool or not.
func IsSalesTool(s SalesOrderBD) bool {
	return s.ApplicationID == "SalesTool"
}

func PrintSalesOrdersBD(salesOrdersBD []SalesOrderBD) {

	for _, salesOrder := range salesOrdersBD {
		fmt.Print(" [ ")
		fmt.Print(salesOrder.MessageID)
		fmt.Print(" , ")
		fmt.Print(salesOrder.ApplicationID)
		fmt.Print(" , ")
		fmt.Print(salesOrder.CreatedDate())
		fmt.Print(" , ")
		fmt.Print(salesOrder.IsMarketPlace)
		fmt.Print(" , ")
		fmt.Print(salesOrder.Number)
		fmt.Print(" , ")
		fmt.Print(salesOrder.Origin)
		fmt.Print(" , ")
		fmt.Print(salesOrder.ProductID)
		fmt.Print(" , ")
		fmt.Print(salesOrder.Quantity)
		fmt.Print(" , ")
		fmt.Print(salesOrder.StatusPaid)
		fmt.Print(" , ")
		fmt.Print(salesOrder.StatusCancelled)
		fmt.Print(" , ")
		fmt.Print(salesOrder.StatusReturned)
		fmt.Print(" , ")
		fmt.Print(salesOrder.Store)
		fmt.Println(" ]")
	}
}
