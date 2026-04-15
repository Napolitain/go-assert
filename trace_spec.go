package assert

import (
	"fmt"
	"reflect"
	"strings"
)

// TraceSpec validates semantic event streams against windowed rules.
type TraceSpec struct {
	rules []TraceSpecRule
}

// NewTraceSpec builds a trace specification from global and per-anchor rules.
func NewTraceSpec(rules ...TraceSpecRule) *TraceSpec {
	return &TraceSpec{rules: append([]TraceSpecRule(nil), rules...)}
}

// Start creates a new event stream recorder bound to the specification.
func (s *TraceSpec) Start() *TraceRun {
	return &TraceRun{spec: s}
}

// Check validates a pre-recorded event stream against the specification.
func (s *TraceSpec) Check(events []TraceEvent) {
	if s == nil {
		return
	}

	ctx := traceSpecContext{events: cloneEvents(events)}
	for _, rule := range s.rules {
		if rule == nil {
			continue
		}
		rule.applyTraceSpec(ctx)
	}
}

// TraceRun records semantic trace events for a TraceSpec.
type TraceRun struct {
	spec   *TraceSpec
	events []TraceEvent
}

// Mark appends an event to the semantic trace.
func (r *TraceRun) Mark(name string, fields ...Field) {
	r.events = append(r.events, TraceEvent{
		Name:     name,
		Fields:   append([]Field(nil), fields...),
		Location: callerLocation(2),
	})
}

// Events returns a copy of the recorded event stream.
func (r *TraceRun) Events() []TraceEvent {
	if r == nil {
		return nil
	}
	return cloneEvents(r.events)
}

// Check validates the recorded event stream against the bound specification.
func (r *TraceRun) Check() {
	if r == nil || r.spec == nil {
		return
	}
	r.spec.Check(r.events)
}

// TraceEvent is a semantic point in the trace.
type TraceEvent struct {
	Name     string
	Fields   []Field
	Location Location
}

// Field looks up a named field on the event.
func (e TraceEvent) Field(name string) (any, bool) {
	for _, field := range e.Fields {
		if field.Name == name {
			return field.Value, true
		}
	}
	return nil, false
}

// IntField looks up a named integer field on the event.
func (e TraceEvent) IntField(name string) (int, bool) {
	value, ok := e.Field(name)
	if !ok {
		return 0, false
	}
	return valueAsInt(value)
}

// TraceWindow is the event slice currently being validated by a contract.
type TraceWindow struct {
	events      []TraceEvent
	start       int
	end         int
	anchorIndex int
	anchor      *TraceEvent
}

// Events returns a copy of the events that belong to the window.
func (w TraceWindow) Events() []TraceEvent {
	return cloneEvents(w.events)
}

// Matching returns all events with the given name inside the window.
func (w TraceWindow) Matching(name string) []TraceEvent {
	matches := make([]TraceEvent, 0)
	for _, event := range w.events {
		if event.Name == name {
			matches = append(matches, cloneEvent(event))
		}
	}
	return matches
}

// Count returns how many times an event name appears inside the window.
func (w TraceWindow) Count(name string) int {
	count := 0
	for _, event := range w.events {
		if event.Name == name {
			count++
		}
	}
	return count
}

// Names returns the ordered event names inside the window.
func (w TraceWindow) Names() []string {
	names := make([]string, len(w.events))
	for i, event := range w.events {
		names[i] = event.Name
	}
	return names
}

// Range returns the window bounds in the original trace, using an exclusive end index.
func (w TraceWindow) Range() (start, end int) {
	return w.start, w.end
}

// Anchor returns the event that opened the window, if any.
func (w TraceWindow) Anchor() (TraceEvent, bool) {
	if w.anchor == nil {
		return TraceEvent{}, false
	}
	return cloneEvent(*w.anchor), true
}

// AnchorField looks up a named field on the anchor event.
func (w TraceWindow) AnchorField(name string) (any, bool) {
	anchor, ok := w.Anchor()
	if !ok {
		return nil, false
	}
	return anchor.Field(name)
}

// AnchorInt looks up a named integer field on the anchor event.
func (w TraceWindow) AnchorInt(name string) (int, bool) {
	anchor, ok := w.Anchor()
	if !ok {
		return 0, false
	}
	return anchor.IntField(name)
}

// TraceSpecRule applies trace-wide or window-producing validation.
type TraceSpecRule interface {
	applyTraceSpec(traceSpecContext)
}

// Contract is a first-class trace window requirement.
type Contract interface {
	Require(*ContractContext)
	String() string
}

// TraceWindowRule is kept as an alias for Contract for compatibility with the
// earlier draft API.
type TraceWindowRule = Contract

// TraceIntExpr evaluates an integer value inside a trace window.
type TraceIntExpr interface {
	evalTraceInt(TraceWindow) (int, error)
	String() string
}

type traceSpecRuleFunc func(traceSpecContext)

func (f traceSpecRuleFunc) applyTraceSpec(ctx traceSpecContext) {
	f(ctx)
}

type contractFunc struct {
	description string
	fn          func(*ContractContext)
}

func (c contractFunc) Require(ctx *ContractContext) {
	c.fn(ctx)
}

func (c contractFunc) String() string {
	return c.description
}

type traceSpecContext struct {
	events []TraceEvent
}

// ContractContext gives a Contract access to the current trace window and to
// uniform failure helpers.
type ContractContext struct {
	Window   TraceWindow
	contract Contract
}

// Apply runs a nested contract inside the same window, preserving contract
// attribution in panic payloads.
func (c *ContractContext) Apply(contract Contract) {
	if contract == nil {
		return
	}
	contract.Require(&ContractContext{
		Window:   c.Window,
		contract: contract,
	})
}

// Events returns a copy of the current window events.
func (c *ContractContext) Events() []TraceEvent {
	return c.Window.Events()
}

// Count returns how many times an event appears in the current window.
func (c *ContractContext) Count(name string) int {
	return c.Window.Count(name)
}

// Anchor returns the current anchor event, if any.
func (c *ContractContext) Anchor() (TraceEvent, bool) {
	return c.Window.Anchor()
}

// AnchorInt reads an integer field from the anchor event.
func (c *ContractContext) AnchorInt(name string) (int, bool) {
	return c.Window.AnchorInt(name)
}

// Require panics when ok is false.
func (c *ContractContext) Require(ok bool, defaultMessage string, fields ...Field) {
	if ok {
		return
	}
	c.Fail(defaultMessage, fields...)
}

// Fail panics at the window location.
func (c *ContractContext) Fail(defaultMessage string, fields ...Field) {
	c.FailAt(traceWindowLocation(c.Window), defaultMessage, fields...)
}

// FailAt panics at a specific event location.
func (c *ContractContext) FailAt(location Location, defaultMessage string, fields ...Field) {
	enriched := append(windowFields(c.Window), fields...)
	if c.contract != nil {
		enriched = append(enriched, F("contract", c.contract.String()))
	}
	panicTraceSpecViolation(location, defaultMessage, enriched)
}

// MustInt evaluates an expression and panics when it is invalid.
func (c *ContractContext) MustInt(expr TraceIntExpr) int {
	if expr == nil {
		c.Fail("trace expression is nil")
	}

	value, err := expr.evalTraceInt(c.Window)
	if err != nil {
		c.Fail(
			"trace expression could not be evaluated",
			F("expr", traceExprString(expr)),
			F("error", err.Error()),
		)
	}
	if value < 0 {
		c.Fail(
			"trace expression evaluated to a negative value",
			F("expr", traceExprString(expr)),
			F("value", value),
		)
	}
	return value
}

// Global applies contracts to the entire event stream as one window.
func Global(contracts ...Contract) TraceSpecRule {
	copied := append([]Contract(nil), contracts...)
	return traceSpecRuleFunc(func(ctx traceSpecContext) {
		window := TraceWindow{
			events:      ctx.events,
			start:       0,
			end:         len(ctx.events),
			anchorIndex: -1,
		}
		applyContracts(window, copied)
	})
}

// ForEach applies contracts to each anchor window from an anchor event up to
// the next event with the same name, or the end of the trace.
func ForEach(anchor string, contracts ...Contract) TraceSpecRule {
	copied := append([]Contract(nil), contracts...)
	return traceSpecRuleFunc(func(ctx traceSpecContext) {
		for i, event := range ctx.events {
			if event.Name != anchor {
				continue
			}

			end := len(ctx.events)
			for j := i + 1; j < len(ctx.events); j++ {
				if ctx.events[j].Name == anchor {
					end = j
					break
				}
			}

			window := TraceWindow{
				events:      ctx.events[i:end],
				start:       i,
				end:         end,
				anchorIndex: i,
				anchor:      &ctx.events[i],
			}
			applyContracts(window, copied)
		}
	})
}

// ForEachUntil applies contracts to each anchor window from an anchor event up
// to the first terminator event after it. When found, the terminator is
// included in the window.
func ForEachUntil(anchor, terminator string, contracts ...Contract) TraceSpecRule {
	copied := append([]Contract(nil), contracts...)
	return traceSpecRuleFunc(func(ctx traceSpecContext) {
		for i, event := range ctx.events {
			if event.Name != anchor {
				continue
			}

			end := len(ctx.events)
			for j := i + 1; j < len(ctx.events); j++ {
				if ctx.events[j].Name == terminator {
					end = j + 1
					break
				}
			}

			window := TraceWindow{
				events:      ctx.events[i:end],
				start:       i,
				end:         end,
				anchorIndex: i,
				anchor:      &ctx.events[i],
			}
			applyContracts(window, copied)
		}
	})
}

// ContractFunc builds a custom Contract from a function.
func ContractFunc(description string, fn func(*ContractContext)) Contract {
	if description == "" {
		description = "contract"
	}
	return contractFunc{
		description: description,
		fn:          fn,
	}
}

// All composes multiple contracts and requires each one to pass.
func All(contracts ...Contract) Contract {
	copied := append([]Contract(nil), contracts...)
	return ContractFunc("All("+joinContractStrings(copied)+")", func(ctx *ContractContext) {
		for _, contract := range copied {
			ctx.Apply(contract)
		}
	})
}

// TraceCount builds count-based contracts for a named event.
type TraceCount struct {
	name string
}

// Count selects a named event count inside a trace window.
func Count(name string) TraceCount {
	return CountOf(name)
}

// CountOf selects a named event count inside a trace window.
func CountOf(name string) TraceCount {
	return TraceCount{name: name}
}

// Eq requires the event count to equal the evaluated expression.
func (c TraceCount) Eq(expr TraceIntExpr) Contract {
	description := fmt.Sprintf("Count(%q).Eq(%s)", c.name, traceExprString(expr))
	return ContractFunc(description, func(ctx *ContractContext) {
		actual := ctx.Count(c.name)
		expected := ctx.MustInt(expr)
		ctx.Require(
			actual == expected,
			"event count does not match expectation",
			F("event", c.name),
			F("actual", actual),
			F("expected", expected),
			F("expected_expr", traceExprString(expr)),
		)
	})
}

// AtMost requires the event count not to exceed the evaluated expression.
func (c TraceCount) AtMost(expr TraceIntExpr) Contract {
	description := fmt.Sprintf("Count(%q).AtMost(%s)", c.name, traceExprString(expr))
	return ContractFunc(description, func(ctx *ContractContext) {
		actual := ctx.Count(c.name)
		limit := ctx.MustInt(expr)
		ctx.Require(
			actual <= limit,
			"event count exceeded expectation",
			F("event", c.name),
			F("actual", actual),
			F("limit", limit),
			F("limit_expr", traceExprString(expr)),
		)
	})
}

// AtLeast requires the event count to be at least the evaluated expression.
func (c TraceCount) AtLeast(expr TraceIntExpr) Contract {
	description := fmt.Sprintf("Count(%q).AtLeast(%s)", c.name, traceExprString(expr))
	return ContractFunc(description, func(ctx *ContractContext) {
		actual := ctx.Count(c.name)
		minimum := ctx.MustInt(expr)
		ctx.Require(
			actual >= minimum,
			"event count is below expectation",
			F("event", c.name),
			F("actual", actual),
			F("minimum", minimum),
			F("minimum_expr", traceExprString(expr)),
		)
	})
}

// Between requires the event count to fall inside the inclusive evaluated range.
func (c TraceCount) Between(minExpr, maxExpr TraceIntExpr) Contract {
	description := fmt.Sprintf("Count(%q).Between(%s, %s)", c.name, traceExprString(minExpr), traceExprString(maxExpr))
	return ContractFunc(description, func(ctx *ContractContext) {
		actual := ctx.Count(c.name)
		minimum := ctx.MustInt(minExpr)
		maximum := ctx.MustInt(maxExpr)
		ctx.Require(
			minimum <= maximum,
			"trace count range is invalid",
			F("event", c.name),
			F("minimum", minimum),
			F("maximum", maximum),
		)
		ctx.Require(
			actual >= minimum && actual <= maximum,
			"event count is outside the expected range",
			F("event", c.name),
			F("actual", actual),
			F("minimum", minimum),
			F("maximum", maximum),
		)
	})
}

// Never requires that a named event never appears inside the window.
func Never(name string) Contract {
	return CountOf(name).Eq(Const(0))
}

// Distinct is a short alias for DistinctField.
func Distinct(eventName, fieldName string) Contract {
	return DistinctField(eventName, fieldName)
}

// DistinctField requires all matching events to carry distinct values for a field.
func DistinctField(eventName, fieldName string) Contract {
	description := fmt.Sprintf("Distinct(%q, %q)", eventName, fieldName)
	return ContractFunc(description, func(ctx *ContractContext) {
		type seenValue struct {
			value any
			index int
		}

		seen := make([]seenValue, 0)
		for i, event := range ctx.Window.events {
			if event.Name != eventName {
				continue
			}

			value, ok := event.Field(fieldName)
			if !ok {
				ctx.FailAt(
					event.Location,
					"event is missing a required distinct field",
					F("event", eventName),
					F("field", fieldName),
					F("event_index", ctx.Window.start+i),
				)
			}

			for _, previous := range seen {
				if !reflect.DeepEqual(previous.value, value) {
					continue
				}
				ctx.FailAt(
					event.Location,
					"field must be distinct within the trace window",
					F("event", eventName),
					F("field", fieldName),
					F("value", value),
					F("first_index", previous.index),
					F("duplicate_index", ctx.Window.start+i),
				)
			}

			seen = append(seen, seenValue{
				value: value,
				index: ctx.Window.start + i,
			})
		}
	})
}

// Same is a short alias for SameField.
func Same(eventName, fieldName string) Contract {
	return SameField(eventName, fieldName)
}

// SameField requires all matching events to carry the same value for a field.
func SameField(eventName, fieldName string) Contract {
	description := fmt.Sprintf("Same(%q, %q)", eventName, fieldName)
	return ContractFunc(description, func(ctx *ContractContext) {
		var (
			reference      any
			referenceSet   bool
			referenceIndex int
		)

		for i, event := range ctx.Window.events {
			if event.Name != eventName {
				continue
			}

			value, ok := event.Field(fieldName)
			if !ok {
				ctx.FailAt(
					event.Location,
					"event is missing a required sameness field",
					F("event", eventName),
					F("field", fieldName),
					F("event_index", ctx.Window.start+i),
				)
			}

			if !referenceSet {
				reference = value
				referenceSet = true
				referenceIndex = ctx.Window.start + i
				continue
			}

			if reflect.DeepEqual(reference, value) {
				continue
			}

			ctx.FailAt(
				event.Location,
				"field must stay constant within the trace window",
				F("event", eventName),
				F("field", fieldName),
				F("expected", reference),
				F("actual", value),
				F("reference_index", referenceIndex),
				F("event_index", ctx.Window.start+i),
			)
		}
	})
}

// Invariant runs a custom boolean predicate against the window.
func Invariant(description string, fn func(TraceWindow) bool) Contract {
	return ContractFunc("Invariant("+description+")", func(ctx *ContractContext) {
		ctx.Require(fn(ctx.Window), "trace invariant failed", F("description", description))
	})
}

// Sequence requires a contiguous ordered sequence of events to appear somewhere
// inside the current window.
func Sequence(names ...string) Contract {
	copied := append([]string(nil), names...)
	return ContractFunc("Sequence("+joinQuoted(copied)+")", func(ctx *ContractContext) {
		if len(copied) == 0 {
			return
		}
		if len(ctx.Window.events) < len(copied) {
			ctx.Fail(
				"trace window is shorter than the required sequence",
				F("sequence", copied),
				F("window_events", ctx.Window.Names()),
			)
		}

		for start := 0; start+len(copied) <= len(ctx.Window.events); start++ {
			match := true
			for offset, name := range copied {
				if ctx.Window.events[start+offset].Name != name {
					match = false
					break
				}
			}
			if match {
				return
			}
		}

		ctx.Fail(
			"required event sequence was not found",
			F("sequence", copied),
			F("window_events", ctx.Window.Names()),
		)
	})
}

// BeforeAll requires every occurrence of first to appear before every
// occurrence of second.
func BeforeAll(first, second string) Contract {
	description := fmt.Sprintf("BeforeAll(%q, %q)", first, second)
	return ContractFunc(description, func(ctx *ContractContext) {
		secondSeen := false
		secondIndex := -1
		for i, event := range ctx.Window.events {
			if event.Name == second && !secondSeen {
				secondSeen = true
				secondIndex = ctx.Window.start + i
			}
			if event.Name == first && secondSeen {
				ctx.FailAt(
					event.Location,
					"event appears after a later phase has already started",
					F("first", first),
					F("second", second),
					F("event_index", ctx.Window.start+i),
					F("second_index", secondIndex),
				)
			}
		}
	})
}

// PhaseOrder requires matching event names to progress monotonically through the
// declared phases, without backtracking.
func PhaseOrder(phases ...string) Contract {
	copied := append([]string(nil), phases...)
	phaseIndex := make(map[string]int, len(copied))
	for i, phase := range copied {
		if _, exists := phaseIndex[phase]; exists {
			panicViolation(
				KindTraceSpec,
				"phase order contains duplicate phase names",
				2,
				[]Field{F("phase", phase)},
			)
		}
		phaseIndex[phase] = i
	}

	return ContractFunc("PhaseOrder("+joinQuoted(copied)+")", func(ctx *ContractContext) {
		currentPhase := -1
		currentPhaseName := ""
		currentPhaseIndex := -1

		for i, event := range ctx.Window.events {
			nextPhase, ok := phaseIndex[event.Name]
			if !ok {
				continue
			}
			if nextPhase < currentPhase {
				ctx.FailAt(
					event.Location,
					"event violates declared phase order",
					F("event", event.Name),
					F("event_index", ctx.Window.start+i),
					F("current_phase", currentPhaseName),
					F("current_phase_index", currentPhaseIndex),
				)
			}
			if nextPhase > currentPhase {
				currentPhase = nextPhase
				currentPhaseName = copied[nextPhase]
				currentPhaseIndex = ctx.Window.start + i
			}
		}
	})
}

// Consecutive requires all occurrences of a named event to appear in one
// contiguous block.
func Consecutive(name string) Contract {
	description := fmt.Sprintf("Consecutive(%q)", name)
	return ContractFunc(description, func(ctx *ContractContext) {
		seen := false
		gap := false
		firstIndex := -1
		lastIndex := -1

		for i, event := range ctx.Window.events {
			if event.Name == name {
				if gap {
					ctx.FailAt(
						event.Location,
						"event occurrences must be consecutive",
						F("event", name),
						F("first_index", firstIndex),
						F("last_index", lastIndex),
						F("reentry_index", ctx.Window.start+i),
					)
				}
				if !seen {
					firstIndex = ctx.Window.start + i
					seen = true
				}
				lastIndex = ctx.Window.start + i
				continue
			}
			if seen {
				gap = true
			}
		}
	})
}

type traceConstExpr struct {
	value int
}

// Const returns a constant integer expression.
func Const(value int) TraceIntExpr {
	return traceConstExpr{value: value}
}

func (e traceConstExpr) evalTraceInt(_ TraceWindow) (int, error) {
	return e.value, nil
}

func (e traceConstExpr) String() string {
	return fmt.Sprintf("%d", e.value)
}

type traceAnchorIntExpr struct {
	field string
}

// AnchorInt reads an integer field from the current anchor event.
func AnchorInt(field string) TraceIntExpr {
	return traceAnchorIntExpr{field: field}
}

func (e traceAnchorIntExpr) evalTraceInt(window TraceWindow) (int, error) {
	value, ok := window.AnchorInt(e.field)
	if !ok {
		return 0, fmt.Errorf("anchor field %q is missing or not an integer", e.field)
	}
	return value, nil
}

func (e traceAnchorIntExpr) String() string {
	return fmt.Sprintf("anchor[%q]", e.field)
}

type traceEventCountExpr struct {
	name string
}

// EventCount returns the number of matching events inside the current window.
func EventCount(name string) TraceIntExpr {
	return traceEventCountExpr{name: name}
}

func (e traceEventCountExpr) evalTraceInt(window TraceWindow) (int, error) {
	return window.Count(e.name), nil
}

func (e traceEventCountExpr) String() string {
	return fmt.Sprintf("count(%q)", e.name)
}

type traceBinaryExpr struct {
	op    string
	left  TraceIntExpr
	right TraceIntExpr
	fn    func(int, int) int
}

// Add sums two integer expressions.
func Add(left, right TraceIntExpr) TraceIntExpr {
	return traceBinaryExpr{
		op:    "+",
		left:  left,
		right: right,
		fn:    func(a, b int) int { return a + b },
	}
}

// Sub subtracts the right expression from the left expression.
func Sub(left, right TraceIntExpr) TraceIntExpr {
	return traceBinaryExpr{
		op:    "-",
		left:  left,
		right: right,
		fn:    func(a, b int) int { return a - b },
	}
}

// Mul multiplies two integer expressions.
func Mul(left, right TraceIntExpr) TraceIntExpr {
	return traceBinaryExpr{
		op:    "*",
		left:  left,
		right: right,
		fn:    func(a, b int) int { return a * b },
	}
}

func (e traceBinaryExpr) evalTraceInt(window TraceWindow) (int, error) {
	if e.left == nil || e.right == nil {
		return 0, fmt.Errorf("binary expression %q has a nil operand", e.op)
	}
	left, err := e.left.evalTraceInt(window)
	if err != nil {
		return 0, err
	}
	right, err := e.right.evalTraceInt(window)
	if err != nil {
		return 0, err
	}
	return e.fn(left, right), nil
}

func (e traceBinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", traceExprString(e.left), e.op, traceExprString(e.right))
}

func applyContracts(window TraceWindow, contracts []Contract) {
	ctx := &ContractContext{Window: window}
	for _, contract := range contracts {
		ctx.Apply(contract)
	}
}

func panicTraceSpecViolation(location Location, defaultMessage string, fields []Field, msgAndArgs ...any) {
	panic(Violation{
		Kind:     KindTraceSpec,
		Message:  formatMessage(defaultMessage, msgAndArgs...),
		Fields:   append([]Field(nil), fields...),
		Location: location,
	})
}

func traceWindowLocation(window TraceWindow) Location {
	if window.anchor != nil {
		return window.anchor.Location
	}
	if len(window.events) > 0 {
		return window.events[0].Location
	}
	return Location{}
}

func windowFields(window TraceWindow) []Field {
	fields := []Field{
		F("window_start", window.start),
		F("window_end", window.end),
	}
	if window.anchor != nil {
		fields = append(fields,
			F("anchor", window.anchor.Name),
			F("anchor_index", window.anchorIndex),
		)
	}
	return fields
}

func cloneEvent(event TraceEvent) TraceEvent {
	return TraceEvent{
		Name:     event.Name,
		Fields:   append([]Field(nil), event.Fields...),
		Location: event.Location,
	}
}

func cloneEvents(events []TraceEvent) []TraceEvent {
	cloned := make([]TraceEvent, len(events))
	for i, event := range events {
		cloned[i] = cloneEvent(event)
	}
	return cloned
}

func valueAsInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	default:
		rv := reflect.ValueOf(value)
		if !rv.IsValid() {
			return 0, false
		}
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(rv.Int()), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return int(rv.Uint()), true
		default:
			return 0, false
		}
	}
}

func traceExprString(expr TraceIntExpr) string {
	if expr == nil {
		return "<nil>"
	}
	return expr.String()
}

func joinContractStrings(contracts []Contract) string {
	parts := make([]string, 0, len(contracts))
	for _, contract := range contracts {
		if contract == nil {
			continue
		}
		parts = append(parts, contract.String())
	}
	return strings.Join(parts, ", ")
}

func joinQuoted(values []string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = fmt.Sprintf("%q", value)
	}
	return strings.Join(parts, ", ")
}
