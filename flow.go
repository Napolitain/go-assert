package assert

// FlowOption configures a Flow.
type FlowOption func(*Flow)

// Flow validates a semantic path through named steps.
type Flow struct {
	allowed   map[string]map[string]struct{}
	starts    map[string]struct{}
	ends      map[string]struct{}
	mustVisit map[string]struct{}
	maxVisits map[string]int
	visits    map[string]int
	current   string
	started   bool
}

// NewFlow builds a flow validator.
func NewFlow(opts ...FlowOption) *Flow {
	f := &Flow{
		allowed:   make(map[string]map[string]struct{}),
		starts:    make(map[string]struct{}),
		ends:      make(map[string]struct{}),
		mustVisit: make(map[string]struct{}),
		maxVisits: make(map[string]int),
		visits:    make(map[string]int),
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// Edge allows a transition from one step to the next.
func Edge(from, to string) FlowOption {
	return func(f *Flow) {
		if f.allowed[from] == nil {
			f.allowed[from] = make(map[string]struct{})
		}
		f.allowed[from][to] = struct{}{}
	}
}

// Starts restricts the legal starting steps.
func Starts(steps ...string) FlowOption {
	return func(f *Flow) {
		for _, step := range steps {
			f.starts[step] = struct{}{}
		}
	}
}

// Ends restricts the legal terminal steps.
func Ends(steps ...string) FlowOption {
	return func(f *Flow) {
		for _, step := range steps {
			f.ends[step] = struct{}{}
		}
	}
}

// MustVisit requires a step to appear at least once before Check succeeds.
func MustVisit(steps ...string) FlowOption {
	return func(f *Flow) {
		for _, step := range steps {
			f.mustVisit[step] = struct{}{}
		}
	}
}

// MaxVisits limits how many times a step may appear.
func MaxVisits(step string, limit int) FlowOption {
	if limit < 0 {
		panicViolation(
			KindFlow,
			"max-visits limit must be non-negative",
			2,
			[]Field{F("step", step), F("limit", limit)},
		)
	}
	return func(f *Flow) {
		f.maxVisits[step] = limit
	}
}

// Step advances the flow by one semantic step.
func (f *Flow) Step(step string, msgAndArgs ...any) {
	if !f.started {
		if len(f.starts) > 0 && !hasString(f.starts, step) {
			panicViolation(
				KindFlow,
				"step is not an allowed start",
				2,
				[]Field{F("step", step)},
				msgAndArgs...,
			)
		}
		f.started = true
	} else if len(f.allowed) > 0 {
		next, ok := f.allowed[f.current]
		if !ok || !hasString(next, step) {
			panicViolation(
				KindFlow,
				"illegal flow transition",
				2,
				[]Field{F("from", f.current), F("to", step)},
				msgAndArgs...,
			)
		}
	}

	f.current = step
	f.visits[step]++

	if limit, ok := f.maxVisits[step]; ok && f.visits[step] > limit {
		panicViolation(
			KindFlow,
			"step exceeded max visits",
			2,
			[]Field{F("step", step), F("count", f.visits[step]), F("limit", limit)},
			msgAndArgs...,
		)
	}
}

// Check validates terminal flow obligations.
func (f *Flow) Check() {
	if !f.started {
		if len(f.starts) == 0 && len(f.ends) == 0 && len(f.mustVisit) == 0 {
			return
		}
		panicViolation(KindFlow, "flow ended without any steps", 2, nil)
	}

	if len(f.ends) > 0 && !hasString(f.ends, f.current) {
		panicViolation(
			KindFlow,
			"flow ended on a disallowed step",
			2,
			[]Field{F("current", f.current)},
		)
	}

	for step := range f.mustVisit {
		if f.visits[step] > 0 {
			continue
		}
		panicViolation(
			KindFlow,
			"required step was never visited",
			2,
			[]Field{F("step", step)},
		)
	}
}

// TraceOption configures a Trace.
type TraceOption func(*Trace)

// Trace validates semantic enter/leave call structure.
type Trace struct {
	roots     map[string]struct{}
	allowed   map[string]map[string]struct{}
	noReentry map[string]struct{}
	maxDepth  int
	stack     []string
}

// NewTrace builds a trace validator.
func NewTrace(opts ...TraceOption) *Trace {
	t := &Trace{
		roots:     make(map[string]struct{}),
		allowed:   make(map[string]map[string]struct{}),
		noReentry: make(map[string]struct{}),
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Roots restricts the legal top-level scopes.
func Roots(names ...string) TraceOption {
	return func(t *Trace) {
		for _, name := range names {
			t.roots[name] = struct{}{}
		}
	}
}

// ParentChild allows a child scope beneath a specific parent scope.
func ParentChild(parent, child string) TraceOption {
	return func(t *Trace) {
		if t.allowed[parent] == nil {
			t.allowed[parent] = make(map[string]struct{})
		}
		t.allowed[parent][child] = struct{}{}
	}
}

// NoReentry forbids entering a named scope while it is already active higher in the stack.
func NoReentry(names ...string) TraceOption {
	return func(t *Trace) {
		for _, name := range names {
			t.noReentry[name] = struct{}{}
		}
	}
}

// TraceMaxDepth caps nesting depth.
func TraceMaxDepth(depth int) TraceOption {
	if depth <= 0 {
		panicViolation(
			KindTrace,
			"trace max depth must be positive",
			2,
			[]Field{F("depth", depth)},
		)
	}
	return func(t *Trace) {
		t.maxDepth = depth
	}
}

// Enter pushes a semantic frame and returns a matching leave function.
func (t *Trace) Enter(name string, msgAndArgs ...any) func() {
	if len(t.stack) == 0 {
		if len(t.roots) > 0 && !hasString(t.roots, name) {
			panicViolation(
				KindTrace,
				"scope is not an allowed root",
				2,
				[]Field{F("scope", name)},
				msgAndArgs...,
			)
		}
	} else if len(t.allowed) > 0 {
		parent := t.stack[len(t.stack)-1]
		children, ok := t.allowed[parent]
		if !ok || !hasString(children, name) {
			panicViolation(
				KindTrace,
				"illegal parent-child scope transition",
				2,
				[]Field{F("parent", parent), F("child", name)},
				msgAndArgs...,
			)
		}
	}

	if _, ok := t.noReentry[name]; ok && containsString(t.stack, name) {
		panicViolation(
			KindTrace,
			"scope reentry is forbidden",
			2,
			[]Field{F("scope", name), F("stack", append([]string(nil), t.stack...))},
			msgAndArgs...,
		)
	}
	if t.maxDepth > 0 && len(t.stack)+1 > t.maxDepth {
		panicViolation(
			KindTrace,
			"trace exceeded max depth",
			2,
			[]Field{F("scope", name), F("depth", len(t.stack)+1), F("limit", t.maxDepth)},
			msgAndArgs...,
		)
	}

	t.stack = append(t.stack, name)
	return func() {
		t.Leave(name)
	}
}

// Leave pops the most recent semantic frame.
func (t *Trace) Leave(name string, msgAndArgs ...any) {
	if len(t.stack) == 0 {
		panicViolation(
			KindTrace,
			"trace underflow",
			2,
			[]Field{F("scope", name)},
			msgAndArgs...,
		)
	}

	current := t.stack[len(t.stack)-1]
	if current != name {
		panicViolation(
			KindTrace,
			"trace leave order is invalid",
			2,
			[]Field{F("expected", current), F("actual", name)},
			msgAndArgs...,
		)
	}

	t.stack = t.stack[:len(t.stack)-1]
}

// Check ensures every entered scope has been left.
func (t *Trace) Check() {
	if len(t.stack) == 0 {
		return
	}
	panicViolation(
		KindTrace,
		"trace ended with open scopes",
		2,
		[]Field{F("stack", append([]string(nil), t.stack...))},
	)
}

func hasString(set map[string]struct{}, value string) bool {
	_, ok := set[value]
	return ok
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
