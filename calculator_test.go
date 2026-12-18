package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/shopspring/decimal"
)

func enter(c *calculator, s string) {
	for _, r := range s {
		if r == '.' {
			c.press("decimal")
			continue
		}
		c.press("digit:" + string(r))
	}
}

func pressKeys(c *calculator, keys ...string) CalculatorState {
	for _, k := range keys {
		c.press(k)
	}
	return c.state()
}

func TestBasicArithmetic(t *testing.T) {
	c := newCalculator()
	enter(c, "2")
	pressKeys(c, "op:+")
	enter(c, "3")
	st := pressKeys(c, "equals")
	if st.Display != "۵" || st.Expression != "۲ + ۳ =" {
		t.Fatalf("2 + 3 = got display %q expression %q", st.Display, st.Expression)
	}
	if len(st.History) != 1 || st.History[0].Result != "۵" || st.History[0].Expression != "۲ + ۳ =" {
		t.Fatalf("unexpected history: %+v", st.History)
	}
	if st.ActiveOperator != "" {
		t.Fatalf("operator should be cleared after equals, got %q", st.ActiveOperator)
	}
}

func TestDecimalPrecision(t *testing.T) {
	c := newCalculator()
	enter(c, "0.1")
	pressKeys(c, "op:+")
	enter(c, "0.2")
	if st := pressKeys(c, "equals"); st.Display != "۰٫۳" {
		t.Fatalf("0.1 + 0.2 = got %q, want ۰٫۳", st.Display)
	}

	c = newCalculator()
	enter(c, "1")
	pressKeys(c, "op:/")
	enter(c, "3")
	if st := pressKeys(c, "equals"); st.Display != "۰٫۳۳۳۳۳۳۳۳۳۳۳۳۳۳۳۳" {
		t.Fatalf("1 / 3 = got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "2")
	pressKeys(c, "op:/")
	enter(c, "3")
	if st := pressKeys(c, "equals"); st.Display != "۰٫۶۶۶۶۶۶۶۶۶۶۶۶۶۶۶۷" {
		t.Fatalf("2 / 3 = got %q", st.Display)
	}
}

func TestImmediateExecutionAndChaining(t *testing.T) {
	c := newCalculator()
	enter(c, "2")
	pressKeys(c, "op:+")
	enter(c, "3")
	pressKeys(c, "op:*")
	enter(c, "4")
	if st := pressKeys(c, "equals"); st.Display != "۲۰" || st.Expression != "۲ + ۳ × ۴ =" {
		t.Fatalf("2 + 3 * 4 = got display %q expression %q", st.Display, st.Expression)
	}

	c = newCalculator()
	enter(c, "5")
	pressKeys(c, "op:+")
	pressKeys(c, "op:-")
	enter(c, "2")
	if st := pressKeys(c, "equals"); st.Display != "۳" || st.Expression != "۵ - ۲ =" {
		t.Fatalf("operator replacement got display %q expression %q", st.Display, st.Expression)
	}

	c = newCalculator()
	enter(c, "5")
	pressKeys(c, "op:+")
	if st := pressKeys(c, "equals"); st.Display != "۱۰" || st.Expression != "۵ + ۵ =" {
		t.Fatalf("5 + = got display %q expression %q", st.Display, st.Expression)
	}
}

func TestRepeatedEquals(t *testing.T) {
	c := newCalculator()
	enter(c, "2")
	pressKeys(c, "op:+")
	enter(c, "3")
	pressKeys(c, "equals")
	if st := pressKeys(c, "equals"); st.Display != "۸" || st.Expression != "۵ + ۳ =" {
		t.Fatalf("first repeat got display %q expression %q", st.Display, st.Expression)
	}
	if st := pressKeys(c, "equals"); st.Display != "۱۱" || st.Expression != "۸ + ۳ =" {
		t.Fatalf("second repeat got display %q expression %q", st.Display, st.Expression)
	}
	if len(c.history) != 3 {
		t.Fatalf("expected 3 history entries, got %d", len(c.history))
	}
}

func TestWindowsPercentBehaviour(t *testing.T) {
	cases := []struct {
		name      string
		first     string
		op        string
		second    string
		afterPct  string
		pctExpr   string
		final     string
		finalExpr string
	}{
		{"add", "200", "op:+", "10", "۲۰", "۲۰۰ + ۲۰", "۲۲۰", "۲۰۰ + ۲۰ ="},
		{"subtract", "200", "op:-", "10", "۲۰", "۲۰۰ - ۲۰", "۱۸۰", "۲۰۰ - ۲۰ ="},
		{"multiply", "200", "op:*", "10", "۰٫۱", "۲۰۰ × ۰٫۱", "۲۰", "۲۰۰ × ۰٫۱ ="},
		{"divide", "200", "op:/", "10", "۰٫۱", "۲۰۰ ÷ ۰٫۱", "۲٬۰۰۰", "۲۰۰ ÷ ۰٫۱ ="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCalculator()
			enter(c, tc.first)
			pressKeys(c, tc.op)
			enter(c, tc.second)
			st := pressKeys(c, "percent")
			if st.Display != tc.afterPct || st.Expression != tc.pctExpr {
				t.Fatalf("after percent got display %q expression %q, want %q / %q", st.Display, st.Expression, tc.afterPct, tc.pctExpr)
			}
			st = pressKeys(c, "equals")
			if st.Display != tc.final || st.Expression != tc.finalExpr {
				t.Fatalf("after equals got display %q expression %q, want %q / %q", st.Display, st.Expression, tc.final, tc.finalExpr)
			}
		})
	}
}

func TestChainedPercent(t *testing.T) {
	c := newCalculator()
	enter(c, "30")
	pressKeys(c, "op:+")
	enter(c, "50")
	pressKeys(c, "op:+")
	enter(c, "20")
	pressKeys(c, "percent")
	if st := pressKeys(c, "equals"); st.Display != "۹۶" {
		t.Fatalf("30 + 50 + 20%% = got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "50")
	pressKeys(c, "op:*")
	enter(c, "25")
	pressKeys(c, "percent")
	pressKeys(c, "op:*")
	enter(c, "50")
	pressKeys(c, "percent")
	if st := pressKeys(c, "equals"); st.Display != "۶٫۲۵" {
		t.Fatalf("50 * 25%% * 50%% = got %q", st.Display)
	}
}

func TestStandalonePercent(t *testing.T) {
	c := newCalculator()
	enter(c, "10")
	st := pressKeys(c, "percent")
	if st.Display != "۰٫۱" || st.Expression != "(۱۰)٪" {
		t.Fatalf("10%% got display %q expression %q", st.Display, st.Expression)
	}
	st = pressKeys(c, "equals")
	if st.Display != "۰٫۱" || len(st.History) != 1 || st.History[0].Expression != "(۱۰)٪ =" {
		t.Fatalf("10%% = got display %q history %+v", st.Display, st.History)
	}
}

func TestDivisionByZero(t *testing.T) {
	c := newCalculator()
	enter(c, "5")
	pressKeys(c, "op:/")
	enter(c, "0")
	st := pressKeys(c, "equals")
	if !st.Error || st.Display != "تقسیم بر صفر ممکن نیست" {
		t.Fatalf("expected divide by zero error, got display %q error %v", st.Display, st.Error)
	}
	if st.Expression != "۵ ÷ ۰ =" {
		t.Fatalf("unexpected error expression %q", st.Expression)
	}
	if st := pressKeys(c, "op:+"); !st.Error {
		t.Fatal("operator should not clear an error")
	}
	enter(c, "7")
	st = pressKeys(c, "equals")
	if st.Error || st.Display != "۷" {
		t.Fatalf("digit should reset error, got display %q error %v", st.Display, st.Error)
	}
}

func TestUnaryOperations(t *testing.T) {
	c := newCalculator()
	enter(c, "9")
	if st := pressKeys(c, "sqrt"); st.Display != "۳" || st.Expression != "√(۹)" {
		t.Fatalf("sqrt got display %q expression %q", st.Display, st.Expression)
	}
	if st := pressKeys(c, "equals"); len(st.History) != 1 || st.History[0].Expression != "√(۹) =" {
		t.Fatalf("sqrt history got %+v", st.History)
	}

	c = newCalculator()
	enter(c, "4")
	if st := pressKeys(c, "reciprocal"); st.Display != "۰٫۲۵" {
		t.Fatalf("reciprocal got %q", st.Display)
	}
	c = newCalculator()
	enter(c, "5")
	if st := pressKeys(c, "square"); st.Display != "۲۵" {
		t.Fatalf("square got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "9")
	pressKeys(c, "sqrt")
	if st := pressKeys(c, "square"); st.Display != "۹" || st.Expression != "(√(۹))²" {
		t.Fatalf("unary chain got display %q expression %q", st.Display, st.Expression)
	}
}

func TestUnaryAsSecondOperand(t *testing.T) {
	c := newCalculator()
	enter(c, "2")
	pressKeys(c, "op:+")
	enter(c, "9")
	pressKeys(c, "sqrt")
	if st := pressKeys(c, "equals"); st.Display != "۵" || st.Expression != "۲ + √(۹) =" {
		t.Fatalf("2 + sqrt(9) got display %q expression %q", st.Display, st.Expression)
	}
}

func TestUnaryErrors(t *testing.T) {
	c := newCalculator()
	enter(c, "0")
	if st := pressKeys(c, "reciprocal"); !st.Error || st.Display != "تقسیم بر صفر ممکن نیست" {
		t.Fatalf("1/0 got display %q error %v", st.Display, st.Error)
	}

	c = newCalculator()
	enter(c, "4")
	pressKeys(c, "negate")
	if st := pressKeys(c, "sqrt"); !st.Error || st.Display != "ورودی نامعتبر است" {
		t.Fatalf("sqrt(-4) got display %q error %v", st.Display, st.Error)
	}
}

func TestNegateAndBackspace(t *testing.T) {
	c := newCalculator()
	enter(c, "5")
	pressKeys(c, "negate")
	pressKeys(c, "op:*")
	enter(c, "2")
	if st := pressKeys(c, "equals"); st.Display != "−۱۰" {
		t.Fatalf("negate got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "1234.50")
	if st := c.state(); st.Display != "۱٬۲۳۴٫۵۰" {
		t.Fatalf("entry grouping got %q", st.Display)
	}
	pressKeys(c, "negate")
	if st := c.state(); st.Display != "−۱٬۲۳۴٫۵۰" {
		t.Fatalf("negated entry got %q", st.Display)
	}
	pressKeys(c, "backspace")
	if st := c.state(); st.Display != "−۱٬۲۳۴٫۵" {
		t.Fatalf("backspace got %q", st.Display)
	}
	enter(c, "9")
	if st := c.state(); st.Display != "−۱٬۲۳۴٫۵۹" {
		t.Fatalf("edit after backspace got %q", st.Display)
	}
}

func TestClearAndClearEntry(t *testing.T) {
	c := newCalculator()
	enter(c, "12")
	pressKeys(c, "op:+")
	enter(c, "34")
	pressKeys(c, "clearEntry")
	enter(c, "5")
	if st := pressKeys(c, "equals"); st.Display != "۱۷" || st.Expression != "۱۲ + ۵ =" {
		t.Fatalf("CE got display %q expression %q", st.Display, st.Expression)
	}

	pressKeys(c, "clear")
	if st := c.state(); st.Display != "۰" || st.Expression != "" || len(st.History) != 1 {
		t.Fatalf("C got display %q expression %q history %d", st.Display, st.Expression, len(st.History))
	}
}

func TestEntryLimitAndScientificNotation(t *testing.T) {
	c := newCalculator()
	enter(c, "12345678901234567")
	if st := c.state(); st.Display != "۱٬۲۳۴٬۵۶۷٬۸۹۰٬۱۲۳٬۴۵۶" {
		t.Fatalf("entry limit got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "9999999999999999")
	pressKeys(c, "op:+")
	enter(c, "1")
	if st := pressKeys(c, "equals"); st.Display != "۱e+۱۶" {
		t.Fatalf("16-digit overflow got %q", st.Display)
	}

	c = newCalculator()
	enter(c, "9999999999999999")
	pressKeys(c, "square")
	for i := 0; i < 12; i++ {
		c.press("square")
	}
	st := c.state()
	if !st.Error || st.Display == "" {
		t.Fatalf("repeated squaring should produce a handled overflow, got display %q error %v", st.Display, st.Error)
	}
}

func TestMemory(t *testing.T) {
	c := newCalculator()
	enter(c, "6")
	pressKeys(c, "memory:store")
	if st := c.state(); !st.HasMemory || st.Memory[0].Value != "۶" {
		t.Fatalf("store got %+v", st.Memory)
	}
	pressKeys(c, "clear")
	enter(c, "3")
	pressKeys(c, "memory:add")
	if st := c.state(); st.Memory[0].Value != "۹" {
		t.Fatalf("M+ got %+v", st.Memory)
	}
	pressKeys(c, "memory:subtract")
	if st := c.state(); st.Memory[0].Value != "۶" {
		t.Fatalf("M- got %+v", st.Memory)
	}
	pressKeys(c, "clear")
	pressKeys(c, "memory:recall")
	if st := c.state(); st.Display != "۶" {
		t.Fatalf("MR got %q", st.Display)
	}
	pressKeys(c, "memory:clear")
	if st := c.state(); st.HasMemory || len(st.Memory) != 0 {
		t.Fatalf("MC got %+v", st.Memory)
	}
}

func TestMultipleMemoryItems(t *testing.T) {
	c := newCalculator()
	enter(c, "1")
	pressKeys(c, "memory:store")
	pressKeys(c, "clear")
	enter(c, "2")
	pressKeys(c, "memory:store")
	st := c.state()
	if len(st.Memory) != 2 || st.Memory[0].Value != "۲" || st.Memory[1].Value != "۱" {
		t.Fatalf("memory order got %+v", st.Memory)
	}
	pressKeys(c, "memory:recall:1")
	if st := c.state(); st.Display != "۱" {
		t.Fatalf("recall index 1 got %q", st.Display)
	}
	pressKeys(c, "memory:remove:0")
	if st := c.state(); len(st.Memory) != 1 || st.Memory[0].Value != "۱" {
		t.Fatalf("remove got %+v", st.Memory)
	}
}

func TestHistoryRecallAndClear(t *testing.T) {
	c := newCalculator()
	enter(c, "2")
	pressKeys(c, "op:+")
	enter(c, "3")
	pressKeys(c, "equals")
	enter(c, "4")
	pressKeys(c, "op:*")
	enter(c, "5")
	pressKeys(c, "equals")
	st := c.state()
	if len(st.History) != 2 || st.History[0].Result != "۲۰" || st.History[1].Result != "۵" {
		t.Fatalf("history order got %+v", st.History)
	}
	id := st.History[1].ID
	pressKeys(c, "history:recall:"+strconv.Itoa(id))
	st = c.state()
	if st.Display != "۵" || st.Expression != "۲ + ۳ =" {
		t.Fatalf("recall got display %q expression %q", st.Display, st.Expression)
	}
	pressKeys(c, "op:+")
	enter(c, "1")
	if st := pressKeys(c, "equals"); st.Display != "۶" {
		t.Fatalf("continue from history got %q", st.Display)
	}
	pressKeys(c, "clearHistory")
	if st := c.state(); len(st.History) != 0 {
		t.Fatalf("clear history got %+v", st.History)
	}
}

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	svc := newCalculatorService(path)
	svc.Press("digit:2")
	svc.Press("op:+")
	svc.Press("digit:3")
	svc.Press("equals")
	svc.Press("memory:store")
	svc.Press("theme:toggle")

	reloaded := newCalculatorService(path)
	st := reloaded.GetState()
	if st.Theme != "dark" || len(st.History) != 1 || len(st.Memory) != 1 {
		t.Fatalf("reloaded state got %+v", st)
	}
	if st := reloaded.Press("memory:recall"); st.Display != "۵" {
		t.Fatalf("memory did not survive reload: %q", st.Display)
	}
}

func TestCorruptPersistenceIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newCalculatorService(path)
	if st := svc.GetState(); st.Display != "۰" || len(st.History) != 0 {
		t.Fatalf("corrupt state was not ignored: %+v", st)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("corrupt file should be left alone until the next save: %v", err)
	}
}

func TestFormatting(t *testing.T) {
	cases := map[string]string{
		"0":          "۰",
		"1":          "۱",
		"1234":       "۱٬۲۳۴",
		"1234567.89": "۱٬۲۳۴٬۵۶۷٫۸۹",
		"-0.5":       "−۰٫۵",
		"1000000":    "۱٬۰۰۰٬۰۰۰",
	}
	for input, want := range cases {
		d, err := decimal.NewFromString(input)
		if err != nil {
			t.Fatal(err)
		}
		if got := formatDecimal(d); got != want {
			t.Errorf("formatDecimal(%s) = %q, want %q", input, got, want)
		}
	}
	if got := formatEntry("1234."); got != "۱٬۲۳۴٫" {
		t.Errorf("formatEntry trailing dot = %q", got)
	}
	if got := formatEntry("0.050"); got != "۰٫۰۵۰" {
		t.Errorf("formatEntry trailing zeros = %q", got)
	}
}
