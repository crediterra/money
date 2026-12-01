//go:build go1.27

package money

import (
	"bytes"
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"reflect"
	"testing"

	"github.com/strongo/decimal"
)

func TestBalanceJSONV2PreservesLegacyEncoding(t *testing.T) {
	for _, balance := range []Balance{
		nil, {},
		{CurrencyEUR: decimal.NewDecimal64p2(10, 2), CurrencyUSD: -1},
		{CurrencyEUR: 9007199254740991, CurrencyUSD: -9007199254740991},
	} {
		legacy, err := jsonv1.Marshal(balance)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := jsonv2.Marshal(balance, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(encoded, legacy) {
			t.Fatalf("JSON = %s, legacy = %s", encoded, legacy)
		}
		var want, got Balance
		if err = jsonv1.Unmarshal(legacy, &want); err != nil {
			t.Fatal(err)
		}
		if err = jsonv2.Unmarshal(encoded, &got, jsonv1.DefaultOptionsV1()); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded = %#v, legacy = %#v", got, want)
		}
	}
}

func TestBalancedJSONV2PreservesZeroFieldOmission(t *testing.T) {
	for _, value := range []Balanced{{}, {Balance: Balance{}}, {CountOfTransfers: 1}} {
		legacy, err := jsonv1.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := jsonv2.Marshal(value, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(encoded, legacy) {
			t.Fatalf("JSON = %s, legacy = %s", encoded, legacy)
		}
	}
}
