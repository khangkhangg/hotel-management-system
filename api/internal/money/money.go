// Package money writes an amount the way a person reads it: $240.00, or ₫240,000 for a currency
// with no minor unit. The web does the same in web/src/lib/booking/money.ts, so keep the two alike.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

var noMinorUnit = map[string]bool{"VND": true, "JPY": true, "KRW": true, "CLP": true, "IDR": true}

// symbols are what the web's Intl.NumberFormat("en") writes; other codes are written as the code and a space.
var symbols = map[string]string{"USD": "$", "EUR": "€", "GBP": "£", "JPY": "¥", "KRW": "₩", "VND": "₫", "AUD": "A$", "CAD": "CA$"}

// NoMinorUnit says whether the smallest unit of the currency is the whole unit.
func NoMinorUnit(currency string) bool { return noMinorUnit[currency] }

// Plain writes an amount for a file a spreadsheet reads: no symbol and no thousands separator.
func Plain(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign, minor = "-", -minor
	}
	if noMinorUnit[currency] {
		return fmt.Sprintf("%s%d", sign, minor)
	}
	return fmt.Sprintf("%s%d.%02d", sign, minor/100, minor%100)
}

// Format writes an amount held in the currency's smallest unit.
func Format(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign, minor = "-", -minor
	}
	whole, cents := minor, ""
	if !noMinorUnit[currency] {
		whole, cents = minor/100, fmt.Sprintf(".%02d", minor%100)
	}
	digits := strconv.FormatInt(whole, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	sym, ok := symbols[currency]
	if !ok {
		sym = strings.ToUpper(currency) + " "
	}
	return sign + sym + digits + cents
}

// Short writes 10,000 and more as 500K or ₫8.87M, rounded to 2 decimals. Bills and payment instructions use Format.
func Short(minor int64, currency string) string {
	full := Format(minor, currency)
	scale := int64(100)
	if noMinorUnit[currency] {
		scale = 1
	}
	n := max(minor, -minor)
	if n < 10_000*scale {
		return full
	}
	// the first unit that stays under 1,000 after rounding, so 999,999 is 1M and not 1000K
	var hundredths int64
	var letter string
	for i, l := range []string{"K", "M", "B"} {
		step := []int64{10, 10_000, 10_000_000}[i] * scale
		hundredths, letter = (n+step/2)/step, l
		if hundredths < 100_000 {
			break
		}
	}
	number := strconv.FormatInt(hundredths/100, 10)
	if rest := hundredths % 100; rest != 0 {
		number += strings.TrimRight(fmt.Sprintf(".%02d", rest), "0")
	}
	return full[:strings.IndexAny(full, "0123456789")] + number + letter
}
