package keccaktx

import (
	"reflect"
	"strings"
	"testing"
)

// Minimal assertions, so the vector tests stay the same file as in zklighter-perps without a
// test dependency.
type requireT struct{}

var require requireT

func (requireT) NoError(t *testing.T, err error, msg ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v %v", err, msg)
	}
}

func (requireT) Error(t *testing.T, err error, msg ...any) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error %v", msg)
	}
}

func (requireT) Equal(t *testing.T, want, got any, msg ...any) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("not equal:\nwant %v\ngot  %v\n%v", want, got, msg)
	}
}

func (requireT) Len(t *testing.T, object any, length int, msg ...any) {
	t.Helper()
	if got := reflect.ValueOf(object).Len(); got != length {
		t.Fatalf("length %d instead of %d %v", got, length, msg)
	}
}

func (requireT) NotEmpty(t *testing.T, object any, msg ...any) {
	t.Helper()
	if reflect.ValueOf(object).Len() == 0 {
		t.Fatalf("empty %v", msg)
	}
}

func (requireT) Greater(t *testing.T, a, b int, msg ...any) {
	t.Helper()
	if a <= b {
		t.Fatalf("%d is not greater than %d %v", a, b, msg)
	}
}

func (requireT) Empty(t *testing.T, object any, msg ...any) {
	t.Helper()
	if reflect.ValueOf(object).Len() != 0 {
		t.Fatalf("not empty %v", msg)
	}
}

func (requireT) Zero(t *testing.T, value any, msg ...any) {
	t.Helper()
	if !reflect.ValueOf(value).IsZero() {
		t.Fatalf("%v is not zero %v", value, msg)
	}
}

func (requireT) Contains(t *testing.T, s, substring string, msg ...any) {
	t.Helper()
	if !strings.Contains(s, substring) {
		t.Fatalf("%q does not contain %q %v", s, substring, msg)
	}
}
