package days_test

import (
	"reflect"
	"testing"

	"adventofcode2026/days"
)

func TestSplitLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", []string{}},
		{"single line", "hello", []string{"hello"}},
		{"multiple lines", "hello\nworld", []string{"hello", "world"}},
		{"final newline", "hello\nworld\n", []string{"hello", "world"}},
		{"CRLF", "hello\r\nworld\r\n", []string{"hello", "world"}},
		{"blank lines", "\nhello\n\n", []string{"", "hello", ""}},
		{"whitespace", " hello \n\tworld\t", []string{" hello ", "\tworld\t"}},
		{"blank line only", "\n", []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := days.SplitLines([]byte(tt.input)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitLines() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
