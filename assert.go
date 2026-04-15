package assert

import "reflect"

// True panics when value is false.
func True(value bool, msgAndArgs ...any) {
	if value {
		return
	}
	panicViolation(KindAssertion, "expected condition to be true", 2, nil, msgAndArgs...)
}

// Equal panics when expected and actual are not deeply equal.
func Equal(expected, actual any, msgAndArgs ...any) {
	if reflect.DeepEqual(expected, actual) {
		return
	}
	panicViolation(
		KindAssertion,
		"values are not equal",
		2,
		[]Field{F("expected", expected), F("actual", actual)},
		msgAndArgs...,
	)
}

// NotEmpty panics when value is empty according to Go zero/length semantics.
func NotEmpty(value any, msgAndArgs ...any) {
	if !isEmpty(value) {
		return
	}
	panicViolation(
		KindAssertion,
		"value must not be empty",
		2,
		[]Field{F("value", value)},
		msgAndArgs...,
	)
}

func isEmpty(value any) bool {
	if value == nil {
		return true
	}
	return isEmptyValue(reflect.ValueOf(value))
}

func isEmptyValue(value reflect.Value) bool {
	if !value.IsValid() {
		return true
	}

	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return true
		}
		return isEmptyValue(value.Elem())
	case reflect.Ptr, reflect.Func:
		return value.IsNil()
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return value.Float() == 0
	case reflect.Complex64, reflect.Complex128:
		return value.Complex() == 0
	default:
		return value.IsZero()
	}
}
