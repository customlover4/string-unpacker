package unpacker

import (
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

var (
	ErrWrongSymbol       = errors.New("error: wrong symbol")
	ErrOnParsingInt      = errors.New("error: on parsing int")
	ErrDigitAtFirstPos   = errors.New("error: digit at first position")
	ErrEmptyString       = errors.New("error: empty string")
	ErrWrongEscapeSymbol = errors.New("error: wrong escape symbol usage")
)

func Unpack(data string) (string, error) {
	var result string

	parts := []string{""}
	partId := 0
	var charIsEscaped bool
	var prevIsDigit bool

	if len(data) == 0 {
		return "", ErrEmptyString
	}
	if unicode.IsDigit(rune(data[0])) {
		return "", ErrDigitAtFirstPos
	}

	for _, r := range data {
		if unicode.IsLetter(r) || charIsEscaped {
			if charIsEscaped && !unicode.IsDigit(r) {
				return "", ErrWrongEscapeSymbol
			}
			if prevIsDigit {
				parts = append(parts, "")
				partId++
				prevIsDigit = false
			}

			parts[partId] += string(r)
			charIsEscaped = false
		} else if unicode.IsDigit(r) {
			if prevIsDigit {
				parts[partId] += string(r)
				continue
			}

			parts = append(parts, string(r))
			partId++
			prevIsDigit = true
		} else if r == '\\' {
			charIsEscaped = true
		} else {
			return "", ErrWrongSymbol
		}
	}

	for i := 0; i < len(parts); i += 2 {
		str := parts[i]
		var mult int
		if (i + 1) < len(parts) {
			number := parts[i+1]
			intValue, err := strconv.ParseInt(number, 10, 64)
			if err != nil {
				return "", fmt.Errorf("%w: %w", ErrOnParsingInt, err)
			}
			mult = int(intValue)
		}

		r := rune(str[len(str)-1])
		for j := 0; j < (mult - 1); j++ {
			str += string(r)
		}

		result += str
	}

	return result, nil
}
