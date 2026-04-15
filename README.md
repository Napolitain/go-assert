# go-assert

Panic-based assertions, runtime guards, and semantic trace contracts for Go.

## Highlights

- Assertions: `True`, `Equal`, `NotEmpty`
- Stateful guards: `OnceSet`, `WriteOnce`, `Counter`, `Bindings`, `Claims`, `Coverage`, `FreezeGuard`
- Flow validation: `Flow`, `Trace`
- Semantic trace contracts: `TraceSpec`, `Contract`, `Count`, `Sequence`, `BeforeAll`, `PhaseOrder`, `Consecutive`

## Example

```go
spec := assert.NewTraceSpec(
	assert.ForEach("generate",
		assert.All(
			assert.Sequence("generate", "setParameter", "encapsulate"),
			assert.Count("replicate").Eq(assert.Const(3)),
			assert.Count("connect").Eq(assert.EventCount("replicate")),
			assert.BeforeAll("encapsulate", "replicate"),
			assert.BeforeAll("replicate", "connect"),
			assert.PhaseOrder("generate", "setParameter", "encapsulate", "replicate", "connect"),
			assert.Consecutive("replicate"),
			assert.Consecutive("connect"),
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
run.Check()
```
