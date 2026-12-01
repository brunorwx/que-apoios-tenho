package domain

import (
	"strings"

	"github.com/shopspring/decimal"
)

const centsPlaces = 2

var hundred = decimal.NewFromInt(100)

// RoundCents rounds half away from zero to the cent, as tax assessments do.
func RoundCents(d decimal.Decimal) decimal.Decimal { return d.Round(centsPlaces) }

// Whole widens a range to whole euros (floor the min, ceil the max) so the UI
// never shows false precision.
func (r Range) Whole() Range {
	return Range{Min: r.Min.Floor(), Max: r.Max.Ceil()}
}

// Cents rounds both ends of the range to the cent.
func (r Range) Cents() Range {
	return Range{Min: RoundCents(r.Min), Max: RoundCents(r.Max)}
}

// Scale multiplies both ends by f.
func (r Range) Scale(f decimal.Decimal) Range {
	return Range{Min: r.Min.Mul(f), Max: r.Max.Mul(f)}
}

// IsZero reports whether both ends are zero.
func (r Range) IsZero() bool { return r.Min.IsZero() && r.Max.IsZero() }

// MinDec and MaxDec return the smaller and larger of two decimals.
func MinDec(a, b decimal.Decimal) decimal.Decimal {
	if a.LessThan(b) {
		return a
	}
	return b
}

func MaxDec(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThan(b) {
		return a
	}
	return b
}

// FormatEUR formats an amount the PT-PT way: "29 542,15 €". Whole amounts are
// shown without cents.
func FormatEUR(d decimal.Decimal) string {
	d = RoundCents(d)
	neg := d.Sign() < 0
	d = d.Abs()
	intPart := d.Truncate(0)
	cents := d.Sub(intPart).Mul(hundred).IntPart()

	digits := intPart.String()
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteRune(' ') // non-breaking space as thousands separator
		}
		b.WriteRune(c)
	}
	out := b.String()
	if cents != 0 {
		out += "," + leftPad2(cents)
	}
	if neg {
		out = "-" + out
	}
	return out + " €"
}

// FormatPct formats a fraction as a PT-PT percentage: 0.75 -> "75 %".
func FormatPct(f decimal.Decimal) string {
	return strings.Replace(f.Mul(hundred).String(), ".", ",", 1) + " %"
}

func leftPad2(n int64) string {
	s := decimal.NewFromInt(n).String()
	if len(s) < centsPlaces {
		return "0" + s
	}
	return s
}
