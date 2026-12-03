package envelope

import (
	"encoding/json"
)

// OrderCreatedBody is the body shape of the built-in order.created kind.
type OrderCreatedBody struct {
	OrderID    json.Number `json:"order_id"`
	CustomerID string      `json:"customer_id"`
	Amount     json.Number `json:"amount_uunits"`
	Currency   string      `json:"currency"`
}

// PaymentSettledBody is the body shape of the built-in payment.settled kind.
type PaymentSettledBody struct {
	PaymentID json.Number `json:"payment_id"`
	OrderID   json.Number `json:"order_id"`
	Amount    json.Number `json:"amount_uunits"`
}

type orderCreatedCodec struct{}

func (orderCreatedCodec) Kind() string { return "order.created" }
func (orderCreatedCodec) Decode(raw []byte) (any, error) {
	var body OrderCreatedBody
	if err := decodeJSONObject(raw, &body); err != nil {
		return nil, err
	}
	return &body, nil
}

type paymentSettledCodec struct{}

func (paymentSettledCodec) Kind() string { return "payment.settled" }
func (paymentSettledCodec) Decode(raw []byte) (any, error) {
	var body PaymentSettledBody
	if err := decodeJSONObject(raw, &body); err != nil {
		return nil, err
	}
	return &body, nil
}

// NewDefaultRegistry returns a registry holding the codecs shipped with
// tagloom.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	// The shipped codecs are known-good, so registration errors are not
	// expected here.
	_ = r.RegisterBuiltin(orderCreatedCodec{})
	_ = r.RegisterBuiltin(paymentSettledCodec{})
	return r
}
