package gee

import (
	"reflect"
	"testing"
)

func TestRouter(t *testing.T) {
	tests := []struct {
		pattern  string
		expected []string
	}{
		{"/p/hello", []string{"p", "hello"}},
		{"/p/:lang", []string{"p", ":lang"}},
		{"/static/*filepath", []string{"static", "*filepath"}},
		{"/", []string{}},
		{"//p//hello//", []string{"p", "hello"}},
	}
	for _, test := range tests {
		got := parsePattern(test.pattern)
		if !reflect.DeepEqual(got, test.expected) {
			t.Errorf("parsePattern(%q) = %q, want ^%q\n", test.pattern, got, test.expected)
		}
	}
}
