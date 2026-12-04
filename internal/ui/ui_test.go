package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/artillerymans/amzwv/internal/calc"
)

func newTestModel(width, height int) *Model {
	m := New(Options{Theme: ThemeAuto, Dark: true, NoColor: true})
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func send(t *testing.T, m *Model, msg tea.Msg) tea.Cmd {
	t.Helper()
	updated, cmd := m.Update(msg)
	got, ok := updated.(*Model)
	if !ok {
		t.Fatalf("Update returned %T, want *Model", updated)
	}
	if got != m {
		t.Fatalf("Update returned a different model pointer")
	}
	return cmd
}

func press(t *testing.T, m *Model, k tea.KeyPressMsg) tea.Cmd {
	t.Helper()
	return send(t, m, k)
}

func keyTab() tea.KeyPressMsg      { return tea.KeyPressMsg{Code: tea.KeyTab} }
func keyShiftTab() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift} }
func keyEnter() tea.KeyPressMsg    { return tea.KeyPressMsg{Code: tea.KeyEnter} }
func keyEsc() tea.KeyPressMsg      { return tea.KeyPressMsg{Code: tea.KeyEsc} }
func keyUp() tea.KeyPressMsg       { return tea.KeyPressMsg{Code: tea.KeyUp} }
func keyDown() tea.KeyPressMsg     { return tea.KeyPressMsg{Code: tea.KeyDown} }
func keyCtrlC() tea.KeyPressMsg    { return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl} }
func keyCtrlN() tea.KeyPressMsg    { return tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl} }

func keyRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

func setInput(m *Model, f calc.Field, value string) {
	in := m.inputs[f]
	in.SetValue(value)
	m.inputs[f] = in
}

func viewLines(t *testing.T, m *Model) []string {
	t.Helper()
	return strings.Split(m.View().Content, "\n")
}

func TestDefaultsAndAcceptanceValues(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()

	if got := m.inputValue(baseField(calc.FieldFreightUnitPrice)); got != "700" {
		t.Errorf("freight price = %q", got)
	}
	if got := m.inputValue(productField(calc.FieldProductQuantity, 0)); got != "90" {
		t.Errorf("product quantity = %q", got)
	}

	press(t, m, keyEnter())
	if m.result == nil {
		t.Fatal("result is nil after Enter")
	}
	if s := calc.FormatCurrency(m.result.Total); s != "¥ 2558.59" {
		t.Errorf("total = %q", s)
	}

	view := m.View().Content
	for _, want := range []string{"1470.00", "947.59", "141.00", "0.00", "应付金额", "¥ 2558.59"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func TestFocusOrderWraps(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()

	want := m.targets()
	if got := m.focus; got != fieldTarget(baseField(calc.FieldFreightUnitPrice)) {
		t.Fatalf("initial focus = %+v", got)
	}
	for i := 1; i < len(want); i++ {
		press(t, m, keyTab())
		if m.focus != want[i] {
			t.Fatalf("after %d Tab: focus = %+v, want %+v", i, m.focus, want[i])
		}
	}
	press(t, m, keyTab())
	if m.focus != want[0] {
		t.Fatalf("focus did not wrap: %+v", m.focus)
	}
	press(t, m, keyShiftTab())
	if m.focus != want[len(want)-1] {
		t.Fatalf("Shift+Tab did not wrap backwards: %+v", m.focus)
	}
	press(t, m, keyUp())
	if m.focus != want[len(want)-2] {
		t.Fatalf("Up did not move: %+v", m.focus)
	}
	press(t, m, keyDown())
	if m.focus != want[len(want)-1] {
		t.Fatalf("Down did not move: %+v", m.focus)
	}
}

func TestNavigateFromProductFieldsToRemove(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	press(t, m, keyCtrlN()) // two products

	// Walk from the first product price and check remove comes after quantity.
	for m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 0)) {
		press(t, m, keyTab())
	}
	press(t, m, keyTab())
	if m.focus != fieldTarget(productField(calc.FieldProductQuantity, 0)) {
		t.Fatalf("focus = %+v, want first product quantity", m.focus)
	}
	press(t, m, keyTab())
	if m.focus != (focusTarget{kind: focusRemove, row: 0}) {
		t.Fatalf("focus = %+v, want first product remove", m.focus)
	}
}

func TestFirstErrorGetsFocusAndIsShown(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	setInput(m, baseField(calc.FieldFreightUnitPrice), "")
	setInput(m, productField(calc.FieldProductQuantity, 0), "1.5")
	m.setFocus(fieldTarget(baseField(calc.FieldDiscountUnitPrice)))

	press(t, m, keyEnter())
	if m.result != nil {
		t.Fatal("result should be cleared on validation failure")
	}
	if len(m.errors) != 2 {
		t.Fatalf("errors = %v", m.errors)
	}
	if m.focus != fieldTarget(baseField(calc.FieldFreightUnitPrice)) {
		t.Errorf("focus = %+v, want first error", m.focus)
	}

	view := m.View().Content
	for _, want := range []string{"! 运费单价请输入数字", "! 第 1 个产品数量请输入整数", "有 2 处输入需要修正"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func TestEditingClearsFieldErrorAndResult(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()

	press(t, m, keyEnter())
	if m.result == nil {
		t.Fatal("expected result")
	}
	press(t, m, keyRune('1'))
	if m.result != nil {
		t.Error("result should clear after editing")
	}
	if got := m.inputValue(baseField(calc.FieldFreightUnitPrice)); got != "7001" {
		t.Errorf("value = %q", got)
	}

	// Field error clears when the field changes. Product errors clear for the
	// whole row, matching the original.
	setInput(m, baseField(calc.FieldFreightUnitPrice), "")
	setInput(m, productField(calc.FieldProductUnitPrice, 0), "")
	setInput(m, productField(calc.FieldProductQuantity, 0), "x")
	press(t, m, keyEnter())
	if len(m.errors) != 3 {
		t.Fatalf("errors = %v", m.errors)
	}
	press(t, m, keyRune('7')) // focus is the first error: freight price
	if _, ok := m.errors[baseField(calc.FieldFreightUnitPrice)]; ok {
		t.Error("freight error should clear")
	}
	if len(m.errors) != 2 {
		t.Errorf("other errors should remain: %v", m.errors)
	}

	// Editing either product field clears both errors on that row.
	m.setFocus(fieldTarget(productField(calc.FieldProductQuantity, 0)))
	press(t, m, keyRune('1'))
	if len(m.errors) != 0 {
		t.Errorf("product row errors should clear together: %v", m.errors)
	}
}

func TestAddAndRemoveProducts(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()

	press(t, m, keyCtrlN())
	if len(m.products) != 2 {
		t.Fatalf("products = %v", m.products)
	}
	if m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 1)) {
		t.Errorf("focus = %+v, want new product price", m.focus)
	}
	if got := m.inputValue(productField(calc.FieldProductUnitPrice, 1)); got != "0" {
		t.Errorf("new price = %q", got)
	}

	press(t, m, keyTab())
	press(t, m, keyTab())
	if m.focus != (focusTarget{kind: focusRemove, row: 1}) {
		t.Fatalf("focus = %+v, want remove of row 1", m.focus)
	}
	press(t, m, keyEnter())
	if len(m.products) != 1 || m.products[0] != 0 {
		t.Fatalf("products = %v", m.products)
	}
	if m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 0)) {
		t.Errorf("focus lost after removal: %+v", m.focus)
	}

	// Removing a middle row keeps stable IDs and focuses the next row.
	press(t, m, keyCtrlN())
	press(t, m, keyCtrlN())
	if len(m.products) != 3 {
		t.Fatalf("products = %v", m.products)
	}
	press(t, m, keyCtrlN()) // fourth row; products are [0 2 3 4]
	m.setFocus(focusTarget{kind: focusRemove, row: 2})
	press(t, m, keyEnter())
	if len(m.products) != 3 || m.products[0] != 0 || m.products[1] != 3 || m.products[2] != 4 {
		t.Fatalf("products after middle removal = %v", m.products)
	}
	if m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 3)) {
		t.Errorf("focus = %+v, want next row price", m.focus)
	}
}

func TestEnterOnAddProductRowAdds(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	for m.focus.kind != focusAdd {
		press(t, m, keyTab())
	}
	press(t, m, keyEnter())
	if len(m.products) != 2 {
		t.Fatalf("products = %v", m.products)
	}
	if m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 1)) {
		t.Errorf("focus = %+v, want the new product price", m.focus)
	}
}

func findHit(t *testing.T, m *Model, target focusTarget) hitRegion {
	t.Helper()
	return findTarget(t, m, target)
}

func findTarget(t *testing.T, m *Model, target focusTarget) hitRegion {
	t.Helper()
	for _, hit := range m.hits {
		if hit.target == target {
			return hit
		}
	}
	t.Fatalf("no hit region for %+v", target)
	return hitRegion{}
}

func TestLastProductCannotBeRemoved(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	for _, target := range m.targets() {
		if target.kind == focusRemove {
			t.Fatalf("single row exposes remove target: %+v", target)
		}
	}
	m.removeProduct(0)
	if len(m.products) != 1 {
		t.Fatalf("products = %v", m.products)
	}
}

func TestSectionTotalsAndTotalBarAtNarrow(t *testing.T) {
	m := newTestModel(64, 24)
	m.Init()
	press(t, m, keyEnter())
	if m.result == nil {
		t.Fatal("expected result")
	}
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"应付金额", "¥ 2558.59"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
	bar := rawLineWith(m.View().Content, "应付金额")
	if hasReverse(bar) || strings.Contains(bar, "\x1b[48") {
		t.Error("payable total must not paint a background")
	}

	// Editing is never blocked and clears the settlement.
	press(t, m, keyRune('1'))
	if m.result != nil {
		t.Error("editing should clear the result")
	}
	if strings.Contains(ansi.Strip(m.View().Content), "应付金额") {
		t.Error("payable display should disappear when the result is cleared")
	}
}
func hasReverse(line string) bool {
	return strings.Contains(line, "\x1b[7m") || strings.Contains(line, ";7m")
}

func rawLineWith(view, needle string) string {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(ansi.Strip(line), needle) {
			return line
		}
	}
	return ""
}

func TestRulesAlwaysVisibleAtBottom(t *testing.T) {
	formulas := []string{
		"运费 = 运费单价 × 货物体积",
		"税金 = 产品申报总额 × 报税% × 税率% × 汇率",
		"贴标 = 产品总数量 × 小标单价 + 箱数 × 大标单价",
		"优惠 = 优惠单价 × 货物体积",
		"应付 = 运费 + 税金 + 贴标 - 优惠",
	}
	for _, size := range [][2]int{{64, 20}, {80, 24}, {100, 30}} {
		m := newTestModel(size[0], size[1])
		m.Init()
		lines := viewLines(t, m)

		rulesLine := -1
		footerLine := -1
		formulaLines := map[int]bool{}
		for i, line := range lines {
			line = ansi.Strip(line)
			if strings.Contains(line, "计算规则") {
				rulesLine = i
			}
			if strings.Contains(line, "下一项") {
				footerLine = i
			}
			for _, formula := range formulas {
				if strings.Contains(line, formula) {
					formulaLines[i] = true
				}
			}
		}
		if rulesLine < 0 {
			t.Fatalf("%dx%d rules header missing", size[0], size[1])
		}
		if footerLine < 0 {
			t.Fatalf("%dx%d footer missing", size[0], size[1])
		}
		if len(formulaLines) != len(formulas) {
			t.Errorf("%dx%d formulas need one line each: lines=%v formulas=%d", size[0], size[1], formulaLines, len(formulas))
		}
		for line := range formulaLines {
			if line <= rulesLine || line >= footerLine {
				t.Errorf("%dx%d formula on line %d outside rules section (%d..%d)", size[0], size[1], line, rulesLine, footerLine)
			}
		}
	}
}
func TestNegativeTotalAndOverflow(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	setInput(m, baseField(calc.FieldDiscountUnitPrice), "10000")
	press(t, m, keyEnter())
	if m.result == nil {
		t.Fatal("expected result")
	}
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "应付金额") || !strings.Contains(view, "-21000.00") {
		t.Errorf("negative settlement missing from view")
	}

	setInput(m, baseField(calc.FieldFreightUnitPrice), "1e308")
	setInput(m, baseField(calc.FieldVolume), "2.1")
	press(t, m, keyEnter())
	if m.result != nil {
		t.Error("overflow must not render a result")
	}
	if m.calcErr != overflowMessage {
		t.Errorf("calcErr = %q", m.calcErr)
	}
	view = m.View().Content
	if !strings.Contains(view, overflowMessage) {
		t.Error("overflow message missing")
	}
	if strings.Contains(view, "Inf") {
		t.Error("overflow leaked Inf into the view")
	}
}

func TestTooSmallWindow(t *testing.T) {
	m := newTestModel(63, 19)
	view := m.View().Content
	for _, want := range []string{"窗口过小", "64 列 × 20 行", "63 列 × 19 行"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func TestMouseClickFocusesField(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	_ = m.View()

	hit := findHit(t, m, fieldTarget(baseField(calc.FieldVolume)))
	send(t, m, tea.MouseClickMsg{X: hit.x0 + 1, Y: hit.y, Button: tea.MouseLeft})
	if m.focus != fieldTarget(baseField(calc.FieldVolume)) {
		t.Errorf("focus = %+v, want volume", m.focus)
	}

	// The pair layout has two hit columns on one line.
	p := newTestModel(80, 24)
	p.Init()
	_ = p.View()
	price := findHit(t, p, fieldTarget(baseField(calc.FieldFreightUnitPrice)))
	volume := findHit(t, p, fieldTarget(baseField(calc.FieldVolume)))
	if volume.x0 <= price.x0 || volume.y != price.y {
		t.Fatalf("pair layout hits overlap: price=%+v volume=%+v", price, volume)
	}
	send(t, p, tea.MouseClickMsg{X: volume.x0 + 1, Y: volume.y, Button: tea.MouseLeft})
	if p.focus != fieldTarget(baseField(calc.FieldVolume)) {
		t.Errorf("pair focus = %+v, want volume", p.focus)
	}
}

func TestRemoveFocusIsExplicit(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	press(t, m, keyCtrlN())

	m.setFocus(focusTarget{kind: focusRemove, row: 1})
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "› [ 移除 ]") {
		t.Error("focused remove action is not marked locally")
	}
	if !strings.Contains(view, "Enter 移除") {
		t.Error("footer does not say Enter 移除")
	}

	m.setFocus(fieldTarget(productField(calc.FieldProductUnitPrice, 1)))
	view = ansi.Strip(m.View().Content)
	if strings.Contains(view, "› [ 移除 ]") {
		t.Error("unfocused remove action should not keep the local caret")
	}
	if !strings.Contains(view, "Enter 计算") {
		t.Error("footer should return to Enter 计算")
	}

	m.setFocus(focusTarget{kind: focusAdd})
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Enter 添加") {
		t.Error("footer should say Enter 添加 on the add row")
	}
}

func TestComputedTotalsUseGoldForeground(t *testing.T) {
	m := New(Options{Theme: ThemeDark, Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.Init()
	press(t, m, keyEnter())

	line := rawLineWith(m.View().Content, "1470.00")
	if !strings.Contains(line, "38;2;230;180;80") && !strings.Contains(line, "38;5;179") {
		t.Fatalf("computed total is not gold: %q", line)
	}
	if strings.Contains(line, "\x1b[48") || hasReverse(line) {
		t.Errorf("computed total paints a background: %q", line)
	}
}

func TestMouseClickAddAndRemove(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	_ = m.View()

	add := findTarget(t, m, focusTarget{kind: focusAdd})
	send(t, m, tea.MouseClickMsg{X: add.x0 + 1, Y: add.y, Button: tea.MouseLeft})
	if len(m.products) != 2 {
		t.Fatalf("products = %v", m.products)
	}
	if m.focus != fieldTarget(productField(calc.FieldProductUnitPrice, 1)) {
		t.Errorf("focus = %+v, want new product price", m.focus)
	}

	_ = m.View()
	remove := findTarget(t, m, focusTarget{kind: focusRemove, row: 1})
	send(t, m, tea.MouseClickMsg{X: remove.x0 + 1, Y: remove.y, Button: tea.MouseLeft})
	if len(m.products) != 1 {
		t.Errorf("products after mouse remove = %v", m.products)
	}
}

func TestMouseWheelScrollsFormAndTabRecenters(t *testing.T) {
	m := newTestModel(64, 20)
	m.Init()
	view := m.View().Content
	if !strings.Contains(view, "运费单价") {
		t.Fatal("top of the form should be visible")
	}
	if !strings.Contains(view, "↓") {
		t.Error("missing the scroll-down cue")
	}
	for range 4 {
		send(t, m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	view = m.View().Content
	if !strings.Contains(view, "优惠单价") {
		t.Error("wheel did not scroll to the bottom of the form")
	}
	if !strings.Contains(view, "↑") {
		t.Error("missing the scroll-up cue")
	}

	discount := findHit(t, m, fieldTarget(baseField(calc.FieldDiscountUnitPrice)))
	send(t, m, tea.MouseClickMsg{X: discount.x0 + 1, Y: discount.y, Button: tea.MouseLeft})
	if m.focus != fieldTarget(baseField(calc.FieldDiscountUnitPrice)) {
		t.Fatalf("click after scrolling focused %+v", m.focus)
	}

	press(t, m, keyTab()) // wraps back to the first field
	view = m.View().Content
	if !strings.Contains(view, "货物体积") || !strings.Contains(view, "运费单价") {
		t.Error("keyboard focus did not recenter the form")
	}
	if !strings.Contains(view, "↓") {
		t.Error("missing the scroll-down cue after recentering")
	}
}

func TestViewFitsEverySupportedSize(t *testing.T) {
	sizes := []struct{ width, height int }{
		{64, 20},
		{80, 20},
		{80, 24},
		{100, 20},
		{100, 30},
		{120, 34},
	}
	states := []struct {
		name  string
		setup func(*Model)
	}{
		{"idle", func(*Model) {}},
		{"result", func(m *Model) {
			press(t, m, keyEnter())
		}},
		{"errors", func(m *Model) {
			setInput(m, baseField(calc.FieldFreightUnitPrice), "")
			setInput(m, productField(calc.FieldProductUnitPrice, 0), "x")
			press(t, m, keyEnter())
		}},
		{"remove", func(m *Model) {
			press(t, m, keyCtrlN())
			m.setFocus(focusTarget{kind: focusRemove, row: 1})
		}},
	}
	for _, size := range sizes {
		for _, state := range states {
			m := newTestModel(size.width, size.height)
			m.Init()
			state.setup(m)
			lines := viewLines(t, m)
			label := fmt.Sprintf("%dx%d/%s", size.width, size.height, state.name)
			if len(lines) != size.height {
				t.Errorf("%s: %d lines, want %d", label, len(lines), size.height)
			}
			for i, line := range lines {
				if w := lipgloss.Width(line); w > size.width {
					t.Errorf("%s: line %d width %d > %d: %q", label, i, w, size.width, line)
				}
			}
		}
	}
}

func TestSectionSeparators(t *testing.T) {
	m := newTestModel(100, 30)
	m.Init()
	press(t, m, keyEnter())
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")

	separators := 0
	lastSeparator := -1
	discountLine := -1
	totalLine := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && strings.Trim(trimmed, "┄") == "" {
			separators++
			lastSeparator = i
		}
		if strings.HasPrefix(line, " 优惠") && !strings.Contains(line, "=") {
			discountLine = i
		}
		if strings.Contains(line, "应付金额") {
			totalLine = i
		}
	}
	if separators != 5 {
		t.Fatalf("separator count = %d, want 5", separators)
	}
	if !(discountLine < lastSeparator && lastSeparator < totalLine) {
		t.Fatalf("total not below discount separator: discount=%d sep=%d total=%d", discountLine, lastSeparator, totalLine)
	}
}

func TestNarrowPrimaryAutoScrollsToTotal(t *testing.T) {
	m := newTestModel(80, 24)
	m.Init()
	if !strings.Contains(m.View().Content, "↓") {
		t.Fatal("80x24 should scroll before the total is visible")
	}
	press(t, m, keyEnter())
	if !strings.Contains(m.View().Content, "应付金额") {
		t.Error("calculation should scroll the payable row into view")
	}
}

func TestSectionTotalsAtWide(t *testing.T) {
	m := newTestModel(100, 30)
	m.Init()
	before := ansi.Strip(m.View().Content)
	if strings.Contains(before, "1470.00") {
		t.Fatal("amounts should be blank before calculation")
	}
	press(t, m, keyEnter())
	view := ansi.Strip(m.View().Content)

	want := map[string]string{
		" 运费":   "1470.00",
		" 税金":   "947.59",
		" 产品明细": "809910.00",
		" 贴标费用": "141.00",
		" 优惠":   "0.00",
	}
	for prefix, amount := range want {
		found := false
		for _, line := range strings.Split(view, "\n") {
			if strings.HasPrefix(line, prefix) && strings.Contains(line, amount) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("section %q missing total %q", strings.TrimSpace(prefix), amount)
		}
	}
	barFound := false
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "应付金额") {
			barFound = true
		}
	}
	if !barFound {
		t.Error("payable total label missing")
	}
	bar := rawLineWith(m.View().Content, "应付金额")
	if hasReverse(bar) || strings.Contains(bar, "\x1b[48") {
		t.Error("payable total must not paint a background")
	}
}

func TestPayableTotalUsesRedForeground(t *testing.T) {
	m := New(Options{Theme: ThemeDark, Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.Init()
	press(t, m, keyEnter())

	bar := rawLineWith(m.View().Content, "应付金额")
	if !strings.Contains(bar, "38;2;227;129;121") && !strings.Contains(bar, "38;5;174") {
		t.Fatalf("payable total is not red: %q", bar)
	}
	if hasReverse(bar) || strings.Contains(bar, "\x1b[48") {
		t.Errorf("payable total paints a background: %q", bar)
	}
}
func TestPrimarySizesShowEveryField(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {120, 34}} {
		m := newTestModel(size[0], size[1])
		m.Init()
		view := m.View().Content
		for _, want := range []string{"运费单价", "箱数", "优惠单价"} {
			if !strings.Contains(view, want) {
				t.Errorf("%dx%d missing %q", size[0], size[1], want)
			}
		}
		if strings.Contains(view, "↓") {
			t.Errorf("%dx%d unexpectedly scrolls", size[0], size[1])
		}
	}
}

func TestNoColorHasNoForegroundSequences(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	setInput(m, baseField(calc.FieldFreightUnitPrice), "")
	press(t, m, keyEnter())
	view := m.View().Content
	if strings.Contains(view, "\x1b[38") || strings.Contains(view, "\x1b[48") {
		t.Error("no-color view contains a color sequence")
	}
	for _, want := range []string{"›", "!", "有 1 处输入需要修正"} {
		if !strings.Contains(view, want) {
			t.Errorf("no-color view lost non-color cue %q", want)
		}
	}
}

func TestNarrowFormScrollsToFocus(t *testing.T) {
	m := newTestModel(80, 20)
	m.Init()

	if !strings.Contains(m.View().Content, "运费单价") {
		t.Fatal("first field should be visible at the top")
	}
	m.setFocus(fieldTarget(baseField(calc.FieldDiscountUnitPrice)))
	if !strings.Contains(m.View().Content, "优惠单价") {
		t.Error("focus should scroll into view")
	}

	// Added rows must remain reachable through scrolling.
	for range 5 {
		press(t, m, keyCtrlN())
	}
	if !strings.Contains(m.View().Content, "+ 添加产品") {
		t.Error("add-product row should be visible when focused")
	}
}

func TestCtrlCQuits(t *testing.T) {
	m := newTestModel(80, 24)
	m.Init()
	cmd := press(t, m, keyCtrlC())
	if cmd == nil {
		t.Fatal("ctrl+c returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c returned %T, want tea.QuitMsg", cmd())
	}
}

func TestEscDoesNothingOnMainScreen(t *testing.T) {
	m := newTestModel(80, 24)
	m.Init()
	press(t, m, keyEnter())
	press(t, m, keyEsc())
	press(t, m, keyEsc())
	if m.result == nil {
		t.Error("Esc should leave the result untouched")
	}
}

func TestBackgroundColorUpdatesAutoTheme(t *testing.T) {
	m := New(Options{Theme: ThemeAuto, Dark: true})
	if !m.theme.Dark {
		t.Fatal("initial theme should be dark")
	}
	send(t, m, tea.BackgroundColorMsg{Color: lipgloss.Color("#ffffff")})
	if m.theme.Dark {
		t.Error("theme did not switch to light")
	}
	if m.inputs[baseField(calc.FieldFreightUnitPrice)].Styles().Focused.Text.GetForeground() == nil {
		t.Error("input styles were not rebuilt")
	}

	fixed := New(Options{Theme: ThemeLight, Dark: true})
	send(t, fixed, tea.BackgroundColorMsg{Color: lipgloss.Color("#000000")})
	if fixed.theme.Dark {
		t.Error("explicit light theme should ignore the terminal background")
	}
}

func TestExplicitThemesKeepFocusAndErrorCues(t *testing.T) {
	render := func(mode ThemeMode) string {
		m := New(Options{Theme: mode, Dark: mode != ThemeLight})
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
		m.Init()
		setInput(m, baseField(calc.FieldFreightUnitPrice), "")
		press(t, m, keyEnter())
		return m.View().Content
	}

	light := render(ThemeLight)
	dark := render(ThemeDark)
	if light == dark {
		t.Error("light and dark themes render identical output")
	}
	for name, view := range map[string]string{"light": light, "dark": dark} {
		for _, cue := range []string{"›", "! 运费单价请输入数字"} {
			if !strings.Contains(view, cue) {
				t.Errorf("%s theme lost cue %q", name, cue)
			}
		}
	}
}

func TestInputFiltersNonNumericKeys(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	field := baseField(calc.FieldFreightUnitPrice)

	for _, r := range []rune{'a', '-', ' ', 'e', '中'} {
		press(t, m, keyRune(r))
		if got := m.inputValue(field); got != "700" {
			t.Fatalf("key %q changed value to %q", r, got)
		}
	}

	press(t, m, keyRune('7'))
	press(t, m, keyRune('.'))
	press(t, m, keyRune('.'))
	press(t, m, keyRune('5'))
	if got := m.inputValue(field); got != "7007.5" {
		t.Errorf("value = %q, want %q", got, "7007.5")
	}
}

func TestIntegerFieldsRejectDecimalPoint(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	qty := productField(calc.FieldProductQuantity, 0)
	m.setFocus(fieldTarget(qty))
	setInput(m, qty, "")

	press(t, m, keyRune('.'))
	press(t, m, keyRune('1'))
	press(t, m, keyRune('2'))
	press(t, m, keyRune('.'))
	if got := m.inputValue(qty); got != "12" {
		t.Errorf("quantity = %q, want %q", got, "12")
	}

	setInput(m, qty, "")
	send(t, m, tea.PasteMsg{Content: "1.5"})
	if got := m.inputValue(qty); got != "15" {
		t.Errorf("pasted quantity = %q, want %q", got, "15")
	}
}

func TestDecimalFieldsAcceptOneDotAndFilterPaste(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	field := baseField(calc.FieldFreightUnitPrice)

	setInput(m, field, "")
	send(t, m, tea.PasteMsg{Content: "1,2.3.4"})
	if got := m.inputValue(field); got != "12.34" {
		t.Errorf("pasted value = %q, want %q", got, "12.34")
	}

	setInput(m, field, "1.2")
	send(t, m, tea.PasteMsg{Content: ".5"})
	if got := m.inputValue(field); got != "1.25" {
		t.Errorf("value after extra dot = %q, want %q", got, "1.25")
	}

	setInput(m, field, "1")
	press(t, m, tea.KeyPressMsg{Code: tea.KeyExtended, Text: "2a3"})
	if got := m.inputValue(field); got != "123" {
		t.Errorf("multi-rune key = %q, want %q", got, "123")
	}
}

func TestRejectedKeyDoesNotClearResult(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	press(t, m, keyEnter())
	if m.result == nil {
		t.Fatal("expected result")
	}
	press(t, m, keyRune('a'))
	if m.result == nil {
		t.Error("rejected key should not clear the result")
	}
	press(t, m, keyRune('1'))
	if m.result != nil {
		t.Error("accepted key should clear the result")
	}
}

func TestInputLengthIsCapped(t *testing.T) {
	m := newTestModel(120, 34)
	m.Init()
	field := baseField(calc.FieldFreightUnitPrice)
	setInput(m, field, "")
	send(t, m, tea.PasteMsg{Content: "12345678901234567890"})
	if got := m.inputValue(field); len(got) > 14 {
		t.Errorf("value length = %d, want <= 14 (%q)", len(got), got)
	}
}

func TestMaximumInputStillFits(t *testing.T) {
	for _, size := range [][2]int{{64, 20}, {80, 24}, {100, 30}} {
		m := newTestModel(size[0], size[1])
		m.Init()
		full := "99999999999999"
		for _, f := range []calc.Field{
			baseField(calc.FieldFreightUnitPrice),
			baseField(calc.FieldVolume),
			baseField(calc.FieldExchangeRate),
			baseField(calc.FieldSmallLabelPrice),
			baseField(calc.FieldLargeLabelPrice),
			productField(calc.FieldProductUnitPrice, 0),
			productField(calc.FieldProductQuantity, 0),
		} {
			setInput(m, f, full)
		}
		press(t, m, keyEnter())
		for i, line := range viewLines(t, m) {
			if w := lipgloss.Width(line); w > size[0] {
				t.Errorf("%dx%d line %d width %d > %d", size[0], size[1], i, w, size[0])
			}
		}
	}
}
