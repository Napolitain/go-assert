package assert

type countRange struct {
	Min int
	Max int
}

// Counter tracks how many times a key was observed.
type Counter[K comparable] struct {
	counts       map[K]int
	expectations map[K]countRange
}

// Inc increments a key and returns the new count.
func (c *Counter[K]) Inc(key K) int {
	c.ensureMaps()
	c.counts[key]++

	count := c.counts[key]
	if expected, ok := c.expectations[key]; ok && count > expected.Max {
		panicViolation(
			KindCardinality,
			"count exceeded configured maximum",
			2,
			[]Field{F("key", key), F("count", count), F("max", expected.Max)},
		)
	}

	return count
}

// Count returns the current count for key.
func (c *Counter[K]) Count(key K) int {
	if c == nil || c.counts == nil {
		return 0
	}
	return c.counts[key]
}

// AtMost increments key and panics when the resulting count is above limit.
func (c *Counter[K]) AtMost(key K, limit int, msgAndArgs ...any) int {
	if limit < 0 {
		panicViolation(
			KindCardinality,
			"at-most limit must be non-negative",
			2,
			[]Field{F("key", key), F("limit", limit)},
		)
	}

	c.ensureMaps()
	c.counts[key]++

	count := c.counts[key]
	if count <= limit {
		return count
	}

	panicViolation(
		KindCardinality,
		"count exceeded limit",
		2,
		[]Field{F("key", key), F("count", count), F("limit", limit)},
		msgAndArgs...,
	)
	return count
}

// ExpectExactly requires the final count for key to equal want.
func (c *Counter[K]) ExpectExactly(key K, want int) {
	if want < 0 {
		panicViolation(
			KindCardinality,
			"exact count must be non-negative",
			2,
			[]Field{F("key", key), F("want", want)},
		)
	}
	c.expectRange(key, countRange{Min: want, Max: want}, 2)
}

// ExpectBetween requires the final count for key to be inside [min, max].
func (c *Counter[K]) ExpectBetween(key K, min, max int) {
	if min < 0 || max < min {
		panicViolation(
			KindCardinality,
			"invalid count range",
			2,
			[]Field{F("key", key), F("min", min), F("max", max)},
		)
	}
	c.expectRange(key, countRange{Min: min, Max: max}, 2)
}

// Check validates all configured final count expectations.
func (c *Counter[K]) Check() {
	if c == nil {
		return
	}
	for key, expected := range c.expectations {
		count := c.counts[key]
		if count >= expected.Min && count <= expected.Max {
			continue
		}

		panicViolation(
			KindCardinality,
			"final count is outside the configured range",
			2,
			[]Field{
				F("key", key),
				F("count", count),
				F("min", expected.Min),
				F("max", expected.Max),
			},
		)
	}
}

func (c *Counter[K]) ensureMaps() {
	if c.counts == nil {
		c.counts = make(map[K]int)
	}
	if c.expectations == nil {
		c.expectations = make(map[K]countRange)
	}
}

func (c *Counter[K]) expectRange(key K, expected countRange, skip int) {
	c.ensureMaps()

	if current, ok := c.expectations[key]; ok && current != expected {
		panicViolation(
			KindCardinality,
			"count expectation was configured twice with different ranges",
			skip,
			[]Field{
				F("key", key),
				F("existing_min", current.Min),
				F("existing_max", current.Max),
				F("new_min", expected.Min),
				F("new_max", expected.Max),
			},
		)
	}

	c.expectations[key] = expected

	if count := c.counts[key]; count > expected.Max {
		panicViolation(
			KindCardinality,
			"count already exceeds the configured maximum",
			skip,
			[]Field{F("key", key), F("count", count), F("max", expected.Max)},
		)
	}
}

// OnceSet enforces that each key is added at most once.
type OnceSet[K comparable] struct {
	seen map[K]struct{}
}

// Add inserts key and panics if it was already seen.
func (s *OnceSet[K]) Add(key K, msgAndArgs ...any) {
	if s.seen == nil {
		s.seen = make(map[K]struct{})
	}
	if _, ok := s.seen[key]; ok {
		panicViolation(
			KindCardinality,
			"value was already added",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}
	s.seen[key] = struct{}{}
}

// Seen reports whether key has already been added.
func (s *OnceSet[K]) Seen(key K) bool {
	if s == nil || s.seen == nil {
		return false
	}
	_, ok := s.seen[key]
	return ok
}

// WriteOnce stores a value that may only be set once per key.
type WriteOnce[K comparable, V any] struct {
	values  map[K]V
	written map[K]struct{}
}

// Set stores value for key and panics on the second write.
func (w *WriteOnce[K, V]) Set(key K, value V, msgAndArgs ...any) {
	if w.values == nil {
		w.values = make(map[K]V)
		w.written = make(map[K]struct{})
	}
	if _, ok := w.written[key]; ok {
		panicViolation(
			KindCardinality,
			"key was already written",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}
	w.values[key] = value
	w.written[key] = struct{}{}
}

// Get returns the stored value for key.
func (w *WriteOnce[K, V]) Get(key K) (V, bool) {
	var zero V
	if w == nil || w.written == nil {
		return zero, false
	}
	value, ok := w.values[key]
	if !ok {
		return zero, false
	}
	return value, true
}

// Bindings enforces stable and optionally one-to-one bindings between keys and values.
type Bindings[K comparable, V comparable] struct {
	forward map[K]V
	reverse map[V]K
}

// BindSame allows repeated binds for the same key only when the value is identical.
func (b *Bindings[K, V]) BindSame(key K, value V, msgAndArgs ...any) {
	b.ensureMaps()

	if current, ok := b.forward[key]; ok {
		if current == value {
			return
		}
		panicViolation(
			KindBinding,
			"key was rebound to a different value",
			2,
			[]Field{F("key", key), F("current", current), F("new", value)},
			msgAndArgs...,
		)
	}

	b.forward[key] = value
}

// OneToOne enforces a stable bijection between keys and values.
func (b *Bindings[K, V]) OneToOne(key K, value V, msgAndArgs ...any) {
	b.ensureMaps()

	if current, ok := b.forward[key]; ok && current != value {
		panicViolation(
			KindBinding,
			"key was rebound to a different value",
			2,
			[]Field{F("key", key), F("current", current), F("new", value)},
			msgAndArgs...,
		)
	}
	if currentKey, ok := b.reverse[value]; ok && currentKey != key {
		panicViolation(
			KindBinding,
			"value was already bound to a different key",
			2,
			[]Field{F("value", value), F("current_key", currentKey), F("new_key", key)},
			msgAndArgs...,
		)
	}

	b.forward[key] = value
	b.reverse[value] = key
}

// Lookup returns the bound value for key.
func (b *Bindings[K, V]) Lookup(key K) (V, bool) {
	var zero V
	if b == nil || b.forward == nil {
		return zero, false
	}
	value, ok := b.forward[key]
	if !ok {
		return zero, false
	}
	return value, true
}

func (b *Bindings[K, V]) ensureMaps() {
	if b.forward == nil {
		b.forward = make(map[K]V)
	}
	if b.reverse == nil {
		b.reverse = make(map[V]K)
	}
}

// Claims enforces balanced claim/release pairs.
type Claims[K comparable] struct {
	active map[K]struct{}
}

// Claim marks key as active and panics on duplicate claims.
func (c *Claims[K]) Claim(key K, msgAndArgs ...any) {
	if c.active == nil {
		c.active = make(map[K]struct{})
	}
	if _, ok := c.active[key]; ok {
		panicViolation(
			KindClaim,
			"value is already claimed",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}
	c.active[key] = struct{}{}
}

// Release clears a claim and panics if it was never claimed.
func (c *Claims[K]) Release(key K, msgAndArgs ...any) {
	if c == nil || c.active == nil {
		panicViolation(
			KindClaim,
			"value was never claimed",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}
	if _, ok := c.active[key]; !ok {
		panicViolation(
			KindClaim,
			"value was never claimed",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}
	delete(c.active, key)
}

// Check panics when any claim is still active.
func (c *Claims[K]) Check() {
	if c == nil {
		return
	}
	for key := range c.active {
		panicViolation(
			KindClaim,
			"scope ended with an unreleased claim",
			2,
			[]Field{F("key", key)},
		)
	}
}

type coverageState uint8

const (
	coverageRegistered coverageState = iota
	coverageConsumed
	coverageSkipped
)

type coverageEntry struct {
	state  coverageState
	reason string
}

// Coverage ensures each registered key is either consumed exactly once or skipped explicitly.
type Coverage[K comparable] struct {
	entries map[K]coverageEntry
}

// Register adds keys that must later be consumed or skipped.
func (c *Coverage[K]) Register(keys ...K) {
	if c.entries == nil {
		c.entries = make(map[K]coverageEntry)
	}
	for _, key := range keys {
		if _, ok := c.entries[key]; ok {
			panicViolation(
				KindCoverage,
				"value was registered twice",
				2,
				[]Field{F("key", key)},
			)
		}
		c.entries[key] = coverageEntry{state: coverageRegistered}
	}
}

// Consume marks key as processed exactly once.
func (c *Coverage[K]) Consume(key K, msgAndArgs ...any) {
	entry, ok := c.lookupEntry(key)
	if !ok {
		panicViolation(
			KindCoverage,
			"value was never registered",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}

	switch entry.state {
	case coverageRegistered:
		c.entries[key] = coverageEntry{state: coverageConsumed}
	case coverageConsumed:
		panicViolation(
			KindCoverage,
			"value was consumed twice",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	case coverageSkipped:
		panicViolation(
			KindCoverage,
			"value was already skipped",
			2,
			[]Field{F("key", key), F("reason", entry.reason)},
			msgAndArgs...,
		)
	}
}

// Skip marks key as intentionally not consumed.
func (c *Coverage[K]) Skip(key K, reason string, msgAndArgs ...any) {
	entry, ok := c.lookupEntry(key)
	if !ok {
		panicViolation(
			KindCoverage,
			"value was never registered",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	}

	switch entry.state {
	case coverageRegistered:
		c.entries[key] = coverageEntry{state: coverageSkipped, reason: reason}
	case coverageConsumed:
		panicViolation(
			KindCoverage,
			"value was already consumed",
			2,
			[]Field{F("key", key)},
			msgAndArgs...,
		)
	case coverageSkipped:
		panicViolation(
			KindCoverage,
			"value was already skipped",
			2,
			[]Field{F("key", key), F("reason", entry.reason)},
			msgAndArgs...,
		)
	}
}

// Check panics when any registered key was neither consumed nor skipped.
func (c *Coverage[K]) Check() {
	if c == nil {
		return
	}
	for key, entry := range c.entries {
		if entry.state != coverageRegistered {
			continue
		}
		panicViolation(
			KindCoverage,
			"registered value was neither consumed nor skipped",
			2,
			[]Field{F("key", key)},
		)
	}
}

func (c *Coverage[K]) lookupEntry(key K) (coverageEntry, bool) {
	if c == nil || c.entries == nil {
		return coverageEntry{}, false
	}
	entry, ok := c.entries[key]
	return entry, ok
}

// FreezeGuard panics on mutation attempts after Freeze has been called.
type FreezeGuard struct {
	frozen bool
}

// Freeze marks the guarded scope immutable.
func (f *FreezeGuard) Freeze() {
	f.frozen = true
}

// Mutate checks that the scope is still mutable.
func (f *FreezeGuard) Mutate(action string, msgAndArgs ...any) {
	if !f.frozen {
		return
	}
	panicViolation(
		KindFrozen,
		"mutation attempted after freeze",
		2,
		[]Field{F("action", action)},
		msgAndArgs...,
	)
}

// Frozen reports whether Freeze has already been called.
func (f *FreezeGuard) Frozen() bool {
	if f == nil {
		return false
	}
	return f.frozen
}
