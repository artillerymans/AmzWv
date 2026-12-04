package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/artillerymans/amzwv/internal/calc"
)

const (
	minWidth          = 64
	minHeight         = 20
	wideBreakpoint    = 80
	fieldMaxWidth     = 76
	inputWidth        = 10
	labelWidth        = 8
	focusMarkerWidth  = 2
	productIndexWidth = 2
	inlineLabelWidth  = 5
)

type fieldSpec struct {
	field calc.Field
	label string
	unit  string
}

var (
	specFreightPrice    = fieldSpec{baseField(calc.FieldFreightUnitPrice), "运费单价", "元/立方"}
	specVolume          = fieldSpec{baseField(calc.FieldVolume), "货物体积", "立方"}
	specDeclarationRate = fieldSpec{baseField(calc.FieldDeclarationRate), "报税比例", "%"}
	specTaxRate         = fieldSpec{baseField(calc.FieldTaxRate), "税率", "%"}
	specExchangeRate    = fieldSpec{baseField(calc.FieldExchangeRate), "汇率", "兑换比例"}
	specSmallLabelPrice = fieldSpec{baseField(calc.FieldSmallLabelPrice), "小标单价", "元/个"}
	specLargeLabelPrice = fieldSpec{baseField(calc.FieldLargeLabelPrice), "大标单价", "元/箱"}
	specBoxCount        = fieldSpec{baseField(calc.FieldBoxCount), "箱数", "箱"}
	specDiscountPrice   = fieldSpec{baseField(calc.FieldDiscountUnitPrice), "优惠单价", "元/立方"}
)

// View renders the screen.
func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m *Model) render() string {
	if m.width < minWidth || m.height < minHeight {
		m.hits = m.hits[:0]
		return m.renderTooSmall()
	}

	footer := m.renderFooter()
	m.hits = m.hits[:0]

	header := m.renderHeader()
	rules := m.renderRules()
	m.bodyTop = len(header)
	bodyHeight := m.height - len(header) - len(rules) - len(footer)
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	body := m.renderBody(bodyHeight)
	lines := make([]string, 0, m.height)
	lines = append(lines, header...)
	lines = append(lines, body...)
	lines = append(lines, rules...)
	lines = append(lines, footer...)

	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	for len(lines) < m.height {
		lines = append(lines, spaces(m.width))
	}
	for i := range lines {
		lines[i] = padRight(lines[i], m.width)
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderTooSmall() string {
	w, h := m.width, m.height
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	lines := []string{
		m.theme.inkBold().Render("窗口过小"),
		m.theme.sand().Render("请调整终端至至少 64 列 × 20 行"),
		m.theme.sand().Render(fmt.Sprintf("当前 %d 列 × %d 行", m.width, m.height)),
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n"))
}

func (m *Model) renderHeader() []string {
	title := padRight(" "+m.theme.inkBold().Render("AMZ 水票计算"), m.width)
	return []string{title, m.theme.moss().Render(strings.Repeat("═", m.width))}
}

func (m *Model) renderFooter() []string {
	var parts []string
	if m.width >= wideBreakpoint {
		parts = []string{
			m.keyHint("Tab", "下一项"),
			m.keyHint("Shift+Tab", "上一项"),
			m.keyHint("Enter", m.enterAction()),
			m.keyHint("Ctrl+N", "添加产品"),
			m.keyHint("Ctrl+C", "退出"),
		}
	} else {
		parts = []string{
			m.keyHint("Tab", "下一项"),
			m.keyHint("Enter", m.enterAction()),
			m.keyHint("Ctrl+N", "添加产品"),
			m.keyHint("Ctrl+C", "退出"),
		}
	}
	return []string{padRight(" "+strings.Join(parts, "   "), m.width)}
}

func (m *Model) keyHint(key, description string) string {
	return m.theme.indigoBold().Render(key) + " " + m.theme.sand().Render(description)
}

func (m *Model) enterAction() string {
	switch m.focus.kind {
	case focusRemove:
		return "移除"
	case focusAdd:
		return "添加"
	default:
		return "计算"
	}
}

func (m *Model) renderBody(height int) []string {
	if height <= 0 {
		return nil
	}
	return m.formWindow(m.width, height)
}

func (m *Model) renderRules() []string {
	lines := []string{" " + m.theme.mossLabel().Render("计算规则")}
	formulas := []string{
		"运费 = 运费单价 × 货物体积",
		"税金 = 产品申报总额 × 报税% × 税率% × 汇率",
		"贴标 = 产品总数量 × 小标单价 + 箱数 × 大标单价",
		"优惠 = 优惠单价 × 货物体积",
		"应付 = 运费 + 税金 + 贴标 - 优惠",
	}
	for _, formula := range formulas {
		lines = append(lines, "  "+m.theme.sand().Render(formula))
	}
	return lines
}

func (m *Model) formWindow(width, height int) []string {
	fieldWidth := width - 2
	if fieldWidth > fieldMaxWidth {
		fieldWidth = fieldMaxWidth
	}
	pair := width >= wideBreakpoint
	content := m.buildForm(width, fieldWidth, pair)
	offset := m.formOffset(content, height)

	lines := make([]string, 0, height)
	for i := offset; i < len(content) && len(lines) < height; i++ {
		y := m.bodyTop + len(lines)
		for _, hit := range content[i].hits {
			m.hits = append(m.hits, hitRegion{
				x0: hit.x0, x1: hit.x1, y: y, target: hit.target,
			})
		}
		lines = append(lines, padRight(content[i].text, width))
	}
	for len(lines) < height {
		lines = append(lines, spaces(width))
	}
	if offset > 0 {
		lines[0] = m.leftCue(lines[0], "↑")
	}
	if offset+height < len(content) {
		lines[len(lines)-1] = m.leftCue(lines[len(lines)-1], "↓")
	}
	return lines
}

func (m *Model) leftCue(line, cue string) string {
	if strings.HasPrefix(line, " ") {
		return m.theme.indigo().Render(cue) + line[1:]
	}
	return m.theme.indigo().Render(cue) + line
}

func (m *Model) formOffset(content []formLine, height int) int {
	maxOffset := len(content) - height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.scrollToBottom {
		m.scrollToBottom = false
		m.scroll = maxOffset
	} else if m.scrollToFocus {
		m.scrollToFocus = false
		m.scroll = 0
		if line := m.focusLine(content); line >= 0 {
			m.scroll = clampInt(line-height/2, 0, maxOffset)
		}
	}
	m.scroll = clampInt(m.scroll, 0, maxOffset)
	return m.scroll
}

func (m *Model) focusLine(content []formLine) int {
	for i, line := range content {
		for _, anchor := range line.anchors {
			if anchor == m.focus {
				return i
			}
		}
	}
	return -1
}

type lineHit struct {
	target focusTarget
	x0, x1 int
}

type formLine struct {
	text    string
	anchors []focusTarget
	hits    []lineHit
}

type formBuilder struct {
	m           *Model
	screenWidth int
	fieldWidth  int
	lines       []formLine
}

func (b *formBuilder) add(text string, anchors ...focusTarget) {
	b.line(text, anchors, nil)
}

func (b *formBuilder) line(text string, anchors []focusTarget, hits []lineHit) {
	b.lines = append(b.lines, formLine{text: text, anchors: anchors, hits: hits})
}

func (b *formBuilder) separator() {
	width := b.screenWidth - 1
	if width < 0 {
		width = 0
	}
	b.add(" " + b.m.theme.moss().Render(strings.Repeat("┄", width)))
}

func (b *formBuilder) sectionAmount(title, prefix, amount string, show bool) {
	left := " " + b.m.theme.mossLabel().Render(title)
	if !show || amount == "" {
		b.add(left)
		return
	}
	right := b.m.theme.sand().Render(prefix) + b.m.theme.goldBold().Render(amount)
	gap := b.screenWidth - lipgloss.Width(left) - lipgloss.Width(right) - 1
	if gap < 1 {
		gap = 1
	}
	b.add(left + spaces(gap) + right)
}

func (b *formBuilder) single(spec fieldSpec) {
	target := fieldTarget(spec.field)
	b.line(
		" "+b.m.fieldCell(spec, b.fieldWidth-1),
		[]focusTarget{target},
		[]lineHit{{target: target, x0: 1, x1: b.fieldWidth}},
	)
	if e := b.m.errorText(spec.field); e != "" {
		b.add("  " + e)
	}
}

func (b *formBuilder) pair(left, right fieldSpec) {
	inner := b.fieldWidth - 1
	leftWidth := inner / 2
	rightWidth := inner - leftWidth
	leftTarget := fieldTarget(left.field)
	rightTarget := fieldTarget(right.field)
	b.line(
		" "+b.m.fieldCell(left, leftWidth)+b.m.fieldCell(right, rightWidth),
		[]focusTarget{leftTarget, rightTarget},
		[]lineHit{
			{target: leftTarget, x0: 1, x1: 1 + leftWidth},
			{target: rightTarget, x0: 1 + leftWidth, x1: b.fieldWidth},
		},
	)
	leftErr := b.m.errorText(left.field)
	rightErr := b.m.errorText(right.field)
	if leftErr != "" || rightErr != "" {
		b.add(" " + padRight(leftErr, leftWidth) + padRight(rightErr, rightWidth))
	}
}

func (b *formBuilder) product(position, id int) {
	m := b.m
	price := productField(calc.FieldProductUnitPrice, id)
	quantity := productField(calc.FieldProductQuantity, id)

	rowFocused := m.focus.kind == focusField && m.focus.field.Row == id

	marker := "  "
	if rowFocused {
		marker = m.theme.indigoBold().Render("› ")
	}
	index := m.theme.mossBold().Render(fmt.Sprintf("%02d", position))

	priceLabel := m.theme.sand().Render("单价 ")
	if m.focus == fieldTarget(price) {
		priceLabel = m.theme.indigoBold().Render("单价 ")
	}
	quantityLabel := m.theme.sand().Render("数量 ")
	if m.focus == fieldTarget(quantity) {
		quantityLabel = m.theme.indigoBold().Render("数量 ")
	}

	remove := m.theme.sand().Render("  [ 移除 ]")
	if len(m.products) > 1 && m.focus.kind == focusRemove && m.focus.row == id {
		remove = m.theme.indigoBold().Render("› [ 移除 ]")
	}

	prefix := " " + marker + index + "  " +
		priceLabel + m.inputs[price].View() + "  " +
		m.theme.sand().Render("×") + "  " +
		quantityLabel + m.inputs[quantity].View()
	gap := b.fieldWidth - lipgloss.Width(prefix) - lipgloss.Width(remove)
	if gap < 1 {
		gap = 1
	}
	line := prefix + spaces(gap) + remove

	priceTarget := fieldTarget(price)
	quantityTarget := fieldTarget(quantity)
	anchors := []focusTarget{priceTarget, quantityTarget}

	priceX := 1 + focusMarkerWidth + productIndexWidth + 2
	priceEnd := priceX + inlineLabelWidth + inputWidth
	quantityX := priceEnd + 2 + 1 + 2
	quantityEnd := quantityX + inlineLabelWidth + inputWidth
	hits := []lineHit{
		{target: priceTarget, x0: priceX, x1: priceEnd},
		{target: quantityTarget, x0: quantityX, x1: quantityEnd},
	}
	if len(m.products) > 1 {
		removeTarget := focusTarget{kind: focusRemove, row: id}
		anchors = append(anchors, removeTarget)
		hits = append(hits, lineHit{
			target: removeTarget,
			x0:     b.fieldWidth - lipgloss.Width(remove),
			x1:     b.fieldWidth,
		})
	}
	b.line(line, anchors, hits)

	if e := m.errorText(price); e != "" {
		b.add("   " + e)
	}
	if e := m.errorText(quantity); e != "" {
		b.add("   " + e)
	}
}

func (b *formBuilder) addProduct() {
	m := b.m
	target := focusTarget{kind: focusAdd}
	marker := "  "
	text := m.theme.indigo().Render("+ 添加产品")
	if m.focus == target {
		marker = m.theme.indigoBold().Render("› ")
		text = m.theme.indigoBold().Render("+ 添加产品")
	}
	b.line(
		" "+marker+text,
		[]focusTarget{target},
		[]lineHit{{target: target, x0: 1, x1: 1 + focusMarkerWidth + lipgloss.Width("+ 添加产品")}},
	)
}

func (b *formBuilder) totalLine() {
	m := b.m
	label := " " + m.theme.redBold().Render("应付金额")
	right := m.theme.sand().Render("尚未计算")
	switch {
	case m.result != nil:
		right = m.theme.redBold().Render(calc.FormatCurrency(m.result.Total))
	case len(m.errors) > 0:
		right = m.theme.red().Render(fmt.Sprintf("有 %d 处输入需要修正", len(m.errors)))
	case m.calcErr != "":
		right = m.theme.red().Render(m.calcErr)
	}
	gap := b.screenWidth - lipgloss.Width(label) - lipgloss.Width(right) - 1
	if gap < 1 {
		gap = 1
	}
	b.add(label + spaces(gap) + right)
}

func (m *Model) buildForm(screenWidth, fieldWidth int, pair bool) []formLine {
	b := formBuilder{m: m, screenWidth: screenWidth, fieldWidth: fieldWidth}
	show := m.result != nil

	freight, tax, products, labeling, discount := "", "", "", "", ""
	if show {
		freight = calc.FormatAmount(m.result.Freight)
		tax = calc.FormatAmount(m.result.Tax)
		products = calc.FormatAmount(m.result.ProductValue)
		labeling = calc.FormatAmount(m.result.Labeling)
		discount = calc.FormatDiscount(m.result.Discount)
	}

	b.sectionAmount("运费", "", freight, show)
	if pair {
		b.pair(specFreightPrice, specVolume)
	} else {
		b.single(specFreightPrice)
		b.single(specVolume)
	}
	b.separator()

	b.sectionAmount("税金", "", tax, show)
	if pair {
		b.pair(specDeclarationRate, specTaxRate)
	} else {
		b.single(specDeclarationRate)
		b.single(specTaxRate)
	}
	b.single(specExchangeRate)
	b.separator()

	b.sectionAmount("产品明细", "申报 ", products, show)
	for i, id := range m.products {
		b.product(i+1, id)
	}
	b.addProduct()
	b.separator()

	b.sectionAmount("贴标费用", "", labeling, show)
	if pair {
		b.pair(specSmallLabelPrice, specLargeLabelPrice)
	} else {
		b.single(specSmallLabelPrice)
		b.single(specLargeLabelPrice)
	}
	b.single(specBoxCount)
	b.separator()

	b.sectionAmount("优惠", "", discount, show)
	b.single(specDiscountPrice)
	b.separator()
	b.totalLine()

	return b.lines
}
func (m *Model) fieldCell(spec fieldSpec, width int) string {
	focused := m.focus.kind == focusField && m.focus.field == spec.field
	marker := "  "
	labelStyle := m.theme.sand()
	if focused {
		marker = m.theme.indigoBold().Render("› ")
		labelStyle = m.theme.indigoBold()
	}
	text := marker +
		labelStyle.Render(padRight(spec.label, labelWidth)) + " " +
		m.inputs[spec.field].View() + " " +
		m.theme.sand().Render(spec.unit)
	return padRight(text, width)
}

func (m *Model) errorText(f calc.Field) string {
	msg := m.errors[f]
	if msg == "" {
		return ""
	}
	return m.theme.redBold().Render("! " + msg)
}

func padRight(s string, width int) string {
	if d := lipgloss.Width(s); d < width {
		return s + strings.Repeat(" ", width-d)
	}
	return s
}

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

func clampInt(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
