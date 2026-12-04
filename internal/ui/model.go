package ui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/artillerymans/amzwv/internal/calc"
)

const overflowMessage = "计算结果超出可表示范围，请减小输入值"

// ThemeMode selects the color scheme.
type ThemeMode uint8

const (
	ThemeAuto ThemeMode = iota
	ThemeLight
	ThemeDark
)

// Options configures a new Model.
type Options struct {
	Theme ThemeMode
	// Dark is the initial background assumption. It only matters when Theme
	// is ThemeAuto, before the terminal reports its actual color.
	Dark    bool
	NoColor bool
}

type focusKind uint8

const (
	focusField focusKind = iota
	focusRemove
	focusAdd
)

type focusTarget struct {
	kind  focusKind
	field calc.Field
	row   int
}

// hitRegion is one clickable rectangle in the last rendered frame.
type hitRegion struct {
	x0, x1 int
	y      int
	target focusTarget
}

// Model is the Bubble Tea model for the calculator.
type Model struct {
	width, height int

	themeMode ThemeMode
	noColor   bool
	dark      bool
	theme     Theme

	inputs map[calc.Field]textinput.Model

	products      []int // stable product row IDs, in display order
	nextProductID int

	focus   focusTarget
	errors  map[calc.Field]string
	result  *calc.Result
	calcErr string

	// Mouse and scrolling state. The form is windowed from scroll; focus
	// changes recenter it, the wheel moves it freely.
	hits           []hitRegion
	bodyTop        int
	scroll         int
	scrollToFocus  bool
	scrollToBottom bool
}

// New builds a model loaded with the default values.
func New(opts Options) *Model {
	dark := opts.Dark
	switch opts.Theme {
	case ThemeLight:
		dark = false
	case ThemeDark:
		dark = true
	}

	m := &Model{
		width:         80,
		height:        24,
		themeMode:     opts.Theme,
		noColor:       opts.NoColor,
		dark:          dark,
		inputs:        make(map[calc.Field]textinput.Model),
		errors:        make(map[calc.Field]string),
		nextProductID: 0,
		scrollToFocus: true,
	}
	m.theme = newTheme(m.dark, m.noColor)

	df := calc.DefaultForm()
	m.putInput(baseField(calc.FieldFreightUnitPrice), df.FreightUnitPrice)
	m.putInput(baseField(calc.FieldVolume), df.Volume)
	m.putInput(baseField(calc.FieldDeclarationRate), df.DeclarationRate)
	m.putInput(baseField(calc.FieldTaxRate), df.TaxRate)
	m.putInput(baseField(calc.FieldExchangeRate), df.ExchangeRate)
	m.putInput(baseField(calc.FieldSmallLabelPrice), df.SmallLabelPrice)
	m.putInput(baseField(calc.FieldLargeLabelPrice), df.LargeLabelPrice)
	m.putInput(baseField(calc.FieldBoxCount), df.BoxCount)
	m.putInput(baseField(calc.FieldDiscountUnitPrice), df.DiscountUnitPrice)

	for _, p := range df.Products {
		m.products = append(m.products, p.ID)
		m.putInput(productField(calc.FieldProductUnitPrice, p.ID), p.UnitPrice)
		m.putInput(productField(calc.FieldProductQuantity, p.ID), p.Quantity)
		if p.ID >= m.nextProductID {
			m.nextProductID = p.ID + 1
		}
	}

	m.focus = fieldTarget(baseField(calc.FieldFreightUnitPrice))
	return m
}

func (m *Model) putInput(f calc.Field, value string) {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = ""
	// Pasting is handled here so clipboard content goes through the same
	// numeric filter as typed keys.
	in.KeyMap.Paste = key.NewBinding()
	in.CharLimit = 14
	in.SetStyles(m.theme.inputStyles())
	in.SetWidth(inputWidth - 1)
	in.SetValue(value)
	in.CursorEnd()
	m.inputs[f] = in
}

// Init starts cursor blinking and asks the terminal for its background color.
func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor}
	if m.focus.kind == focusField {
		if cmd := m.focusInput(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}

// Update handles messages.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.result != nil {
			m.scrollToBottom = true
			m.scrollToFocus = false
		} else {
			m.scrollToFocus = true
		}
		return m, nil
	case tea.BackgroundColorMsg:
		if m.themeMode == ThemeAuto {
			m.setTheme(msg.IsDark())
		}
		return m, nil
	case tea.MouseClickMsg:
		return m, m.handleClick(msg)
	case tea.MouseWheelMsg:
		m.handleWheel(msg)
		return m, nil
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	}

	return m, m.updateFocusedInput(msg)
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	}

	switch msg.String() {
	case "tab", "down":
		return m.moveFocus(1)
	case "shift+tab", "up":
		return m.moveFocus(-1)
	case "ctrl+n":
		return m.addProduct()
	case "enter":
		return m.activate()
	default:
		return m.updateFocusedInput(msg)
	}
}

func (m *Model) handleClick(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft {
		return nil
	}
	for _, hit := range m.hits {
		if msg.Y == hit.y && msg.X >= hit.x0 && msg.X < hit.x1 {
			return m.activateHit(hit.target)
		}
	}
	return nil
}

func (m *Model) activateHit(t focusTarget) tea.Cmd {
	switch t.kind {
	case focusAdd:
		return m.addProduct()
	case focusRemove:
		return m.removeProduct(t.row)
	default:
		return m.setFocus(t)
	}
}

func (m *Model) handleWheel(msg tea.MouseWheelMsg) {
	switch msg.Button {
	case tea.MouseWheelUp:
		m.scrollBy(-3)
	case tea.MouseWheelDown:
		m.scrollBy(3)
	}
}

func (m *Model) scrollBy(delta int) {
	m.scrollToFocus = false
	m.scrollToBottom = false
	m.scroll += delta
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m *Model) updateFocusedInput(msg tea.Msg) tea.Cmd {
	if m.focus.kind != focusField {
		return nil
	}
	in, ok := m.inputs[m.focus.field]
	if !ok {
		return nil
	}
	if msg = m.filterInput(msg, in); msg == nil {
		return nil
	}
	before := in.Value()
	updated, cmd := in.Update(msg)
	m.inputs[m.focus.field] = updated
	if updated.Value() != before {
		m.clearErrorsFor(m.focus.field)
		m.clearResult()
		m.scrollToFocus = true
		m.scrollToBottom = false
	}
	return cmd
}

// filterInput strips characters that cannot belong to the focused field.
// Range and integer rules are still enforced when Enter is pressed.
func (m *Model) filterInput(msg tea.Msg, in textinput.Model) tea.Msg {
	allowDot := m.focus.field.Name != calc.FieldProductQuantity &&
		m.focus.field.Name != calc.FieldBoxCount

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.Text == "" {
			return msg
		}
		filtered := filterNumeric(msg.Text, allowDot && !strings.Contains(in.Value(), "."))
		if filtered == "" {
			return nil
		}
		if filtered != msg.Text {
			msg.Text = filtered
		}
		return msg
	case tea.PasteMsg:
		filtered := filterNumeric(msg.Content, allowDot && !strings.Contains(in.Value(), "."))
		if filtered == "" {
			return nil
		}
		if filtered != msg.Content {
			msg.Content = filtered
		}
		return msg
	default:
		return msg
	}
}

func filterNumeric(s string, allowDot bool) string {
	var b strings.Builder
	dot := false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case allowDot && r == '.' && !dot:
			b.WriteRune(r)
			dot = true
		}
	}
	return b.String()
}

func (m *Model) activate() tea.Cmd {
	switch m.focus.kind {
	case focusAdd:
		return m.addProduct()
	case focusRemove:
		return m.removeProduct(m.focus.row)
	default:
		return m.calculate()
	}
}

func (m *Model) calculate() tea.Cmd {
	in, errs := calc.Validate(m.form())
	if len(errs) > 0 {
		m.errors = make(map[calc.Field]string, len(errs))
		for _, e := range errs {
			m.errors[e.Field] = e.Message
		}
		m.result = nil
		m.calcErr = ""
		m.scrollToBottom = false
		return m.focusFirstError(errs)
	}

	m.errors = make(map[calc.Field]string)
	result := calc.Calculate(in)
	if !result.Finite() {
		m.result = nil
		m.calcErr = overflowMessage
		m.scrollToBottom = true
		m.scrollToFocus = false
		return nil
	}

	m.result = &result
	m.calcErr = ""
	m.scrollToBottom = true
	m.scrollToFocus = false
	return nil
}

func (m *Model) focusFirstError(errs []calc.FieldError) tea.Cmd {
	for _, e := range errs {
		for _, t := range m.targets() {
			if t.kind == focusField && t.field == e.Field {
				return m.setFocus(t)
			}
		}
	}
	return nil
}

func (m *Model) addProduct() tea.Cmd {
	id := m.nextProductID
	m.nextProductID++
	m.products = append(m.products, id)
	m.putInput(productField(calc.FieldProductUnitPrice, id), "0")
	m.putInput(productField(calc.FieldProductQuantity, id), "0")
	m.clearResult()
	return m.setFocus(fieldTarget(productField(calc.FieldProductUnitPrice, id)))
}

func (m *Model) removeProduct(id int) tea.Cmd {
	if len(m.products) <= 1 {
		return nil
	}
	idx := slices.Index(m.products, id)
	if idx < 0 {
		return nil
	}
	m.products = slices.Delete(m.products, idx, idx+1)
	delete(m.inputs, productField(calc.FieldProductUnitPrice, id))
	delete(m.inputs, productField(calc.FieldProductQuantity, id))
	m.errors = make(map[calc.Field]string)
	m.clearResult()

	var next int
	if idx < len(m.products) {
		next = m.products[idx]
	} else {
		next = m.products[len(m.products)-1]
	}
	return m.setFocus(fieldTarget(productField(calc.FieldProductUnitPrice, next)))
}

func (m *Model) clearResult() {
	m.result = nil
	m.calcErr = ""
}

func (m *Model) clearErrorsFor(f calc.Field) {
	delete(m.errors, f)
	switch f.Name {
	case calc.FieldProductUnitPrice, calc.FieldProductQuantity:
		delete(m.errors, productField(calc.FieldProductUnitPrice, f.Row))
		delete(m.errors, productField(calc.FieldProductQuantity, f.Row))
	}
}

func (m *Model) setTheme(dark bool) {
	if m.dark == dark {
		return
	}
	m.dark = dark
	m.theme = newTheme(dark, m.noColor)
	for f, in := range m.inputs {
		in.SetStyles(m.theme.inputStyles())
		m.inputs[f] = in
	}
}

func (m *Model) setFocus(t focusTarget) tea.Cmd {
	m.scrollToFocus = true
	m.scrollToBottom = false
	if m.focus.kind == focusField {
		if in, ok := m.inputs[m.focus.field]; ok {
			in.Blur()
			m.inputs[m.focus.field] = in
		}
	}
	m.focus = t
	if t.kind != focusField {
		return nil
	}
	return m.focusInput()
}

func (m *Model) focusInput() tea.Cmd {
	in, ok := m.inputs[m.focus.field]
	if !ok {
		return nil
	}
	cmd := in.Focus()
	m.inputs[m.focus.field] = in
	return cmd
}

func (m *Model) moveFocus(delta int) tea.Cmd {
	ts := m.targets()
	idx := slices.Index(ts, m.focus)
	if idx < 0 {
		idx = 0
	} else {
		idx = (idx + delta) % len(ts)
		if idx < 0 {
			idx += len(ts)
		}
	}
	return m.setFocus(ts[idx])
}

func (m *Model) targets() []focusTarget {
	ts := []focusTarget{
		fieldTarget(baseField(calc.FieldFreightUnitPrice)),
		fieldTarget(baseField(calc.FieldVolume)),
		fieldTarget(baseField(calc.FieldDeclarationRate)),
		fieldTarget(baseField(calc.FieldTaxRate)),
		fieldTarget(baseField(calc.FieldExchangeRate)),
	}
	canRemove := len(m.products) > 1
	for _, id := range m.products {
		ts = append(ts,
			fieldTarget(productField(calc.FieldProductUnitPrice, id)),
			fieldTarget(productField(calc.FieldProductQuantity, id)),
		)
		if canRemove {
			ts = append(ts, focusTarget{kind: focusRemove, row: id})
		}
	}
	ts = append(ts, focusTarget{kind: focusAdd})
	ts = append(ts,
		fieldTarget(baseField(calc.FieldSmallLabelPrice)),
		fieldTarget(baseField(calc.FieldLargeLabelPrice)),
		fieldTarget(baseField(calc.FieldBoxCount)),
		fieldTarget(baseField(calc.FieldDiscountUnitPrice)),
	)
	return ts
}

func (m *Model) form() calc.Form {
	value := func(f calc.Field) string { return m.inputs[f].Value() }
	products := make([]calc.ProductForm, 0, len(m.products))
	for _, id := range m.products {
		products = append(products, calc.ProductForm{
			ID:        id,
			UnitPrice: value(productField(calc.FieldProductUnitPrice, id)),
			Quantity:  value(productField(calc.FieldProductQuantity, id)),
		})
	}
	return calc.Form{
		FreightUnitPrice:  value(baseField(calc.FieldFreightUnitPrice)),
		Volume:            value(baseField(calc.FieldVolume)),
		DeclarationRate:   value(baseField(calc.FieldDeclarationRate)),
		TaxRate:           value(baseField(calc.FieldTaxRate)),
		ExchangeRate:      value(baseField(calc.FieldExchangeRate)),
		Products:          products,
		SmallLabelPrice:   value(baseField(calc.FieldSmallLabelPrice)),
		LargeLabelPrice:   value(baseField(calc.FieldLargeLabelPrice)),
		BoxCount:          value(baseField(calc.FieldBoxCount)),
		DiscountUnitPrice: value(baseField(calc.FieldDiscountUnitPrice)),
	}
}

// inputValue is used by tests and rendering to read a field.
func (m *Model) inputValue(f calc.Field) string {
	in, ok := m.inputs[f]
	if !ok {
		return ""
	}
	return in.Value()
}

func baseField(name calc.FieldName) calc.Field { return calc.Field{Name: name} }

func productField(name calc.FieldName, row int) calc.Field {
	return calc.Field{Name: name, Row: row}
}

func fieldTarget(f calc.Field) focusTarget {
	return focusTarget{kind: focusField, field: f}
}
