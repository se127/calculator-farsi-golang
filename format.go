package main

import (
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	persianZero     = '۰'
	persianDecimal  = '٫'
	persianThousand = '٬'
	persianMinus    = '−'
	persianPercent  = '٪'
)

var persianDigits = [...]rune{'۰', '۱', '۲', '۳', '۴', '۵', '۶', '۷', '۸', '۹'}

func toPersianDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteRune(persianDigits[s[i]-'0'])
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func groupDigits(intPart string) string {
	if len(intPart) <= 3 {
		return toPersianDigits(intPart)
	}
	var b strings.Builder
	first := len(intPart) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(toPersianDigits(intPart[:first]))
	for i := first; i < len(intPart); i += 3 {
		b.WriteRune(persianThousand)
		b.WriteString(toPersianDigits(intPart[i : i+3]))
	}
	return b.String()
}

func formatEntry(entry string) string {
	negative := strings.HasPrefix(entry, "-")
	s := strings.TrimPrefix(entry, "-")
	intPart, frac, hasFraction := strings.Cut(s, ".")
	out := groupDigits(intPart)
	if hasFraction {
		out += string(persianDecimal) + toPersianDigits(frac)
	}
	if negative {
		out = string(persianMinus) + out
	}
	return out
}

func formatDecimal(d decimal.Decimal) string {
	if d.IsZero() {
		return string(persianZero)
	}
	d = roundSig(d, precisionDigits)
	if d.IsZero() {
		return string(persianZero)
	}
	negative := d.Sign() < 0
	abs := d.Abs()
	adj := adjusted(abs)
	var out string
	if adj >= precisionDigits || adj <= -10 {
		mantissa := abs.Shift(-int32(adj)).Round(15)
		if mantissa.Cmp(decimal.NewFromInt(10)) >= 0 {
			mantissa = mantissa.Shift(-1)
			adj++
		}
		digits := mantissa.StringFixed(15)
		intPart, frac, _ := strings.Cut(digits, ".")
		frac = strings.TrimRight(frac, "0")
		out = toPersianDigits(intPart)
		if frac != "" {
			out += string(persianDecimal) + toPersianDigits(frac)
		}
		sign := "+"
		exponent := adj
		if exponent < 0 {
			sign = string(persianMinus)
			exponent = -exponent
		}
		out += "e" + sign + toPersianDigits(strconv.Itoa(exponent))
	} else {
		places := precisionDigits - 1 - adj
		if places < 0 {
			places = 0
		}
		digits := abs.StringFixed(int32(places))
		intPart, frac, _ := strings.Cut(digits, ".")
		frac = strings.TrimRight(frac, "0")
		out = groupDigits(intPart)
		if frac != "" {
			out += string(persianDecimal) + toPersianDigits(frac)
		}
	}
	if negative {
		out = string(persianMinus) + out
	}
	return out
}
