// Package merge comment
package merge

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
)

var (
	jsonUnmarshallerType = reflect.TypeFor[json.Unmarshaler]()
	jsonNumberType       = reflect.TypeFor[json.Number]()
	timeType             = reflect.TypeFor[time.Time]()
)

type MergeOption uint8

const (
	ErrorOnUnknownField MergeOption = 1
	SkipZeroValues      MergeOption = 2
)

func Merge[T any](dst *T, src map[string]any, options ...MergeOption) error {
	dstType := reflect.ValueOf(dst)
	var mergedOptions MergeOption
	for _, option := range options {
		mergedOptions |= option
	}

	m := &mergeContext{
		dst:     dstType,
		src:     src,
		options: mergedOptions,
	}

	return m.merge()
}

type mergeContext struct {
	dst     reflect.Value
	src     map[string]any
	options MergeOption
	fields  map[string]reflect.Value
}

func (m *mergeContext) buildFieldMap(dst reflect.Value) error {
	switch dst.Kind() {
	case reflect.Pointer:
		// Most likely this will be a pointer first, so we go down a level in order
		// to work with the actual underlying type. Which _should_ be a struct in
		// this case.
		return m.buildFieldMap(dst.Elem())
	case reflect.Struct:
		return m.mapStruct(dst)
	default:
		return errors.Errorf(
			"cannot build field map for destination of type: %s",
			dst.Type(),
		)
	}
}

func (m *mergeContext) mapStruct(dst reflect.Value) error {
	numField := dst.NumField()
	for i := range numField {
		field := dst.Field(i)
		structField := dst.Type().Field(i)

		// If the field is a nested/embedded struct then recursively add those
		// fields to the map
		if structField.Anonymous && structField.Type.Kind() == reflect.Struct {
			if err := m.mapStruct(field); err != nil {
				return err
			}
			continue
		}

		name := strings.ToLower(structField.Name)
		if _, ok := m.fields[name]; ok {
			return errors.Errorf(
				"duplicate field in destination struct: %s",
				structField.Name,
			)
		}

		m.fields[name] = field
	}
	return nil
}

func (m *mergeContext) merge() error {
	if m.dst.IsNil() {
		return errors.New("cannot merge into a nil destination")
	}

	// Before we do anything we need to build our field map so we have something
	// to work with.
	m.fields = make(map[string]reflect.Value)
	if err := m.buildFieldMap(m.dst); err != nil {
		return err
	}

	for key, value := range m.src {
		keyFold := strings.ToLower(key)
		dstField, ok := m.fields[keyFold]
		if !ok && m.options&ErrorOnUnknownField > 0 {
			return errors.Errorf("cannot assign field '%s' to destination", key)
		}

		srcValue := reflect.ValueOf(value)

		// A nil source value means the caller sent an explicit JSON null for this
		// field. We have to deal with it before the zero value check below because
		// IsZero panics on an invalid value. When we are skipping zero values a null
		// is just another zero so we leave the destination alone. Otherwise we mirror
		// how encoding/json behaves. A null clears a nullable destination (a pointer,
		// map, slice, or interface) by setting it back to nil, but it has no effect on
		// a non-nullable destination like an int or a string. This is what lets a
		// client actually unset a nullable field such as a bank account mask, while
		// still making it impossible to accidentally wipe a field that cannot be null.
		if srcValue.Kind() == reflect.Invalid {
			if m.options&SkipZeroValues == 0 && ok {
				switch dstField.Kind() {
				case reflect.Pointer,
					reflect.Map,
					reflect.Slice,
					reflect.Interface:
					dstField.Set(reflect.Zero(dstField.Type()))
				}
			}
			continue
		}

		if m.options&SkipZeroValues > 0 && srcValue.IsZero() {
			continue
		}

		if err := m.assign(key, dstField, srcValue); err != nil {
			return err
		}
	}

	return nil
}

// assign converts srcValue into the type of dstField and sets it. Slices call
// back into this for each element so they get the same conversions.
func (m *mergeContext) assign(
	key string,
	dstField, srcValue reflect.Value,
) error {
	switch {
	case dstField.Type().Implements(jsonUnmarshallerType) && srcValue.Kind() == reflect.String:
		// Create a new instance of the type of the pointer for the destination
		// field. For example if the dstField is `*RuleSet` then this will create
		// a new `RuleSet` instance and call UnmarshalJSON on it.
		value := reflect.New(dstField.Type().Elem())
		u := value.Interface().(json.Unmarshaler)
		if err := u.UnmarshalJSON([]byte(srcValue.String())); err != nil {
			return errors.WithStack(err)
		}
		// If that all works out then we can assign the resulting value to the
		// destination field even if it is nil.
		dstField.Set(value)
	case isInteger(dstField.Type()) && srcValue.Type() == jsonNumberType:
		// If the destination is an integer field and the source is a json number
		// then we can work with the destination field directly like this. This
		// way we can be better about how we parse and handle numbers.
		jsonNumber := srcValue.Interface().(json.Number)
		value, err := jsonNumber.Int64()
		if err != nil {
			return errors.WithStack(err)
		}

		// If the destination is a pointer then we need to set the inner value
		// instead of the value of the pointer.
		if dstField.Kind() == reflect.Pointer {
			newValue := reflect.New(reflect.TypeFor[int64]())
			newValue.Elem().Set(reflect.ValueOf(value))
			dstField.Set(newValue)
		} else {
			// Otherwise just set the value directly.
			dstField.SetInt(value)
		}
	case isUnsignedInteger(dstField.Type()) && srcValue.Type() == jsonNumberType:
		// Same idea as the signed integer case above, but the json.Number Int64
		// helper tops out at the max int64 so it cannot handle a value that fits
		// in a uint64 but not an int64. So when the destination is unsigned we
		// parse the raw text of the json number as a uint instead, that way the
		// whole uint64 range is actually usable.
		jsonNumber := srcValue.Interface().(json.Number)
		value, err := strconv.ParseUint(jsonNumber.String(), 10, 64)
		if err != nil {
			return errors.WithStack(err)
		}

		// If the destination is a pointer then we need to set the inner value
		// instead of the value of the pointer.
		if dstField.Kind() == reflect.Pointer {
			newValue := reflect.New(reflect.TypeFor[uint64]())
			newValue.Elem().Set(reflect.ValueOf(value))
			dstField.Set(newValue)
		} else {
			// Otherwise just set the value directly.
			dstField.SetUint(value)
		}
	case dstField.Kind() == reflect.String && srcValue.Kind() == reflect.String:
		// This is a weird very specific condition. But basically instead of using
		// Set() we can use SetString instead which does not perform the same type
		// checks. So if we are using a models.ID type for example, this will work
		// better for that.
		dstField.SetString(srcValue.String())
	case dstField.Type() == timeType && srcValue.Kind() == reflect.String:
		// If the destination is a timestamp and the source field is a string then
		// we should just parse the string!
		timestamp, err := time.Parse(time.RFC3339Nano, srcValue.String())
		if err != nil {
			return errors.WithStack(err)
		}
		dstField.Set(reflect.ValueOf(timestamp))
	case dstField.Kind() == reflect.Slice &&
		srcValue.Kind() == reflect.Slice &&
		!srcValue.Type().AssignableTo(dstField.Type()):
		// JSON arrays decode as []any, which can't be set directly on a typed slice
		// like []models.ID[T]. Build a new slice of the destination type and assign
		// each element individually so things like IDs and numbers are converted.
		slice := reflect.MakeSlice(
			dstField.Type(),
			srcValue.Len(),
			srcValue.Len(),
		)
		for i := range srcValue.Len() {
			item := srcValue.Index(i)
			if item.Kind() == reflect.Interface {
				item = item.Elem()
			}
			itemKey := key + "[" + strconv.Itoa(i) + "]"
			if !item.IsValid() {
				return errors.Errorf(
					"cannot assign field '%s', source is null",
					itemKey,
				)
			}
			if err := m.assign(itemKey, slice.Index(i), item); err != nil {
				return err
			}
		}
		dstField.Set(slice)
	case dstField.Kind() == srcValue.Kind():
		// If the destination and source are the exact same then we can just
		// assign the value directly.
		// TODO If they are both pointers but are of different types this will
		// fail.
		dstField.Set(srcValue)
	case dstField.Kind() == reflect.Pointer && srcValue.Kind() != reflect.Pointer:
		// If the destination is a pointer, but a pointer to the same type as the
		// source then we can create a new pointer value and assign.
		if dstField.Type().Elem().Kind() != srcValue.Kind() {
			// If the types do not match then we cannot handle them. The caller
			// would need to implement the UnmarshalJSON method in order to handle
			// custom type matching.
			return errors.Errorf(
				"cannot assign field '%s', source is %s and destination is %s",
				key,
				srcValue.Type(),
				dstField.Type(),
			)
		}

		switch {
		case dstField.Type().Elem().Kind() == reflect.String:
			// Special path for assigning string pointers, this way we can handle
			// custom types as well that just wrap string pointers.
			value := reflect.New(dstField.Type().Elem())
			// We already know from the check above that the base kind of each type
			// is the same. So it is safe to just set this as a string here.
			value.Elem().SetString(srcValue.String())
			dstField.Set(value)
		default:
			value := reflect.New(srcValue.Type())
			value.Elem().Set(srcValue)
			dstField.Set(value)
		}
	default:
		return errors.Errorf(
			"cannot assign field '%s', source is %s and destination is %s",
			key,
			srcValue.Type(),
			dstField.Type(),
		)
	}

	return nil
}

func isInteger(val reflect.Type) bool {
	switch val.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	case reflect.Pointer:
		return isInteger(val.Elem())
	default:
		return false
	}
}

func isUnsignedInteger(val reflect.Type) bool {
	switch val.Kind() {
	case reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64:
		return true
	case reflect.Pointer:
		return isUnsignedInteger(val.Elem())
	default:
		return false
	}
}
