package configspec

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type Field struct {
	Name        string
	Type        string
	Required    bool
	Default     any
	Description string
	Short       string
	Completer   string
}

func parseDefaultValue(def string, t reflect.Type) any {
	switch t.Kind() {
	case reflect.String:
		return def
	case reflect.Bool:
		return def == "true"
	case reflect.Int:
		val, err := strconv.Atoi(def)
		if err == nil {
			return val
		}
	}
	return nil
}

func FromStruct(v any) []Field {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var fields []Field
	for i := range t.NumField() {
		field := t.Field(i)
		tag := field.Tag.Get("configspec")
		if tag == "" || tag == "-" {
			continue
		}

		spec := Field{
			Name:     field.Name,
			Type:     field.Type.Name(),
			Required: false,
		}

		parts := strings.Split(tag, ",")
		if len(parts[0]) > 0 {
			spec.Name = parts[0]
		}
		if len(parts) == 1 {
			continue
		}
		for _, part := range parts[1:] {
			part := strings.TrimSpace(part)
			switch {
			case part == "required":
				spec.Required = true
			case strings.HasPrefix(part, "desc="):
				spec.Description = strings.TrimPrefix(part, "desc=")
			case strings.HasPrefix(part, "default="):
				def := strings.TrimPrefix(part, "default=")
				spec.Default = parseDefaultValue(def, field.Type)
			case strings.HasPrefix(part, "short="):
				short := strings.TrimPrefix(part, "short=")
				spec.Short = short
			case strings.HasPrefix(part, "complete="):
				spec.Completer = strings.TrimPrefix(part, "complete=")
			}
		}
		fields = append(fields, spec)
	}
	return fields
}

func Apply(target any, config map[string]any) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("target must be a non-nil pointer to a struct")
	}
	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to a struct")
	}

	t := v.Type()
	for i := range t.NumField() {
		field := t.Field(i)
		valueField := v.Field(i)

		if !valueField.CanSet() {
			continue // skip unexported fields
		}

		tag := field.Tag.Get("configspec")
		if tag == "-" {
			continue
		}

		parts := strings.Split(tag, ",")
		if len(parts) == 0 || parts[0] == "" {
			continue
		}
		configKey := strings.TrimSpace(parts[0])

		raw, ok := config[configKey]
		if !ok {
			continue
		}

		val := reflect.ValueOf(raw)
		if val.Type().ConvertibleTo(field.Type) {
			valueField.Set(val.Convert(field.Type))
		} else {
			return fmt.Errorf("cannot convert config value for key %s to field %s", configKey, field.Name)
		}
	}
	return nil
}
