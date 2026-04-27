package models

type BranchOrder struct {
	OrderID               string  `parquet:"order_id"`
	CustomerID            string  `parquet:"customer_id"`
	OrderStatus           string  `parquet:"order_status"`
	PurchaseTimestamp     string  `parquet:"order_purchase_timestamp"`
	ApprovedAt            *string `parquet:"order_approved_at"`
	DeliveredCarrierDate  *string `parquet:"order_delivered_carrier_date"`
	DeliveredCustomerDate *string `parquet:"order_delivered_customer_date"`
	EstimatedDeliveryDate string  `parquet:"order_estimated_delivery_date"`

	ProductID         string  `parquet:"product_id"`
	SellerID          string  `parquet:"seller_id"`
	ShippingLimitDate string  `parquet:"shipping_limit_date"`
	Price             float64 `parquet:"price"`
	FreightValue      float64 `parquet:"freight_value"`
}

func (o BranchOrder) ApprovedAtValue() string {
	if o.ApprovedAt == nil { return "" }
	return *o.ApprovedAt
}

func (o BranchOrder) CarrierDateValue() string {
	if o.DeliveredCarrierDate == nil { return "" }
	return *o.DeliveredCarrierDate
}

func (o BranchOrder) CustomerDateValue() string {
	if o.DeliveredCustomerDate == nil { return "" }
	return *o.DeliveredCustomerDate
}