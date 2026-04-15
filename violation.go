package assert

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// Kind classifies a contract failure.
type Kind string

const (
	KindAssertion   Kind = "assertion"
	KindCardinality Kind = "cardinality"
	KindBinding     Kind = "binding"
	KindClaim       Kind = "claim"
	KindCoverage    Kind = "coverage"
	KindFrozen      Kind = "frozen"
	KindFlow        Kind = "flow"
	KindTrace       Kind = "trace"
	KindTraceSpec   Kind = "trace-spec"
)

// Field stores structured context for a panic.
type Field struct {
	Name  string
	Value any
}

// F creates a structured panic field.
func F(name string, value any) Field {
	return Field{Name: name, Value: value}
}

// Location points to the call site that triggered the panic.
type Location struct {
	Function string
	File     string
	Line     int
}

// Violation is the typed panic payload used by the package.
type Violation struct {
	Kind     Kind
	Message  string
	Fields   []Field
	Location Location
}

func (v Violation) Error() string {
	var b strings.Builder

	if v.Kind != "" {
		b.WriteString(string(v.Kind))
	}
	if v.Message != "" {
		if b.Len() > 0 {
			b.WriteString(": ")
		}
		b.WriteString(v.Message)
	}
	if v.Location.File != "" {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, "@ %s:%d", v.Location.File, v.Location.Line)
		if v.Location.Function != "" {
			fmt.Fprintf(&b, " (%s)", shortFunction(v.Location.Function))
		}
	}
	if len(v.Fields) > 0 {
		b.WriteString(" [")
		for i, field := range v.Fields {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s=%#v", field.Name, field.Value)
		}
		b.WriteString("]")
	}

	return b.String()
}

func panicViolation(kind Kind, defaultMessage string, skip int, fields []Field, msgAndArgs ...any) {
	panic(Violation{
		Kind:     kind,
		Message:  formatMessage(defaultMessage, msgAndArgs...),
		Fields:   append([]Field(nil), fields...),
		Location: callerLocation(skip + 1),
	})
}

func formatMessage(defaultMessage string, msgAndArgs ...any) string {
	if len(msgAndArgs) == 0 {
		return defaultMessage
	}
	if format, ok := msgAndArgs[0].(string); ok {
		if len(msgAndArgs) == 1 {
			return format
		}
		return fmt.Sprintf(format, msgAndArgs[1:]...)
	}
	return fmt.Sprint(msgAndArgs...)
}

func callerLocation(skip int) Location {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return Location{}
	}

	name := ""
	if fn := runtime.FuncForPC(pc); fn != nil {
		name = fn.Name()
	}

	return Location{
		Function: name,
		File:     filepath.Base(file),
		Line:     line,
	}
}

func shortFunction(name string) string {
	slash := strings.LastIndex(name, "/")
	if slash >= 0 && slash+1 < len(name) {
		name = name[slash+1:]
	}
	return name
}
