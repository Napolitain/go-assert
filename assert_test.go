package assert

import "testing"

func TestTrue(t *testing.T) {
	expectNoPanic(t, func() {
		True(2+2 == 4)
	})

	violation := expectViolation(t, func() {
		True(false, "must be true")
	})

	if violation.Kind != KindAssertion {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
	if violation.Message != "must be true" {
		t.Fatalf("unexpected message: %q", violation.Message)
	}
}

func TestEqual(t *testing.T) {
	expectNoPanic(t, func() {
		Equal([]int{1, 2}, []int{1, 2})
	})

	violation := expectViolation(t, func() {
		Equal("want", "got")
	})

	if violation.Kind != KindAssertion {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
	if len(violation.Fields) != 2 {
		t.Fatalf("unexpected fields: %#v", violation.Fields)
	}
}

func TestNotEmpty(t *testing.T) {
	expectNoPanic(t, func() {
		NotEmpty("x")
		NotEmpty([]int{1})
		NotEmpty(1)
		NotEmpty(struct{ Name string }{Name: "ok"})
	})

	expectViolation(t, func() {
		NotEmpty("")
	})
	expectViolation(t, func() {
		NotEmpty(0)
	})
}
