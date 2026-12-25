package configtally

import (
	"bytes"
	"errors"
	"io"
)

// MaxPolicyBytes is the input size limit for a version-1 JSON policy.
const MaxPolicyBytes = 128 << 10

// Validate checks RFC 6901 rule syntax and resource limits before any snapshot
// is read. It does not access files, services or environment variables.
func (o Options) Validate() error {
	if len(o.Allow) > maxRules || len(o.Ignore) > maxRules-len(o.Allow) {
		return errors.New("rule count exceeds 256")
	}
	total := 0
	for _, group := range [][]string{o.Allow, o.Ignore} {
		for _, rule := range group {
			if len(rule) > maxPointerBytes || !validPointer(rule) {
				return errors.New("invalid or overlong JSON Pointer rule")
			}
			total += len(rule)
			if total > maxRuleBytes {
				return errors.New("rule byte budget exceeded")
			}
		}
	}
	return nil
}

// MergeOptions combines two validated rule sets into new slices.
// Ignores continue to take precedence over allows. It does not mutate the
// supplied options. Combined rule limits also apply to duplicate rules.
func MergeOptions(a, b Options) (Options, error) {
	if err := a.Validate(); err != nil {
		return Options{}, err
	}
	if err := b.Validate(); err != nil {
		return Options{}, err
	}
	result := Options{
		Ignore: append(append([]string{}, a.Ignore...), b.Ignore...),
		Allow:  append(append([]string{}, a.Allow...), b.Allow...),
	}
	if err := result.Validate(); err != nil {
		return Options{}, err
	}
	return result, nil
}

// ReadPolicy reads one local version-1 JSON rule document from a caller-supplied
// reader. The root object must contain version: 1, and can contain optional
// allow and ignore arrays of JSON Pointer strings. Unknown and duplicate keys,
// invalid UTF-8, non-string rules, and excessive inputs are rejected.
// Errors never include policy keys or values.
func ReadPolicy(reader io.Reader) (Options, error) {
	if reader == nil {
		return Options{}, errors.New("policy reader is nil")
	}
	b, err := io.ReadAll(io.LimitReader(reader, MaxPolicyBytes+1))
	if err != nil {
		return Options{}, errors.New("policy read failed")
	}
	if len(b) > MaxPolicyBytes {
		return Options{}, errors.New("policy exceeds 128 KiB limit")
	}
	v, err := decode(bytes.NewReader(b))
	if err != nil {
		return Options{}, errors.New("invalid policy JSON")
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return Options{}, errors.New("policy must be a JSON object")
	}
	if obj["version"] != number("1e0") {
		return Options{}, errors.New("policy version must be 1")
	}
	var out Options
	for key, value := range obj {
		switch key {
		case "version":
			continue
		case "allow", "ignore":
			arr, ok := value.([]any)
			if !ok {
				return Options{}, errors.New("policy rule group must be an array")
			}
			if len(arr) > maxRules {
				return Options{}, errors.New("rule count exceeds 256")
			}
			rules := make([]string, 0, len(arr))
			for _, entry := range arr {
				s, ok := entry.(string)
				if !ok {
					return Options{}, errors.New("policy rule must be a string")
				}
				rules = append(rules, s)
			}
			if key == "allow" {
				out.Allow = rules
			} else {
				out.Ignore = rules
			}
		default:
			return Options{}, errors.New("unknown policy field")
		}
	}
	if err := out.Validate(); err != nil {
		return Options{}, err
	}
	return out, nil
}
