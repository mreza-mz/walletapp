package money

import (
	"errors"
	"strconv"
	"strings"
)

type AmountPolicy struct {
	Scale int // چند رقم اعشار مجاز (0 یعنی فقط عدد صحیح)
}

var (
	ErrEmptyAmount     = errors.New("amount is empty")
	ErrTooManyDecimals = errors.New("too many decimal digits")
	ErrNotANumber      = errors.New("amount is not a valid number")
)

// "2,000.50" با scale=2 -> 200050  ، با scale=0 -> error (اعشار مجاز نیست)
func ToMinorUnits(input string, policy AmountPolicy) (int64, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, ErrEmptyAmount
	}
	// حذف جداکننده هزارگان
	s = strings.ReplaceAll(s, ",", "")

	// تشخیص علامت
	sign := int64(1)
	if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	}

	var intPart, fracPart string
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart = s[:dot]
		fracPart = s[dot+1:]
	} else {
		intPart = s
		fracPart = ""
	}

	// فقط ارقام مجاز
	if intPart == "" {
		intPart = "0"
	}
	if policy.Scale == 0 {
		// اعشار مجاز نیست → باید fracPart خالی یا همه صفر باشد
		if strings.TrimRight(fracPart, "0") != "" {
			return 0, ErrTooManyDecimals
		}
		fracPart = ""
	} else {
		if len(fracPart) > policy.Scale {
			return 0, ErrTooManyDecimals
		}
		// راست‌پر (pad) تا Scale
		for len(fracPart) < policy.Scale {
			fracPart += "0"
		}
	}

	if intPart == "" {
		intPart = "0"
	}
	whole := intPart + fracPart
	if whole == "" {
		whole = "0"
	}

	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, ErrNotANumber
	}
	return sign * n, nil
}
