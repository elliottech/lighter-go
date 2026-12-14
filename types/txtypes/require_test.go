package txtypes

import (
	"reflect"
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

func (requireT) True(t *testing.T, value bool, msg ...any) {
	t.Helper()
	if !value {
		t.Fatalf("not true %v", msg)
	}
}
