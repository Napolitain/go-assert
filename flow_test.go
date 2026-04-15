package assert

import "testing"

func TestFlow(t *testing.T) {
	flow := NewFlow(
		Starts("start"),
		Edge("start", "load"),
		Edge("load", "emit"),
		Ends("emit"),
		MustVisit("load"),
		MaxVisits("emit", 1),
	)

	expectNoPanic(t, func() {
		flow.Step("start")
		flow.Step("load")
		flow.Step("emit")
		flow.Check()
	})
}

func TestFlowInvalidTransition(t *testing.T) {
	flow := NewFlow(
		Starts("start"),
		Edge("start", "load"),
		Edge("load", "emit"),
		Ends("emit"),
	)

	flow.Step("start")

	violation := expectViolation(t, func() {
		flow.Step("emit")
	})

	if violation.Kind != KindFlow {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}

func TestTrace(t *testing.T) {
	trace := NewTrace(
		Roots("Generate"),
		ParentChild("Generate", "Resolve"),
		ParentChild("Resolve", "Emit"),
		NoReentry("Resolve"),
		TraceMaxDepth(3),
	)

	expectNoPanic(t, func() {
		doneGenerate := trace.Enter("Generate")
		doneResolve := trace.Enter("Resolve")
		doneEmit := trace.Enter("Emit")
		doneEmit()
		doneResolve()
		doneGenerate()
		trace.Check()
	})
}

func TestTraceReentry(t *testing.T) {
	trace := NewTrace(NoReentry("Resolve"))
	doneResolve := trace.Enter("Resolve")

	violation := expectViolation(t, func() {
		trace.Enter("Resolve")
	})

	doneResolve()

	if violation.Kind != KindTrace {
		t.Fatalf("unexpected kind: %s", violation.Kind)
	}
}
