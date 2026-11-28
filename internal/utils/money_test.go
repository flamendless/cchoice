package utils

import (
	"cchoice/internal/constants"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		price    int64
		currency string
	}{
		{"zero", 0, constants.PHP},
		{"positive", 10000, constants.PHP},
		{"large", 99999999, "USD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMoney(tt.price, tt.currency)
			require.NotNil(t, m)
			assert.Equal(t, tt.currency, m.Currency().Code)
		})
	}
}

func TestSanitizePrice(t *testing.T) {
	tests := []struct {
		name       string
		price      string
		wantAmount int64
	}{
		{"integer pesos", "100", 10000},
		{"decimal pesos", "99.50", 9950},
		{"with currency prefix", "PHP 250", 25000},
		{"with thousands comma", "1,250.75", 125075},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, errs := SanitizePrice(tt.price)
			require.Empty(t, errs)
			require.NotNil(t, m)
			assert.Equal(t, tt.wantAmount, m.Amount())
		})
	}
}

func TestNewMoneyFromString(t *testing.T) {
	tests := []struct {
		name       string
		price      string
		currency   string
		wantAmount int64
		wantErr    bool
	}{
		{"valid integer", "100", constants.PHP, 10000, false},
		{"valid decimal", "99.50", constants.PHP, 9950, false},
		{"invalid", "not-a-number", constants.PHP, 0, true},
		{"empty", "", constants.PHP, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMoneyFromString(tt.price, tt.currency)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, m)
			assert.Equal(t, tt.currency, m.Currency().Code)
			assert.Equal(t, tt.wantAmount, m.Amount())
		})
	}
}

func TestGetOrigAndDiscounted(t *testing.T) {
	tests := []struct {
		name                   string
		isOnSale               int64
		unitPriceWithVat       int64
		unitPriceWithVatCurr   string
		salePriceWithVat       sql.NullInt64
		salePriceWithVatCurr   sql.NullString
		wantDiscountPercentage string
	}{
		{
			name:                   "not on sale",
			isOnSale:               0,
			unitPriceWithVat:       10000,
			unitPriceWithVatCurr:   constants.PHP,
			salePriceWithVat:       sql.NullInt64{},
			salePriceWithVatCurr:   sql.NullString{},
			wantDiscountPercentage: "",
		},
		{
			name:                   "on sale 50% off",
			isOnSale:               1,
			unitPriceWithVat:       10000,
			unitPriceWithVatCurr:   constants.PHP,
			salePriceWithVat:       sql.NullInt64{Int64: 5000, Valid: true},
			salePriceWithVatCurr:   sql.NullString{String: constants.PHP, Valid: true},
			wantDiscountPercentage: "50%",
		},
		{
			name:                   "on sale 25% off",
			isOnSale:               1,
			unitPriceWithVat:       10000,
			unitPriceWithVatCurr:   constants.PHP,
			salePriceWithVat:       sql.NullInt64{Int64: 7500, Valid: true},
			salePriceWithVatCurr:   sql.NullString{String: constants.PHP, Valid: true},
			wantDiscountPercentage: "25%",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig, discounted, discountPct := GetOrigAndDiscounted(
				tt.isOnSale,
				tt.unitPriceWithVat,
				tt.unitPriceWithVatCurr,
				tt.salePriceWithVat,
				tt.salePriceWithVatCurr,
			)
			require.NotNil(t, orig)
			require.NotNil(t, discounted)
			assert.Equal(t, tt.wantDiscountPercentage, discountPct)
			if tt.isOnSale == 0 {
				assert.Same(t, orig, discounted)
			}
		})
	}
}

func TestSchemaPrice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		amount     int64
		wantAmount string
	}{
		{name: "gws 2200-180 sale price 8525", amount: 852500, wantAmount: "8525.00"},
		{name: "gws 2200-180 regular price 17050", amount: 1705000, wantAmount: "17050.00"},
		{name: "one hundred pesos", amount: 10000, wantAmount: "100.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, curr := SchemaPrice(tt.amount, constants.PHP)
			assert.Equal(t, tt.wantAmount, got)
			assert.Equal(t, constants.PHP, curr)
		})
	}
}

func TestGetDiscountAmount(t *testing.T) {
	tests := []struct {
		name             string
		isOnSale         int64
		unitPriceWithVat int64
		salePriceWithVat sql.NullInt64
		wantZero         bool
		wantAmount       int64
	}{
		{"not on sale", 0, 10000, sql.NullInt64{Int64: 5000, Valid: true}, true, 0},
		{"on sale", 1, 10000, sql.NullInt64{Int64: 7000, Valid: true}, false, 3000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := GetDiscountAmount(
				tt.isOnSale,
				tt.unitPriceWithVat,
				constants.PHP,
				tt.salePriceWithVat,
				sql.NullString{String: constants.PHP, Valid: true},
			)
			require.NotNil(t, m)
			assert.Equal(t, tt.wantAmount, m.Amount())
		})
	}
}
