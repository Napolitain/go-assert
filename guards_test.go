package assert

import "testing"

func TestOnceSet(t *testing.T) {
	var seen OnceSet[string]

	expectNoPanic(t, func() {
		seen.Add("alpha")
	})

	violation := expectViolation(t, func() {
		seen.Add("alpha")
	})

	if violation.Kind != KindCardinality {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestCounterAtMost(t *testing.T) {
	var counter Counter[string]

	expectNoPanic(t, func() {
		counter.AtMost("emit", 1)
	})

	violation := expectViolation(t, func() {
		counter.AtMost("emit", 1)
	})

	if violation.Kind != KindCardinality {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestCounterExpectExactly(t *testing.T) {
	var counter Counter[string]
	counter.ExpectExactly("emit", 2)

	expectNoPanic(t, func() {
		counter.Inc("emit")
		counter.Inc("emit")
		counter.Check()
	})

	var bad Counter[string]
	bad.ExpectExactly("emit", 1)

	violation := expectViolation(t, func() {
		bad.Check()
	})

	if violation.Kind != KindCardinality {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestWriteOnce(t *testing.T) {
	var writeOnce WriteOnce[string, int]

	expectNoPanic(t, func() {
		writeOnce.Set("port", 8080)
	})

	violation := expectViolation(t, func() {
		writeOnce.Set("port", 9090)
	})

	if violation.Kind != KindCardinality {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestBindings(t *testing.T) {
	var bindings Bindings[string, string]

	expectNoPanic(t, func() {
		bindings.BindSame("cfg", "v1")
		bindings.BindSame("cfg", "v1")
	})

	expectViolation(t, func() {
		bindings.BindSame("cfg", "v2")
	})

	var bijection Bindings[string, string]
	expectNoPanic(t, func() {
		bijection.OneToOne("left", "right")
	})

	violation := expectViolation(t, func() {
		bijection.OneToOne("other", "right")
	})

	if violation.Kind != KindBinding {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestClaims(t *testing.T) {
	var claims Claims[string]

	expectNoPanic(t, func() {
		claims.Claim("resource")
		claims.Release("resource")
		claims.Check()
	})

	var leaking Claims[string]
	leaking.Claim("resource")

	violation := expectViolation(t, func() {
		leaking.Check()
	})

	if violation.Kind != KindClaim {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestCoverage(t *testing.T) {
	var coverage Coverage[string]
	coverage.Register("a", "b")

	expectNoPanic(t, func() {
		coverage.Consume("a")
		coverage.Skip("b", "irrelevant")
		coverage.Check()
	})

	var missing Coverage[string]
	missing.Register("x")

	violation := expectViolation(t, func() {
		missing.Check()
	})

	if violation.Kind != KindCoverage {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestFreezeGuard(t *testing.T) {
	var frozen FreezeGuard

	expectNoPanic(t, func() {
		frozen.Mutate("configure")
		frozen.Freeze()
	})

	violation := expectViolation(t, func() {
		frozen.Mutate("late update")
	})

	if violation.Kind != KindFrozen {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}
