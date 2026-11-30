package base62

import (
	"errors"
	"strings"
)

const base62Digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

var (
	ErrEmptyString   = errors.New("cannot decode empty string")
	ErrInvalidBase62 = errors.New("invalid base62 character")
)

type Base62 struct{}

func New() Base62 {
	return Base62{}
}

func (b Base62) EncodeBase62(number int64) string {
	if number <= 0 {
		return string(base62Digits[0])
	}
	var digits []byte
	for number > 0 {
		remainder := number % 62
		digits = append(digits, base62Digits[remainder])
		number /= 62
	}
	var sb strings.Builder
	for i := len(digits) - 1; i >= 0; i-- {
		sb.WriteByte(digits[i])
	}
	return sb.String()
}

func (b Base62) DecodeBase62(value string) (int64, error) {
	if len(value) == 0 {
		return 0, ErrEmptyString
	}
	var number int64
	for _, char := range value {
		idx := indexOf(char)
		if idx == -1 {
			return 0, ErrInvalidBase62
		}
		number = number*62 + idx
	}
	return number, nil
}

func indexOf(char rune) int64 {
	for i, c := range base62Digits {
		if c == char {
			return int64(i)
		}
	}
	return -1
}
