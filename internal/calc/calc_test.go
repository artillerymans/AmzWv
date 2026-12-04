package calc

import (
	"math"
	"strings"
	"testing"
)

func TestDefaultValues(t *testing.T) {
	in, errs := Validate(DefaultForm())
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	got := Calculate(in)
	want := Result{
		Freight:      1470,
		Tax:          947.5947,
		Labeling:     141,
		Discount:     0,
		Total:        2558.5947,
		ProductValue: 809910,
	}
	for name, pair := range map[string][2]float64{
		"freight":  {got.Freight, want.Freight},
		"tax":      {got.Tax, want.Tax},
		"labeling": {got.Labeling, want.Labeling},
		"discount": {got.Discount, want.Discount},
		"total":    {got.Total, want.Total},
		"products": {got.ProductValue, want.ProductValue},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-9 {
			t.Errorf("%s = %v, want %v", name, pair[0], pair[1])
		}
	}

	if s := FormatAmount(got.Total); s != "2558.59" {
		t.Errorf("FormatAmount(total) = %q, want %q", s, "2558.59")
	}
	if s := FormatCurrency(got.Total); s != "¥ 2558.59" {
		t.Errorf("FormatCurrency(total) = %q, want %q", s, "¥ 2558.59")
	}
	if s := FormatAmount(got.Tax); s != "947.59" {
		t.Errorf("FormatAmount(tax) = %q, want %q", s, "947.59")
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name  string
		field Field
		raw   string
		want  string
	}{
		{"empty freight", Field{Name: FieldFreightUnitPrice}, "", "运费单价请输入数字"},
		{"blank volume", Field{Name: FieldVolume}, "   ", "货物体积请输入数字"},
		{"text rate", Field{Name: FieldDeclarationRate}, "abc", "报税比例请输入数字"},
		{"hex rate", Field{Name: FieldDeclarationRate}, "0x10", "报税比例请输入数字"},
		{"nan exchange", Field{Name: FieldExchangeRate}, "NaN", "汇率请输入有效数字"},
		{"infinity exchange", Field{Name: FieldExchangeRate}, "Infinity", "汇率请输入有效数字"},
		{"negative freight", Field{Name: FieldFreightUnitPrice}, "-0.01", "运费单价不能小于 0"},
		{"fractional quantity", Field{Name: FieldProductQuantity, Row: 0}, "1.5", "第 1 个产品数量请输入整数"},
		{"rate too large", Field{Name: FieldTaxRate}, "100.01", "税率应在 0 到 100 之间"},
		{"box fractional", Field{Name: FieldBoxCount}, "2.2", "箱数请输入整数"},
		{"discount text", Field{Name: FieldDiscountUnitPrice}, "free", "优惠单价请输入数字"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form := DefaultForm()
			setField(t, &form, tc.field, tc.raw)
			_, errs := Validate(form)
			if len(errs) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(errs), errs)
			}
			if errs[0].Field != tc.field {
				t.Errorf("error field = %+v, want %+v", errs[0].Field, tc.field)
			}
			if errs[0].Message != tc.want {
				t.Errorf("message = %q, want %q", errs[0].Message, tc.want)
			}
		})
	}
}

func TestValidationBoundaries(t *testing.T) {
	form := DefaultForm()
	form.DeclarationRate = "0"
	form.TaxRate = "100"
	form.BoxCount = "0"
	form.Products[0].Quantity = "0"
	form.DiscountUnitPrice = "0"
	if _, errs := Validate(form); len(errs) != 0 {
		t.Fatalf("boundary values should pass: %v", errs)
	}

	form.TaxRate = "100.0001"
	_, errs := Validate(form)
	if len(errs) != 1 || errs[0].Message != "税率应在 0 到 100 之间" {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestValidationCollectsEveryErrorInFormOrder(t *testing.T) {
	form := DefaultForm()
	form.FreightUnitPrice = ""
	form.TaxRate = "200"
	form.Products[0].Quantity = "x"
	form.BoxCount = "-1"

	_, errs := Validate(form)
	if len(errs) != 4 {
		t.Fatalf("got %d errors, want 4: %v", len(errs), errs)
	}
	want := []Field{
		{Name: FieldFreightUnitPrice},
		{Name: FieldTaxRate},
		{Name: FieldProductQuantity, Row: 0},
		{Name: FieldBoxCount},
	}
	for i := range want {
		if errs[i].Field != want[i] {
			t.Errorf("error %d field = %+v, want %+v", i, errs[i].Field, want[i])
		}
	}
}

func TestProductLabelsUseVisualPosition(t *testing.T) {
	form := DefaultForm()
	form.Products = []ProductForm{
		{ID: 7, UnitPrice: "1", Quantity: "1"},
		{ID: 9, UnitPrice: "1", Quantity: "x"},
	}
	_, errs := Validate(form)
	if len(errs) != 1 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if errs[0].Field != (Field{Name: FieldProductQuantity, Row: 9}) {
		t.Errorf("field = %+v", errs[0].Field)
	}
	if errs[0].Message != "第 2 个产品数量请输入数字" {
		t.Errorf("message = %q", errs[0].Message)
	}
}

func TestZeroValueFormIsValid(t *testing.T) {
	// An all-zero form is meaningful: every amount is zero.
	form := Form{
		FreightUnitPrice: "0", Volume: "0", DeclarationRate: "0", TaxRate: "0",
		ExchangeRate: "0", SmallLabelPrice: "0", LargeLabelPrice: "0", BoxCount: "0",
		DiscountUnitPrice: "0", Products: []ProductForm{{ID: 0, UnitPrice: "0", Quantity: "0"}},
	}
	in, errs := Validate(form)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	got := Calculate(in)
	if got.Total != 0 || FormatCurrency(got.Total) != "¥ 0.00" {
		t.Errorf("total = %v, currency = %q", got.Total, FormatCurrency(got.Total))
	}
}

func TestNegativeTotalIsAllowed(t *testing.T) {
	form := DefaultForm()
	form.DiscountUnitPrice = "10000"
	in, errs := Validate(form)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	got := Calculate(in)
	if got.Total >= 0 {
		t.Fatalf("total = %v, want negative", got.Total)
	}
	if s := FormatCurrency(got.Total); s != "- ¥ 18441.41" {
		t.Errorf("FormatCurrency = %q, want %q", s, "- ¥ 18441.41")
	}
}

func TestOverflowIsNotFinite(t *testing.T) {
	in := Input{FreightUnitPrice: 1e308, Volume: 2.1}
	got := Calculate(in)
	if got.Finite() {
		t.Fatal("overflowing result reported as finite")
	}

	in = Input{FreightUnitPrice: math.NaN()}
	if Calculate(in).Finite() {
		t.Fatal("NaN result reported as finite")
	}
}

func TestFormatting(t *testing.T) {
	cases := map[float64]string{
		0:        "0.00",
		0.004:    "0.00",
		0.005:    "0.01",
		1.234:    "1.23",
		1.235:    "1.24",
		2.675:    "2.68", // 2.675*100 rounds to 267.5 in float64, like Kotlin
		-5:       "-5.00",
		-0.001:   "0.00",
		1470:     "1470.00",
		999999.9: "999999.90",
	}
	for in, want := range cases {
		if got := FormatAmount(in); got != want {
			t.Errorf("FormatAmount(%v) = %q, want %q", in, got, want)
		}
	}

	if got := FormatCurrency(-5); got != "- ¥ 5.00" {
		t.Errorf("FormatCurrency(-5) = %q", got)
	}
	if got := FormatCurrency(0); got != "¥ 0.00" {
		t.Errorf("FormatCurrency(0) = %q", got)
	}
	if got := FormatDiscount(0); got != "0.00" {
		t.Errorf("FormatDiscount(0) = %q", got)
	}
	if got := FormatDiscount(12.3); got != "-12.30" {
		t.Errorf("FormatDiscount(12.3) = %q", got)
	}
	if got := FormatDiscount(0.001); got != "0.00" {
		t.Errorf("FormatDiscount(0.001) = %q", got)
	}
}

func TestValidationMessageContainsNoDoubleSpace(t *testing.T) {
	// The original messages concatenate the label directly; keep that shape.
	form := DefaultForm()
	form.Products[0].UnitPrice = ""
	_, errs := Validate(form)
	if len(errs) != 1 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if strings.Contains(errs[0].Message, "  ") {
		t.Errorf("unexpected spacing in %q", errs[0].Message)
	}
}

func setField(t *testing.T, form *Form, field Field, raw string) {
	t.Helper()
	switch field.Name {
	case FieldFreightUnitPrice:
		form.FreightUnitPrice = raw
	case FieldVolume:
		form.Volume = raw
	case FieldDeclarationRate:
		form.DeclarationRate = raw
	case FieldTaxRate:
		form.TaxRate = raw
	case FieldExchangeRate:
		form.ExchangeRate = raw
	case FieldSmallLabelPrice:
		form.SmallLabelPrice = raw
	case FieldLargeLabelPrice:
		form.LargeLabelPrice = raw
	case FieldBoxCount:
		form.BoxCount = raw
	case FieldDiscountUnitPrice:
		form.DiscountUnitPrice = raw
	case FieldProductUnitPrice, FieldProductQuantity:
		for i := range form.Products {
			if form.Products[i].ID == field.Row {
				if field.Name == FieldProductUnitPrice {
					form.Products[i].UnitPrice = raw
				} else {
					form.Products[i].Quantity = raw
				}
				return
			}
		}
		t.Fatalf("product row %d not found", field.Row)
	default:
		t.Fatalf("unknown field %d", field.Name)
	}
}
