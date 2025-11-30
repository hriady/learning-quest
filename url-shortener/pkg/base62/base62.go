package base62

import (
	"errors"
	"strings"
)

const (
	charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base    = 62

	minOffset int64 = 916_132_832
	prime     int64 = 2617
)

func Encode(id int64) string {
	n := id + minOffset
	n *= prime

	return toBase62(n)
}

func Decode(code string) (int64, error) {
	n, err := fromBase62(code)
	if err != nil {
		return 0, err
	}

	if n%prime != 0 {
		return 0, errors.New("invalid code")
	}
	n /= prime

	id := n - minOffset

	if id < 1 {
		return 0, errors.New("invalid code")
	}

	return id, nil
}

func toBase62(n int64) string {
	if n == 0 {
		return string(charset[0])
	}

	var result strings.Builder

	for n > 0 {
		remainder := n % base
		result.WriteByte(charset[remainder])
		n /= base
	}

	return reverse(result.String())
}

func fromBase62(s string) (int64, error) {
	var result int64 = 0

	for _, char := range s {
		idx := strings.IndexRune(charset, char)
		if idx == -1 {
			return 0, errors.New("invalid character in code")
		}

		result = result*base + int64(idx)
	}
	return result, nil
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
