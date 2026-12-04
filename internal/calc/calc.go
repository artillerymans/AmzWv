// Package calc implements the AMZ freight calculation and its input
// validation. It is independent of the TUI and of any terminal library.
package calc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FieldName identifies an input in the form.
type FieldName uint8

const (
	FieldFreightUnitPrice FieldName = iota
	FieldVolume
	FieldDeclarationRate
	FieldTaxRate
	FieldExchangeRate
	FieldProductUnitPrice
	FieldProductQuantity
	FieldSmallLabelPrice
	FieldLargeLabelPrice
	FieldBoxCount
	FieldDiscountUnitPrice
)

// Field locates an input. Row is the stable product row ID for product
// fields and 0 for every other field.
type Field struct {
	Name FieldName
	Row  int
}

// ProductForm is one product row as typed by the user.
type ProductForm struct {
	ID        int
	UnitPrice string
	Quantity  string
}

// Form is the raw text of every input, in the order the user sees it.
type Form struct {
	FreightUnitPrice  string
	Volume            string
	DeclarationRate   string
	TaxRate           string
	ExchangeRate      string
	Products          []ProductForm
	SmallLabelPrice   string
	LargeLabelPrice   string
	BoxCount          string
	DiscountUnitPrice string
}

// Product is a parsed product row.
type Product struct {
	UnitPrice float64
	Quantity  float64
}

// Input is the parsed form. DeclarationRate and TaxRate are percentages:
// the value 20 means 20%.
type Input struct {
	FreightUnitPrice  float64
	Volume            float64
	DeclarationRate   float64
	TaxRate           float64
	ExchangeRate      float64
	Products          []Product
	SmallLabelPrice   float64
	LargeLabelPrice   float64
	BoxCount          float64
	DiscountUnitPrice float64
}

// Result is the calculation result before display rounding.
type Result struct {
	Freight      float64
	Tax          float64
	Labeling     float64
	Discount     float64
	Total        float64
	ProductValue float64
}

// FieldError is one validation failure tied to its input.
type FieldError struct {
	Field   Field
	Message string
}

// DefaultForm returns the values the calculator starts with.
func DefaultForm() Form {
	return Form{
		FreightUnitPrice:  "700",
		Volume:            "2.1",
		DeclarationRate:   "20",
		TaxRate:           "13",
		ExchangeRate:      "0.045",
		Products:          []ProductForm{{ID: 0, UnitPrice: "8999", Quantity: "90"}},
		SmallLabelPrice:   "1",
		LargeLabelPrice:   "3",
		BoxCount:          "17",
		DiscountUnitPrice: "0",
	}
}

// Validate parses every input and returns all errors in form order. Values
// that fail to parse are returned as 0 so callers may still inspect the
// parsed input; the errors tell whether it is usable.
func Validate(f Form) (Input, []FieldError) {
	var in Input
	var errs []FieldError

	read := func(field Field, raw, label string, integer bool, maximum *float64) float64 {
		v, msg := parseNumber(raw, label, integer, maximum)
		if msg != "" {
			errs = append(errs, FieldError{Field: field, Message: msg})
		}
		return v
	}

	in.FreightUnitPrice = read(Field{Name: FieldFreightUnitPrice}, f.FreightUnitPrice, "运费单价", false, nil)
	in.Volume = read(Field{Name: FieldVolume}, f.Volume, "货物体积", false, nil)
	in.DeclarationRate = read(Field{Name: FieldDeclarationRate}, f.DeclarationRate, "报税比例", false, percent)
	in.TaxRate = read(Field{Name: FieldTaxRate}, f.TaxRate, "税率", false, percent)
	in.ExchangeRate = read(Field{Name: FieldExchangeRate}, f.ExchangeRate, "汇率", false, nil)

	in.Products = make([]Product, 0, len(f.Products))
	for i, p := range f.Products {
		unitPrice := read(
			Field{Name: FieldProductUnitPrice, Row: p.ID},
			p.UnitPrice,
			fmt.Sprintf("第 %d 个产品单价", i+1),
			false,
			nil,
		)
		quantity := read(
			Field{Name: FieldProductQuantity, Row: p.ID},
			p.Quantity,
			fmt.Sprintf("第 %d 个产品数量", i+1),
			true,
			nil,
		)
		in.Products = append(in.Products, Product{UnitPrice: unitPrice, Quantity: quantity})
	}

	in.SmallLabelPrice = read(Field{Name: FieldSmallLabelPrice}, f.SmallLabelPrice, "小标单价", false, nil)
	in.LargeLabelPrice = read(Field{Name: FieldLargeLabelPrice}, f.LargeLabelPrice, "大标单价", false, nil)
	in.BoxCount = read(Field{Name: FieldBoxCount}, f.BoxCount, "箱数", true, nil)
	in.DiscountUnitPrice = read(Field{Name: FieldDiscountUnitPrice}, f.DiscountUnitPrice, "优惠单价", false, nil)

	return in, errs
}

var percent = func() *float64 { v := 100.0; return &v }()

// parseNumber mirrors the original Kotlin rules: parse failure, then
// non-finite values, then negativity, integerness and an optional maximum.
func parseNumber(raw, label string, integer bool, maximum *float64) (float64, string) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.ContainsAny(s, "xX_") {
		return 0, label + "请输入数字"
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, label + "请输入数字"
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, label + "请输入有效数字"
	}
	if v < 0 {
		return 0, label + "不能小于 0"
	}
	if integer && math.Trunc(v) != v {
		return 0, label + "请输入整数"
	}
	if maximum != nil && v > *maximum {
		return 0, fmt.Sprintf("%s应在 0 到 %s 之间", label, formatLimit(*maximum))
	}
	return v, ""
}

func formatLimit(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Calculate applies the formulas from the original implementation.
func Calculate(in Input) Result {
	var productValue, totalQuantity float64
	for _, p := range in.Products {
		productValue += p.UnitPrice * p.Quantity
		totalQuantity += p.Quantity
	}

	freight := in.FreightUnitPrice * in.Volume
	tax := productValue * (in.DeclarationRate / 100) * (in.TaxRate / 100) * in.ExchangeRate
	labeling := totalQuantity*in.SmallLabelPrice + in.BoxCount*in.LargeLabelPrice
	discount := in.DiscountUnitPrice * in.Volume

	return Result{
		Freight:      freight,
		Tax:          tax,
		Labeling:     labeling,
		Discount:     discount,
		Total:        freight + tax + labeling - discount,
		ProductValue: productValue,
	}
}

// Finite reports whether every amount can be rendered.
func (r Result) Finite() bool {
	for _, v := range []float64{r.Freight, r.Tax, r.Labeling, r.Discount, r.Total, r.ProductValue} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// Round2 rounds to two decimals, half away from zero, like the original.
func Round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	r := math.Round(v*100) / 100
	if r == 0 {
		return 0 // normalize negative zero
	}
	return r
}

// FormatAmount formats an amount with exactly two decimals.
func FormatAmount(v float64) string {
	return strconv.FormatFloat(Round2(v), 'f', 2, 64)
}

// FormatCurrency formats an amount for the payment stamp.
func FormatCurrency(v float64) string {
	r := Round2(v)
	if r < 0 {
		return "- ¥ " + FormatAmount(-r)
	}
	return "¥ " + FormatAmount(r)
}

// FormatDiscount formats the discount line: a positive discount is shown as
// a negative amount, zero as 0.00.
func FormatDiscount(v float64) string {
	r := Round2(v)
	if r > 0 {
		return "-" + FormatAmount(r)
	}
	return FormatAmount(r)
}
