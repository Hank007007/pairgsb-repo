package envelope

import (
	"encoding/json"
	"errors"
	"testing"
)

func orderCreatedWire(t *testing.T) []byte {
	t.Helper()
	raw := []byte(`{
		"id": "evt-1001",
		"kind": "order.created",
		"schema": "order.created/v1",
		"ts": 1700000000000,
		"body": {
			"order_id": 1001,
			"customer_id": "cus-7",
			"amount_uunits": 2499,
			"currency": "USD"
		},
		"sig": "00"
	}`)
	return raw
}

func TestDecodeOrderCreated(t *testing.T) {
	env, err := Decode(orderCreatedWire(t), DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if env.ID != "evt-1001" {
		t.Errorf("ID = %q, want %q", env.ID, "evt-1001")
	}
	if env.Kind != "order.created" {
		t.Errorf("Kind = %q, want %q", env.Kind, "order.created")
	}
	if env.Schema != "order.created/v1" {
		t.Errorf("Schema = %q", env.Schema)
	}

	body, ok := env.Body.(*OrderCreatedBody)
	if !ok {
		t.Fatalf("Body type = %T, want *OrderCreatedBody", env.Body)
	}
	if body.CustomerID != "cus-7" {
		t.Errorf("CustomerID = %q", body.CustomerID)
	}
	if body.Currency != "USD" {
		t.Errorf("Currency = %q", body.Currency)
	}
	if body.OrderID.String() != "1001" {
		t.Errorf("OrderID = %q", body.OrderID.String())
	}
}

func TestDecodePaymentSettled(t *testing.T) {
	raw := []byte(`{"id":"evt-2002","kind":"payment.settled","schema":"payment.settled/v1","ts":1700000001000,"body":{"payment_id":9001,"order_id":1001,"amount_uunits":2499},"sig":"00"}`)
	env, err := Decode(raw, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	body, ok := env.Body.(*PaymentSettledBody)
	if !ok {
		t.Fatalf("Body type = %T, want *PaymentSettledBody", env.Body)
	}
	if body.PaymentID.String() != "9001" {
		t.Errorf("PaymentID = %q", body.PaymentID.String())
	}
}

func TestDecodeUnknownKind(t *testing.T) {
	raw := []byte(`{"id":"x","kind":"user.signup","schema":"v1","ts":1,"body":{"a":1},"sig":"00"}`)
	_, err := Decode(raw, DecodeOptions{})
	if !errors.Is(err, ErrUnknownKind) {
		t.Fatalf("err = %v, want ErrUnknownKind", err)
	}
}

func TestDecodeMissingKind(t *testing.T) {
	raw := []byte(`{"id":"x","schema":"v1","ts":1,"body":{"a":1},"sig":"00"}`)
	_, err := Decode(raw, DecodeOptions{})
	if !errors.Is(err, ErrMissingKind) {
		t.Fatalf("err = %v, want ErrMissingKind", err)
	}
}

func TestDecodeMissingBody(t *testing.T) {
	raw := []byte(`{"id":"x","kind":"order.created","schema":"v1","ts":1,"sig":"00"}`)
	_, err := Decode(raw, DecodeOptions{})
	if !errors.Is(err, ErrMissingBody) {
		t.Fatalf("err = %v, want ErrMissingBody", err)
	}
}

func TestDecodeRejectsNonObject(t *testing.T) {
	_, err := Decode([]byte(`[1,2,3]`), DecodeOptions{})
	if !errors.Is(err, ErrMalformedEnvelope) {
		t.Fatalf("err = %v, want ErrMalformedEnvelope", err)
	}
}

func TestDecodeKeepsRaw(t *testing.T) {
	raw := orderCreatedWire(t)
	env, err := Decode(raw, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	raw[0] = ' '
	if len(env.Raw) == 0 || env.Raw[0] == ' ' {
		t.Fatalf("Decode did not keep its own copy of the wire bytes")
	}
	var check map[string]json.RawMessage
	if err := json.Unmarshal(env.Raw, &check); err != nil {
		t.Fatalf("raw copy is not valid JSON: %v", err)
	}
}
