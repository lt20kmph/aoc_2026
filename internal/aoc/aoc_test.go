package aoc

import (
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"simple", "a\nb\n", []string{"a", "b"}},
		{"no trailing newline", "a\nb", []string{"a", "b"}},
		{"interior blank line", "a\n\nb\n", []string{"a", "", "b"}},
		{"empty", "", nil},
		{"only newline", "\n", nil},
	}
	for _, tc := range tests {
		if got := Lines(tc.input); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: Lines(%q) = %q, want %q", tc.name, tc.input, got, tc.want)
		}
	}
}

func TestMustAtoi(t *testing.T) {
	if got := MustAtoi("42"); got != 42 {
		t.Errorf(`MustAtoi("42") = %d`, got)
	}
	if got := MustAtoi(" -7 "); got != -7 {
		t.Errorf(`MustAtoi(" -7 ") = %d`, got)
	}
}
