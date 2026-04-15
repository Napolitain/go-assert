package assert

import "testing"

func expectViolation(t *testing.T, fn func()) (got Violation) {
	t.Helper()

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("expected panic")
		}

		violation, ok := recovered.(Violation)
		if !ok {
			t.Fatalf("expected Violation panic, got %T", recovered)
		}
		got = violation
	}()

	fn()
	return Violation{}
}

func expectNoPanic(t *testing.T, fn func()) {
	t.Helper()

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("unexpected panic: %v", recovered)
		}
	}()

	fn()
}
