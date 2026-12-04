package calc

import "testing"

func FuzzValidate(f *testing.F) {
	f.Add("700", "2.1", "20", "13", "0.045", "8999", "90", "1", "3", "17", "0")
	f.Add("", "-1", "NaN", "1e999", "0x10", "1.5", "-0", "Inf", "100.01", "2.2", "free")

	f.Fuzz(func(t *testing.T, freight, volume, declaration, tax, exchange, price, quantity, small, large, boxes, discount string) {
		form := Form{
			FreightUnitPrice:  freight,
			Volume:            volume,
			DeclarationRate:   declaration,
			TaxRate:           tax,
			ExchangeRate:      exchange,
			Products:          []ProductForm{{ID: 42, UnitPrice: price, Quantity: quantity}},
			SmallLabelPrice:   small,
			LargeLabelPrice:   large,
			BoxCount:          boxes,
			DiscountUnitPrice: discount,
		}
		in, errs := Validate(form)
		result := Calculate(in)
		_ = result.Finite()
		_ = FormatAmount(result.Total)
		_ = FormatCurrency(result.Total)
		_ = FormatDiscount(result.Discount)
		for _, err := range errs {
			if err.Message == "" {
				t.Fatalf("empty message for %+v", err.Field)
			}
		}
	})
}
