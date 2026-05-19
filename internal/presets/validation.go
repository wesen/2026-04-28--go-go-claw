package presets

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func (p Preset) Defaults() map[string]any {
	out := make(map[string]any, len(p.Parameters))
	for _, spec := range p.Parameters {
		if spec.Default != nil {
			out[spec.Name] = spec.Default
		}
	}
	return out
}

func (p Preset) ValidateParameters(raw map[string]any) (map[string]any, error) {
	normalized, fields := p.NormalizeParameters(raw)
	if len(fields) > 0 {
		return normalized, &ParameterValidationError{PresetID: p.ID, Fields: fields}
	}
	return normalized, nil
}

func (p Preset) NormalizeParameters(raw map[string]any) (map[string]any, []FieldError) {
	if raw == nil {
		raw = map[string]any{}
	}
	normalized := p.Defaults()
	var fields []FieldError

	known := make(map[string]ParameterSpec, len(p.Parameters))
	for _, spec := range p.Parameters {
		known[spec.Name] = spec
	}
	for key := range raw {
		if _, ok := known[key]; !ok {
			fields = append(fields, fieldError(key, "unknown", fmt.Sprintf("unknown parameter %q", key)))
		}
	}

	for _, spec := range p.Parameters {
		value, hasValue := raw[spec.Name]
		if !hasValue {
			value = spec.Default
		}
		next, errs := normalizeParameter(spec, value)
		if len(errs) > 0 {
			fields = append(fields, errs...)
			continue
		}
		if next != nil {
			normalized[spec.Name] = next
		} else {
			delete(normalized, spec.Name)
		}
	}

	return normalized, fields
}

func normalizeParameter(spec ParameterSpec, value any) (any, []FieldError) {
	if value == nil || (isStringType(spec.Type) && strings.TrimSpace(fmt.Sprint(value)) == "") {
		if spec.Required {
			return nil, []FieldError{fieldError(spec.Name, "required", fmt.Sprintf("%s is required", spec.LabelOrName()))}
		}
		return nil, nil
	}

	switch spec.Type {
	case ParameterTypeString, ParameterTypeTextarea, ParameterTypeDate:
		str, ok := value.(string)
		if !ok {
			return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("%s must be a string", spec.LabelOrName()))}
		}
		str = strings.TrimSpace(str)
		if spec.Type == ParameterTypeDate {
			if _, err := time.Parse("2006-01-02", str); err != nil {
				return nil, []FieldError{fieldError(spec.Name, "date", fmt.Sprintf("%s must be a date in YYYY-MM-DD format", spec.LabelOrName()))}
			}
		}
		if spec.Pattern != "" {
			re, err := regexp.Compile(spec.Pattern)
			if err != nil || !re.MatchString(str) {
				return nil, []FieldError{fieldError(spec.Name, "pattern", fmt.Sprintf("%s has an invalid format", spec.LabelOrName()))}
			}
		}
		return str, nil

	case ParameterTypeNumber:
		num, ok := asFloat(value)
		if !ok {
			return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("%s must be a number", spec.LabelOrName()))}
		}
		if spec.Min != nil && num < *spec.Min {
			return nil, []FieldError{fieldError(spec.Name, "min", fmt.Sprintf("%s must be >= %s", spec.LabelOrName(), formatFloat(*spec.Min)))}
		}
		if spec.Max != nil && num > *spec.Max {
			return nil, []FieldError{fieldError(spec.Name, "max", fmt.Sprintf("%s must be <= %s", spec.LabelOrName(), formatFloat(*spec.Max)))}
		}
		if math.Trunc(num) == num {
			return int64(num), nil
		}
		return num, nil

	case ParameterTypeBoolean:
		b, ok := value.(bool)
		if !ok {
			return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("%s must be true or false", spec.LabelOrName()))}
		}
		return b, nil

	case ParameterTypeSelect:
		str, ok := value.(string)
		if !ok {
			return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("%s must be a string option", spec.LabelOrName()))}
		}
		str = strings.TrimSpace(str)
		if !spec.hasOption(str) {
			return nil, []FieldError{fieldError(spec.Name, "option", fmt.Sprintf("%s has an unsupported option", spec.LabelOrName()))}
		}
		return str, nil

	case ParameterTypeMultiSelect:
		vals, ok := asStringSlice(value)
		if !ok {
			return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("%s must be a list of string options", spec.LabelOrName()))}
		}
		for _, val := range vals {
			if !spec.hasOption(val) {
				return nil, []FieldError{fieldError(spec.Name, "option", fmt.Sprintf("%s includes unsupported option %q", spec.LabelOrName(), val))}
			}
		}
		return vals, nil

	default:
		return nil, []FieldError{fieldError(spec.Name, "type", fmt.Sprintf("unsupported parameter type %q", spec.Type))}
	}
}

func (p ParameterSpec) LabelOrName() string {
	if strings.TrimSpace(p.Label) != "" {
		return p.Label
	}
	return p.Name
}

func (p ParameterSpec) hasOption(value string) bool {
	if len(p.Options) == 0 {
		return false
	}
	for _, option := range p.Options {
		if option.Value == value {
			return true
		}
	}
	return false
}

func fieldError(field, code, message string) FieldError {
	return FieldError{Field: field, Code: code, Message: message}
}

func isStringType(t ParameterType) bool {
	return t == ParameterTypeString || t == ParameterTypeTextarea || t == ParameterTypeDate
}

func asFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func asStringSlice(value any) ([]string, bool) {
	switch v := value.(type) {
	case []string:
		return append([]string(nil), v...), true
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			str, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, str)
		}
		return out, true
	default:
		return nil, false
	}
}

func formatFloat(v float64) string {
	if math.Trunc(v) == v {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
