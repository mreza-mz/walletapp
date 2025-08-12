package money

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

type AmountPolicy struct {
	// Number of allowed fractional digits (0 means integer-only).
	Scale int
}

var (
	ErrEmptyAmount       = errors.New("amount is empty")
	ErrTooManyDecimals   = errors.New("too many decimal digits")
	ErrNotANumber        = errors.New("amount is not a valid number")
	ErrMultipleDecimals  = errors.New("multiple decimal points")
	ErrInvalidGrouping   = errors.New("invalid thousands grouping")
	ErrInvalidCharacters = errors.New("invalid characters in amount")
	ErrOverflow          = errors.New("amount overflows int64")
)

// ToMinorUnits converts a human-readable money string into minor units.
// Examples (Scale=2): "2,000.50" -> 200050 ; (Scale=0): "2000" -> 2000.
// Notes:
//   - Accepts optional '+'/'-' sign.
//   - Accepts ',' as thousands separator with strict grouping (e.g., "1,234,567").
//   - Accepts Persian/Arabic digits and separators: '٬' (thousands), '٫' (decimal), digits ۰-۹.
//   - With Scale=0, fractional part must be empty OR all zeros (e.g., "3.0" is accepted).
func ToMinorUnits(input string, policy AmountPolicy) (int64, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, ErrEmptyAmount
	}

	// Normalize Persian/Arabic digits and separators to ASCII.
	s = normalizeDigitsAndSeparators(s)

	// Extract sign
	sign := int64(1)
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	}

	if s == "" {
		return 0, ErrEmptyAmount
	}

	// Reject multiple decimals
	if strings.Count(s, ".") > 1 {
		return 0, ErrMultipleDecimals
	}

	// Split integer/fractional parts
	var intPart, fracPart string
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart = s[:dot]
		fracPart = s[dot+1:]
	} else {
		intPart = s
		fracPart = ""
	}

	// Validate and strip thousands separators (',') with strict grouping.
	cleanInt, ok := stripAndValidateGrouping(intPart)
	if !ok {
		return 0, ErrInvalidGrouping
	}
	intPart = cleanInt

	// Empty integer part counts as zero (handles inputs like ".5")
	if intPart == "" {
		intPart = "0"
	}

	// Validate characters: only digits in both parts
	if !allDigits(intPart) || !allDigits(fracPart) {
		return 0, ErrInvalidCharacters
	}

	// Scale handling
	if policy.Scale == 0 {
		// Fraction must be empty or all zeros.
		if strings.TrimRight(fracPart, "0") != "" {
			return 0, ErrTooManyDecimals
		}
		fracPart = ""
	} else {
		if len(fracPart) > policy.Scale {
			return 0, ErrTooManyDecimals
		}
		// Right-pad fractional part up to Scale.
		for len(fracPart) < policy.Scale {
			fracPart += "0"
		}
	}

	// Compose the whole minor-units string
	whole := intPart + fracPart
	if whole == "" {
		whole = "0"
	}

	// Parse to int64; distinguish overflow from invalid number.
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		// strconv returns ErrRange on overflow
		if errors.Is(err, strconv.ErrRange) {
			return 0, ErrOverflow
		}
		return 0, ErrNotANumber
	}

	return sign * n, nil
}

// stripAndValidateGrouping enforces strict thousands grouping on the integer part.
// Valid examples: "1", "12", "123", "1,234", "12,345", "1,234,567".
// Returns the integer part without commas and whether it was valid.
func stripAndValidateGrouping(intPart string) (string, bool) {
	if !strings.Contains(intPart, ",") {
		return intPart, true
	}
	parts := strings.Split(intPart, ",")
	if len(parts) == 0 {
		return "", false
	}
	// First group: 1-3 digits; subsequent groups: exactly 3 digits
	if l := len(parts[0]); l < 1 || l > 3 || !allDigits(parts[0]) {
		return "", false
	}
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) != 3 || !allDigits(parts[i]) {
			return "", false
		}
	}
	return strings.Join(parts, ""), true
}

// allDigits returns true if s is non-empty and contains only ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return true // allow empty here (we handle empty separately for intPart)
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// normalizeDigitsAndSeparators converts Persian/Arabic numerals to ASCII and
// Arabic separators to ASCII (٫ -> ., ٬ -> ,). Also strips internal spaces.
func normalizeDigitsAndSeparators(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		// Arabic decimal separator
		case '٫':
			b.WriteByte('.')
			continue
		// Arabic thousands separator
		case '٬':
			b.WriteByte(',')
			continue
		}
		// Persian/Arabic-Indic digits -> ASCII
		if r >= '۰' && r <= '۹' {
			b.WriteByte(byte('0' + (r - '۰')))
			continue
		}
		if r >= '٠' && r <= '٩' { // Arabic-Indic
			b.WriteByte(byte('0' + (r - '٠')))
			continue
		}
		// Ignore inner spaces and NBSP-like
		if unicode.IsSpace(r) {
			// skip
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
