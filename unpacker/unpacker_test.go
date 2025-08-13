package unpacker

import (
	"errors"
	"testing"
)

type TestCase struct {
	Data    string
	Result  string
	WantErr error
}

func TestUnpack(t *testing.T) {
	tests := []TestCase{
		{
			Data:    "aaaa",
			Result:  "aaaa",
			WantErr: nil,
		},
		{
			Data:    "a2b",
			Result:  "aab",
			WantErr: nil,
		},
		{
			Data:    "a4",
			Result:  "aaaa",
			WantErr: nil,
		},
		{
			Data:    "ab5",
			Result:  "abbbbb",
			WantErr: nil,
		},
		{
			Data:    "a2b3",
			Result:  "aabbb",
			WantErr: nil,
		},
		{
			Data:    "",
			Result:  "",
			WantErr: ErrEmptyString,
		},
		{
			Data:    "a2b3",
			Result:  "aabbb",
			WantErr: nil,
		},
		{
			Data:    "\\a2b3",
			Result:  "aabbb",
			WantErr: ErrWrongEscapeSymbol,
		},
		{
			Data:    "a2\\b3",
			Result:  "aabbb",
			WantErr: ErrWrongEscapeSymbol,
		},
		{
			Data:    "a\\2b3",
			Result:  "a2bbb",
			WantErr: nil,
		},
		{
			Data:    "a2b\\3",
			Result:  "aab3",
			WantErr: nil,
		},
		{
			Data:    "a2b\\34",
			Result:  "aab3333",
			WantErr: nil,
		},
		{
			Data:    "a2b\\4",
			Result:  "aab4",
			WantErr: nil,
		},
		{
			Data:    "5a2b3",
			Result:  "a2b4",
			WantErr: ErrDigitAtFirstPos,
		},
		{
			Data:    "a!2b3",
			Result:  "a2b4",
			WantErr: ErrWrongSymbol,
		},
	}

	for i, c := range tests {
		r, err := Unpack(c.Data)
		t.Logf("Run testcase #%d", i)
		t.Log(err)
		if !errors.Is(err, c.WantErr) {
			t.Fatalf(
				"TestCase #%d failed, because not equal results for err:\ninput: %s\nwant: %s\nget: %s", i, c.Data, c.WantErr, err,
			)
		}
		if r != c.Result && err == nil {
			t.Fatalf(
				"TestCase #%d failed, because not equal results for string:\ninput: %s\nwant: %s\nget: %s", i, c.Data, c.Result, r,
			)
		}
		t.Logf("Testcase #%d success", i)
	}
}
