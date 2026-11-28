package money_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

func TestMoney_Operations(t *testing.T) {
	m1 := money.IDR(50000)
	m2 := money.IDR(15000)

	// Add
	sum, err := m1.Add(m2)
	assert.NoError(t, err)
	assert.Equal(t, int64(65000), sum.Amount())
	assert.Equal(t, "Rp 65.000", sum.FormatIDR())

	// Subtract
	diff, err := m1.Subtract(m2)
	assert.NoError(t, err)
	assert.Equal(t, int64(35000), diff.Amount())

	// Negative error
	_, err = m2.Subtract(m1)
	assert.ErrorIs(t, err, money.ErrNegativeAmount)

	// Multiply
	mult := m2.Multiply(3)
	assert.Equal(t, int64(45000), mult.Amount())

	// MultiplyByDecimal (e.g. 1.5m x 2.2m = 3.3 m2 * Rp 25.000 = Rp 82.500)
	pricePerM2 := money.IDR(25000)
	area := decimal.NewFromFloat(1.5).Mul(decimal.NewFromFloat(2.2))
	areaTotal := pricePerM2.MultiplyByDecimal(area)
	assert.Equal(t, int64(82500), areaTotal.Amount())

	// Percentage (11% tax)
	tax := m1.Percentage(11.0)
	assert.Equal(t, int64(5500), tax.Amount())
}
