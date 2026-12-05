package domain_test

import (
	"testing"

	"github.com/vikram-towers/hotel-management/internal/billing/domain"
)

func TestCalculateTotals_MinorUnitsNoFloats(t *testing.T) {
	// Zero tax (cash-only default): ₹3,500 room - ₹500 discount = ₹3,000, ₹1,000 paid -> ₹2,000 balance
	tot := domain.CalculateTotals(350000, 50000, 0, 100000)
	if tot.TaxPaise != 0 || tot.TotalPaise != 300000 || tot.BalancePaise != 200000 || tot.Status != domain.InvoicePartiallyPaid {
		t.Fatalf("unexpected zero-tax totals: %+v", tot)
	}

	// 12% configurable tax (1200 bps): ₹3,000 taxable -> ₹360 tax -> ₹3,360 total; paid in full -> paid
	tot2 := domain.CalculateTotals(300000, 0, 1200, 336000)
	if tot2.TaxPaise != 36000 || tot2.TotalPaise != 336000 || tot2.BalancePaise != 0 || tot2.Status != domain.InvoicePaid {
		t.Fatalf("unexpected 12%% tax totals: %+v", tot2)
	}
}
