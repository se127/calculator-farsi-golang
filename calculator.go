package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	precisionDigits = 16
	maxEntryDigits  = 16
	maxHistoryItems = 50
	maxMemoryItems  = 20
	maxAdjusted     = 9999
)

var (
	errDivideByZero = errors.New("divide by zero")
	errInvalidInput = errors.New("invalid input")
	errOverflow     = errors.New("overflow")
)

// Operator is the symbol shown in the expression line for a pending binary operation.
type Operator string

const (
	opAdd Operator = "+"
	opSub Operator = "-"
	opMul Operator = "×"
	opDiv Operator = "÷"
)

// HistoryEntry is one completed calculation, newest first in CalculatorState.
type HistoryEntry struct {
	ID         int    `json:"id"`
	Expression string `json:"expression"`
	Result     string `json:"result"`
}

// MemoryItem is one remembered value. Index refers to its position in the memory list.
type MemoryItem struct {
	Index int    `json:"index"`
	Value string `json:"value"`
}

// CalculatorState is the complete view model sent to the frontend after every key press.
type CalculatorState struct {
	Display        string         `json:"display"`
	Expression     string         `json:"expression"`
	ActiveOperator string         `json:"activeOperator"`
	Error          bool           `json:"error"`
	HasMemory      bool           `json:"hasMemory"`
	History        []HistoryEntry `json:"history"`
	Memory         []MemoryItem   `json:"memory"`
	Theme          string         `json:"theme"`
}

type historyItem struct {
	ID         int    `json:"id"`
	Expression string `json:"expression"`
	Value      string `json:"value"`
}

type persistedState struct {
	History []historyItem `json:"history"`
	Memory  []string      `json:"memory"`
	NextID  int           `json:"nextId"`
	Theme   string        `json:"theme"`
}

type calculator struct {
	current       decimal.Decimal
	entry         string
	editing       bool
	accumulator   decimal.Decimal
	pending       Operator
	operandReady  bool
	prefix        string
	operandExpr   string
	lastOp        Operator
	lastOperand   decimal.Decimal
	hasLast       bool
	justEvaluated bool
	completedExpr string
	errorKind     error

	history []historyItem
	memory  []decimal.Decimal
	nextID  int
	theme   string
	dirty   bool
}

func newCalculator() *calculator {
	return &calculator{
		current: decimal.Zero,
		entry:   "0",
		nextID:  1,
		theme:   "light",
	}
}

func (c *calculator) resetCalculation() {
	c.current = decimal.Zero
	c.entry = "0"
	c.editing = false
	c.accumulator = decimal.Zero
	c.pending = ""
	c.operandReady = false
	c.prefix = ""
	c.operandExpr = ""
	c.lastOp = ""
	c.lastOperand = decimal.Zero
	c.hasLast = false
	c.justEvaluated = false
	c.completedExpr = ""
	c.errorKind = nil
}

func (c *calculator) press(key string) {
	switch {
	case strings.HasPrefix(key, "digit:"):
		d := strings.TrimPrefix(key, "digit:")
		if len(d) == 1 && d[0] >= '0' && d[0] <= '9' {
			c.handleDigit(d)
		}
	case key == "decimal":
		c.handleDecimal()
	case key == "op:+":
		c.handleOperator(opAdd)
	case key == "op:-":
		c.handleOperator(opSub)
	case key == "op:*":
		c.handleOperator(opMul)
	case key == "op:/":
		c.handleOperator(opDiv)
	case key == "equals":
		c.handleEquals()
	case key == "clear":
		c.resetCalculation()
	case key == "clearEntry":
		c.handleClearEntry()
	case key == "backspace":
		c.handleBackspace()
	case key == "negate":
		c.handleNegate()
	case key == "reciprocal":
		c.handleUnary("reciprocal")
	case key == "square":
		c.handleUnary("square")
	case key == "sqrt":
		c.handleUnary("sqrt")
	case key == "percent":
		c.handlePercent()
	case key == "memory:clear":
		c.memory = nil
		c.dirty = true
	case key == "memory:recall":
		c.recallMemory(0)
	case key == "memory:add":
		c.adjustMemory(false)
	case key == "memory:subtract":
		c.adjustMemory(true)
	case key == "memory:store":
		c.storeMemory()
	case key == "clearHistory":
		if len(c.history) > 0 {
			c.history = nil
			c.dirty = true
		}
	case strings.HasPrefix(key, "history:recall:"):
		if id, err := strconv.Atoi(strings.TrimPrefix(key, "history:recall:")); err == nil {
			c.recallHistory(id)
		}
	case strings.HasPrefix(key, "memory:recall:"):
		if i, err := strconv.Atoi(strings.TrimPrefix(key, "memory:recall:")); err == nil {
			c.recallMemory(i)
		}
	case strings.HasPrefix(key, "memory:remove:"):
		if i, err := strconv.Atoi(strings.TrimPrefix(key, "memory:remove:")); err == nil && i >= 0 && i < len(c.memory) {
			c.memory = append(c.memory[:i], c.memory[i+1:]...)
			c.dirty = true
		}
	case key == "theme:toggle":
		if c.theme == "dark" {
			c.theme = "light"
		} else {
			c.theme = "dark"
		}
		c.dirty = true
	}
}

func (c *calculator) handleDigit(d string) {
	if c.errorKind != nil {
		c.resetCalculation()
	}
	if c.justEvaluated {
		c.resetCalculation()
	}
	if c.pending != "" && !c.operandReady {
		c.entry = d
		c.current = mustParseEntry(d)
		c.editing = true
		c.operandReady = true
		c.operandExpr = ""
		return
	}
	if !c.editing {
		c.entry = d
		c.current = mustParseEntry(d)
		c.editing = true
		c.operandExpr = ""
		if c.pending == "" {
			c.prefix = ""
			c.accumulator = decimal.Zero
			c.hasLast = false
			c.lastOp = ""
			c.completedExpr = ""
		}
		return
	}
	if digitCount(c.entry) >= maxEntryDigits {
		return
	}
	switch c.entry {
	case "0":
		c.entry = d
	case "-0":
		c.entry = "-" + d
	default:
		c.entry += d
	}
	c.current = mustParseEntry(c.entry)
	if c.pending == "" {
		c.operandExpr = ""
		c.hasLast = false
		c.lastOp = ""
	}
}

func (c *calculator) handleDecimal() {
	if c.errorKind != nil {
		c.resetCalculation()
	}
	if c.justEvaluated {
		c.resetCalculation()
	}
	if c.pending != "" && !c.operandReady {
		c.entry = "0."
		c.current = decimal.Zero
		c.editing = true
		c.operandReady = true
		c.operandExpr = ""
		return
	}
	if !c.editing {
		c.entry = "0."
		c.current = decimal.Zero
		c.editing = true
		c.operandExpr = ""
		if c.pending == "" {
			c.prefix = ""
			c.accumulator = decimal.Zero
			c.hasLast = false
			c.lastOp = ""
			c.completedExpr = ""
		}
		return
	}
	if !strings.Contains(c.entry, ".") {
		c.entry += "."
	}
}

func (c *calculator) handleOperator(next Operator) {
	if c.errorKind != nil {
		return
	}
	if c.pending != "" {
		if c.operandReady {
			leftExpr := c.expressionText()
			res, err := c.apply(c.pending, c.accumulator, c.current)
			if err != nil {
				c.fail(err, leftExpr+" =")
				return
			}
			c.accumulator = res
			c.current = res
			c.entry = ""
			c.editing = false
			c.operandExpr = ""
			c.pending = next
			c.prefix = leftExpr + " " + string(next)
			c.operandReady = false
			c.justEvaluated = false
			c.completedExpr = ""
			c.hasLast = false
			c.lastOp = ""
			return
		}
		c.pending = next
		c.prefix = formatDecimal(c.accumulator) + " " + string(next)
		return
	}
	left := c.operandExpr
	if left == "" {
		left = formatDecimal(c.current)
	}
	c.accumulator = c.current
	c.pending = next
	c.prefix = left + " " + string(next)
	c.operandReady = false
	c.operandExpr = ""
	c.editing = false
	c.entry = ""
	c.justEvaluated = false
	c.completedExpr = ""
	c.hasLast = false
	c.lastOp = ""
}

func (c *calculator) handleEquals() {
	if c.errorKind != nil {
		return
	}
	if c.pending != "" {
		operandText := c.operandText()
		fullExpr := c.prefix + " " + operandText + " ="
		res, err := c.apply(c.pending, c.accumulator, c.current)
		if err != nil {
			c.fail(err, fullExpr)
			return
		}
		c.recordHistory(fullExpr, res)
		c.lastOp = c.pending
		c.lastOperand = c.current
		c.hasLast = true
		c.current = res
		c.entry = ""
		c.editing = false
		c.accumulator = decimal.Zero
		c.pending = ""
		c.operandReady = false
		c.prefix = ""
		c.operandExpr = ""
		c.justEvaluated = true
		c.completedExpr = fullExpr
		return
	}
	if c.justEvaluated && c.hasLast {
		fullExpr := formatDecimal(c.current) + " " + string(c.lastOp) + " " + formatDecimal(c.lastOperand) + " ="
		res, err := c.apply(c.lastOp, c.current, c.lastOperand)
		if err != nil {
			c.fail(err, fullExpr)
			return
		}
		c.recordHistory(fullExpr, res)
		c.current = res
		c.entry = ""
		c.editing = false
		c.completedExpr = fullExpr
		return
	}
	if c.operandExpr != "" {
		fullExpr := c.operandExpr + " ="
		c.recordHistory(fullExpr, c.current)
		c.completedExpr = fullExpr
		c.operandExpr = ""
		c.justEvaluated = true
		c.hasLast = false
		c.lastOp = ""
		c.editing = false
		c.entry = ""
		return
	}
	if c.editing {
		c.editing = false
		c.entry = ""
		c.justEvaluated = true
		c.completedExpr = ""
		c.hasLast = false
		c.lastOp = ""
	}
}

func (c *calculator) handleUnary(kind string) {
	if c.errorKind != nil {
		return
	}
	old := c.current
	base := c.operandExpr
	if base == "" {
		base = formatDecimal(old)
	}
	var expr string
	var res decimal.Decimal
	var err error

	switch kind {
	case "reciprocal":
		expr = "1/(" + base + ")"
		if old.IsZero() {
			c.fail(errDivideByZero, expr+" =")
			return
		}
		res, err = divideDecimals(decimal.NewFromInt(1), old)
	case "square":
		expr = "(" + base + ")²"
		if !old.IsZero() && adjusted(old)*2 > maxAdjusted+1 {
			c.fail(errOverflow, expr+" =")
			return
		}
		res, err = multiplyDecimals(old, old)
	case "sqrt":
		expr = "√(" + base + ")"
		if old.Sign() < 0 {
			c.fail(errInvalidInput, expr+" =")
			return
		}
		res, err = sqrtDecimal(old)
	}
	if err != nil {
		c.fail(err, expr+" =")
		return
	}

	c.current = res
	c.entry = ""
	c.editing = false
	c.operandExpr = expr
	c.justEvaluated = false
	c.completedExpr = ""
	if c.pending != "" {
		c.operandReady = true
	} else {
		c.prefix = ""
		c.accumulator = decimal.Zero
		c.hasLast = false
		c.lastOp = ""
	}
}

func (c *calculator) handlePercent() {
	if c.errorKind != nil {
		return
	}
	if c.pending != "" {
		operand := c.current
		var transformed decimal.Decimal
		var err error
		if c.pending == opAdd || c.pending == opSub {
			var product decimal.Decimal
			product, err = multiplyDecimals(c.accumulator, operand)
			if err == nil {
				transformed, err = checkedResult(roundSig(product.Shift(-2), precisionDigits))
			}
		} else {
			transformed, err = checkedResult(roundSig(operand.Shift(-2), precisionDigits))
		}
		if err != nil {
			c.fail(err, c.expressionText()+" =")
			return
		}
		c.current = transformed
		c.entry = ""
		c.editing = false
		c.operandReady = true
		c.operandExpr = ""
		return
	}

	old := c.current
	base := c.operandExpr
	if base == "" {
		base = formatDecimal(old)
	}
	res, err := checkedResult(roundSig(old.Shift(-2), precisionDigits))
	if err != nil {
		c.fail(err, "("+base+")٪ =")
		return
	}
	c.current = res
	c.entry = ""
	c.editing = false
	c.operandExpr = "(" + base + ")٪"
	c.prefix = ""
	c.accumulator = decimal.Zero
	c.justEvaluated = false
	c.completedExpr = ""
	c.hasLast = false
	c.lastOp = ""
}

func (c *calculator) handleNegate() {
	if c.errorKind != nil {
		return
	}
	if c.pending != "" && !c.operandReady {
		c.operandReady = true
		c.operandExpr = ""
		c.editing = true
		c.entry = negatedEntry(plainEntry(c.current))
		c.current = mustParseEntry(c.entry)
		return
	}
	if c.pending != "" && c.operandReady && !c.editing {
		c.entry = plainEntry(c.current)
		c.operandExpr = ""
		c.editing = true
	}
	if !c.editing {
		if c.current.IsZero() {
			return
		}
		c.entry = plainEntry(c.current)
		c.editing = true
		c.pending = ""
		c.prefix = ""
		c.accumulator = decimal.Zero
		c.operandExpr = ""
		c.justEvaluated = false
		c.completedExpr = ""
		c.hasLast = false
		c.lastOp = ""
	}
	if c.current.IsZero() || c.entry == "0" {
		return
	}
	c.entry = negatedEntry(c.entry)
	c.current = mustParseEntry(c.entry)
}

func negatedEntry(entry string) string {
	if entry == "0" || entry == "" {
		return "0"
	}
	if strings.HasPrefix(entry, "-") {
		return strings.TrimPrefix(entry, "-")
	}
	return "-" + entry
}

func (c *calculator) handleBackspace() {
	if c.errorKind != nil {
		return
	}
	if c.justEvaluated {
		c.pending = ""
		c.prefix = ""
		c.operandExpr = ""
		c.completedExpr = ""
		c.hasLast = false
		c.lastOp = ""
		c.justEvaluated = false
		c.entry = plainEntry(c.current)
		c.editing = true
	} else if !c.editing {
		if c.pending != "" && !c.operandReady {
			return
		}
		c.entry = plainEntry(c.current)
		c.editing = true
		c.operandExpr = ""
		c.completedExpr = ""
	}
	if !c.editing || c.entry == "0" {
		return
	}
	c.entry = c.entry[:len(c.entry)-1]
	if c.entry == "" || c.entry == "-" || c.entry == "-0" {
		c.entry = "0"
	}
	c.current = mustParseEntry(c.entry)
	if c.pending == "" {
		c.operandExpr = ""
		c.hasLast = false
		c.lastOp = ""
	}
}

func (c *calculator) handleClearEntry() {
	if c.errorKind != nil {
		c.resetCalculation()
		return
	}
	if c.pending != "" {
		c.current = decimal.Zero
		c.entry = "0"
		c.editing = false
		c.operandReady = false
		c.operandExpr = ""
		return
	}
	c.resetCalculation()
}

func (c *calculator) apply(op Operator, a, b decimal.Decimal) (decimal.Decimal, error) {
	var res decimal.Decimal
	var err error
	switch op {
	case opAdd:
		res, err = checkedResult(roundSig(a.Add(b), precisionDigits))
	case opSub:
		res, err = checkedResult(roundSig(a.Sub(b), precisionDigits))
	case opMul:
		res, err = multiplyDecimals(a, b)
	case opDiv:
		res, err = divideDecimals(a, b)
	default:
		return decimal.Zero, errInvalidInput
	}
	return res, err
}

func multiplyDecimals(a, b decimal.Decimal) (decimal.Decimal, error) {
	if !a.IsZero() && !b.IsZero() && adjusted(a)+adjusted(b) > maxAdjusted+1 {
		return decimal.Zero, errOverflow
	}
	return checkedResult(roundSig(a.Mul(b), precisionDigits))
}

func divideDecimals(a, b decimal.Decimal) (decimal.Decimal, error) {
	if b.IsZero() {
		return decimal.Zero, errDivideByZero
	}
	if a.IsZero() {
		return decimal.Zero, nil
	}
	est := adjusted(a) - adjusted(b)
	if est > maxAdjusted+2 || est < -maxAdjusted-2 {
		return decimal.Zero, errOverflow
	}
	places := int32(precisionDigits + 6 - 1 - est)
	return checkedResult(roundSig(a.DivRound(b, places), precisionDigits))
}

func sqrtDecimal(d decimal.Decimal) (decimal.Decimal, error) {
	if d.Sign() < 0 {
		return decimal.Zero, errInvalidInput
	}
	if d.IsZero() {
		return decimal.Zero, nil
	}
	adj := floorDiv(adjusted(d), 2)
	places := int32(precisionDigits + 6 - 1 - adj)
	res, err := d.SqrtRound(places)
	if err != nil {
		return decimal.Zero, errInvalidInput
	}
	return checkedResult(roundSig(res, precisionDigits))
}

func adjusted(d decimal.Decimal) int {
	if d.IsZero() {
		return 0
	}
	return d.NumDigits() + int(d.Exponent()) - 1
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func roundSig(d decimal.Decimal, sig int) decimal.Decimal {
	if d.IsZero() {
		return decimal.Zero
	}
	places := sig - 1 - adjusted(d)
	if d.Exponent() >= -int32(places) {
		return d
	}
	return d.Round(int32(places))
}

func checkedResult(d decimal.Decimal) (decimal.Decimal, error) {
	if !d.IsZero() {
		if adj := adjusted(d); adj > maxAdjusted || adj < -maxAdjusted {
			return decimal.Zero, errOverflow
		}
	}
	return d, nil
}

func (c *calculator) fail(err error, expr string) {
	c.errorKind = err
	c.current = decimal.Zero
	c.entry = "0"
	c.editing = false
	c.accumulator = decimal.Zero
	c.pending = ""
	c.operandReady = false
	c.prefix = ""
	c.operandExpr = ""
	c.lastOp = ""
	c.lastOperand = decimal.Zero
	c.hasLast = false
	c.justEvaluated = false
	c.completedExpr = expr
}

func (c *calculator) recordHistory(expr string, value decimal.Decimal) {
	c.history = append(c.history, historyItem{ID: c.nextID, Expression: expr, Value: value.String()})
	c.nextID++
	if len(c.history) > maxHistoryItems {
		c.history = c.history[len(c.history)-maxHistoryItems:]
	}
	c.dirty = true
}

func (c *calculator) recallHistory(id int) {
	for _, h := range c.history {
		if h.ID != id {
			continue
		}
		value, err := decimal.NewFromString(h.Value)
		if err != nil {
			return
		}
		c.resetCalculation()
		c.current = value
		c.entry = ""
		c.justEvaluated = true
		c.completedExpr = h.Expression
		return
	}
}

func (c *calculator) storeMemory() {
	if c.errorKind != nil {
		return
	}
	c.memory = append([]decimal.Decimal{roundSig(c.current, precisionDigits)}, c.memory...)
	if len(c.memory) > maxMemoryItems {
		c.memory = c.memory[:maxMemoryItems]
	}
	c.dirty = true
}

func (c *calculator) adjustMemory(subtract bool) {
	if c.errorKind != nil {
		return
	}
	if len(c.memory) == 0 {
		c.storeMemory()
		return
	}
	var res decimal.Decimal
	var err error
	if subtract {
		res, err = checkedResult(roundSig(c.memory[0].Sub(c.current), precisionDigits))
	} else {
		res, err = checkedResult(roundSig(c.memory[0].Add(c.current), precisionDigits))
	}
	if err != nil {
		c.fail(err, c.expressionText())
		return
	}
	c.memory[0] = res
	c.dirty = true
}

func (c *calculator) recallMemory(index int) {
	if c.errorKind != nil || index < 0 || index >= len(c.memory) {
		return
	}
	value := c.memory[index]
	if c.pending != "" {
		c.current = value
		c.entry = ""
		c.editing = false
		c.operandReady = true
		c.operandExpr = ""
		c.justEvaluated = false
		c.completedExpr = ""
		return
	}
	c.resetCalculation()
	c.current = value
	c.entry = ""
	c.justEvaluated = true
}

func (c *calculator) expressionText() string {
	if c.errorKind != nil || c.justEvaluated {
		return c.completedExpr
	}
	if c.pending != "" {
		if c.operandReady {
			return c.prefix + " " + c.operandText()
		}
		return c.prefix
	}
	return c.operandExpr
}

func (c *calculator) operandText() string {
	if c.operandExpr != "" {
		return c.operandExpr
	}
	if c.editing {
		return formatEntry(c.entry)
	}
	return formatDecimal(c.current)
}

func (c *calculator) state() CalculatorState {
	st := CalculatorState{
		Display:    c.displayText(),
		Expression: c.expressionText(),
		Error:      c.errorKind != nil,
		HasMemory:  len(c.memory) > 0,
		History:    make([]HistoryEntry, 0, len(c.history)),
		Memory:     make([]MemoryItem, 0, len(c.memory)),
		Theme:      c.theme,
	}
	if c.pending != "" {
		st.ActiveOperator = string(c.pending)
	}
	for i := len(c.history) - 1; i >= 0; i-- {
		h := c.history[i]
		value, _ := decimal.NewFromString(h.Value)
		st.History = append(st.History, HistoryEntry{
			ID:         h.ID,
			Expression: h.Expression,
			Result:     formatDecimal(value),
		})
	}
	for i, m := range c.memory {
		st.Memory = append(st.Memory, MemoryItem{Index: i, Value: formatDecimal(m)})
	}
	return st
}

func (c *calculator) displayText() string {
	if c.errorKind != nil {
		return errorText(c.errorKind)
	}
	if c.editing {
		return formatEntry(c.entry)
	}
	return formatDecimal(c.current)
}

func errorText(err error) string {
	switch {
	case errors.Is(err, errDivideByZero):
		return "تقسیم بر صفر ممکن نیست"
	case errors.Is(err, errOverflow):
		return "عدد بیش از حد بزرگ است"
	default:
		return "ورودی نامعتبر است"
	}
}

func mustParseEntry(entry string) decimal.Decimal {
	s := strings.TrimSuffix(entry, ".")
	if s == "" || s == "-" {
		return decimal.Zero
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero
	}
	return d
}

func digitCount(entry string) int {
	n := 0
	for i := 0; i < len(entry); i++ {
		if entry[i] >= '0' && entry[i] <= '9' {
			n++
		}
	}
	return n
}

func plainEntry(d decimal.Decimal) string {
	if d.IsZero() {
		return "0"
	}
	return d.String()
}

func loadPersisted(path string, c *calculator) {
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var p persistedState
	if err := json.Unmarshal(data, &p); err != nil {
		return
	}
	if p.Theme == "light" || p.Theme == "dark" {
		c.theme = p.Theme
	}
	if p.NextID > 0 {
		c.nextID = p.NextID
	}
	for _, h := range p.History {
		if len(c.history) >= maxHistoryItems {
			break
		}
		if _, err := decimal.NewFromString(h.Value); err != nil {
			continue
		}
		if h.ID <= 0 {
			h.ID = c.nextID
		}
		if h.ID >= c.nextID {
			c.nextID = h.ID + 1
		}
		c.history = append(c.history, h)
	}
	for _, raw := range p.Memory {
		if len(c.memory) >= maxMemoryItems {
			break
		}
		d, err := decimal.NewFromString(raw)
		if err != nil {
			continue
		}
		c.memory = append(c.memory, d)
	}
}

func savePersisted(path string, c *calculator) {
	if path == "" {
		return
	}
	p := persistedState{
		History: append([]historyItem(nil), c.history...),
		Memory:  make([]string, 0, len(c.memory)),
		NextID:  c.nextID,
		Theme:   c.theme,
	}
	for _, m := range c.memory {
		p.Memory = append(p.Memory, m.String())
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

func defaultStorePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "calculator-farsi-golang", "state.json")
}
