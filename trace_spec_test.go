package assert

import "testing"

type mirroredCountContract struct{}

func (mirroredCountContract) String() string {
	return "mirrored replicate/connect counts"
}

func (mirroredCountContract) Require(ctx *ContractContext) {
	replicates := ctx.Count("replicate")
	connects := ctx.Count("connect")
	ctx.Require(
		replicates == connects,
		"replicate and connect counts must match",
		F("replicates", replicates),
		F("connects", connects),
	)
}

func TestTraceSpecForEachConstantWindow(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generateTasks",
			CountOf("setParameter").Eq(Const(2)),
			DistinctField("setParameter", "name"),
			SameField("setParameter", "mode"),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks", F("batch", "a"))
	run.Mark("setParameter", F("name", "alpha"), F("mode", "fast"))
	run.Mark("setParameter", F("name", "beta"), F("mode", "fast"))
	run.Mark("generateTasks", F("batch", "b"))
	run.Mark("setParameter", F("name", "gamma"), F("mode", "fast"))
	run.Mark("setParameter", F("name", "delta"), F("mode", "fast"))

	expectNoPanic(t, func() {
		run.Check()
	})
}

func TestTraceSpecFactorFormula(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generateTasks",
			CountOf("setParameter").Eq(Mul(Const(2), EventCount("task"))),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks")
	run.Mark("task")
	run.Mark("setParameter")
	run.Mark("setParameter")
	run.Mark("task")
	run.Mark("setParameter")
	run.Mark("setParameter")

	expectNoPanic(t, func() {
		run.Check()
	})
}

func TestTraceSpecAnchorIntExpectation(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generateTasks",
			CountOf("setParameter").Eq(AnchorInt("expectedParams")),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks", F("expectedParams", 3))
	run.Mark("setParameter")
	run.Mark("setParameter")
	run.Mark("setParameter")

	expectNoPanic(t, func() {
		run.Check()
	})
}

func TestTraceSpecInvariantAndGlobalCountFailure(t *testing.T) {
	spec := NewTraceSpec(
		Global(
			CountOf("writeOutput").AtMost(Const(1)),
			Invariant("setParameter must only happen after generateTasks", func(window TraceWindow) bool {
				seenGenerate := false
				for _, event := range window.Events() {
					switch event.Name {
					case "generateTasks":
						seenGenerate = true
					case "setParameter":
						if !seenGenerate {
							return false
						}
					}
				}
				return true
			}),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks")
	run.Mark("writeOutput")
	run.Mark("writeOutput")

	violation := expectViolation(t, func() {
		run.Check()
	})

	if violation.Kind != KindTraceSpec {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestTraceSpecComplexChainContracts(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generate",
			All(
				Sequence("generate", "setParameter", "encapsulate"),
				Count("replicate").Eq(Const(3)),
				Count("connect").Eq(EventCount("replicate")),
				BeforeAll("encapsulate", "replicate"),
				BeforeAll("replicate", "connect"),
				PhaseOrder("generate", "setParameter", "encapsulate", "replicate", "connect"),
				Consecutive("replicate"),
				Consecutive("connect"),
				mirroredCountContract{},
			),
		),
	)

	run := spec.Start()
	run.Mark("generate")
	run.Mark("setParameter")
	run.Mark("encapsulate")
	run.Mark("replicate")
	run.Mark("replicate")
	run.Mark("replicate")
	run.Mark("connect")
	run.Mark("connect")
	run.Mark("connect")

	expectNoPanic(t, func() {
		run.Check()
	})
}

func TestTraceSpecPhaseOrderFailure(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generate",
			All(
				PhaseOrder("generate", "setParameter", "encapsulate", "replicate", "connect"),
				BeforeAll("replicate", "connect"),
			),
		),
	)

	run := spec.Start()
	run.Mark("generate")
	run.Mark("setParameter")
	run.Mark("encapsulate")
	run.Mark("replicate")
	run.Mark("connect")
	run.Mark("replicate")

	violation := expectViolation(t, func() {
		run.Check()
	})

	if violation.Kind != KindTraceSpec {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestTraceSpecConsecutiveFailure(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generate",
			Consecutive("replicate"),
		),
	)

	run := spec.Start()
	run.Mark("generate")
	run.Mark("replicate")
	run.Mark("note")
	run.Mark("replicate")

	violation := expectViolation(t, func() {
		run.Check()
	})

	if violation.Kind != KindTraceSpec {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestTraceSpecForEachUntilFailure(t *testing.T) {
	spec := NewTraceSpec(
		ForEachUntil("generateTasks", "finishGenerate",
			CountOf("setParameter").Eq(Const(2)),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks")
	run.Mark("setParameter")
	run.Mark("finishGenerate")

	violation := expectViolation(t, func() {
		run.Check()
	})

	if violation.Kind != KindTraceSpec {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestTraceSpecDistinctFieldFailure(t *testing.T) {
	spec := NewTraceSpec(
		ForEach("generateTasks",
			DistinctField("setParameter", "name"),
		),
	)

	run := spec.Start()
	run.Mark("generateTasks")
	run.Mark("setParameter", F("name", "dup"))
	run.Mark("setParameter", F("name", "dup"))

	violation := expectViolation(t, func() {
		run.Check()
	})

	if violation.Kind != KindTraceSpec {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}
