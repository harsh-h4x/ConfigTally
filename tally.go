// Package configtally compares two supplied JSON configuration snapshots offline.
// It produces deterministic change metadata and never emits configuration values.
package configtally

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// MaxBytes is the maximum size of each JSON snapshot.
	MaxBytes          = 8 << 20
	maxDepth          = 128
	maxNodes          = 200000
	maxPointerBytes   = 4096
	maxTotalPathBytes = 16 << 20
	maxRules          = 256
	maxRuleBytes      = 64 << 10
)

// Options contains RFC 6901 JSON Pointers. Each rule matches its path and descendants.
// Ignore suppresses changes; Allow labels rather than suppresses them.
type Options struct {
	Ignore []string
	Allow  []string
}

// Change records the location, operation and value types, never raw values.
type Change struct {
	Path      string `json:"path"`
	Operation string `json:"operation"`
	Before    string `json:"before_type"`
	After     string `json:"after_type"`
	Allowed   bool   `json:"allowed"`
}

// Report contains deterministic, lexicographically ordered changes.
type Report struct {
	Changes   []Change `json:"changes"`
	Added     int      `json:"added"`
	Removed   int      `json:"removed"`
	Modified  int      `json:"modified"`
	Allowed   int      `json:"allowed"`
	Unallowed int      `json:"unallowed"`
}

// Summary returns just the count line, without paths or values. Use it for
// CI output where configuration key names should not be exposed.
func (r Report) Summary() string {
	return fmt.Sprintf("Added: %d  Removed: %d  Modified: %d  Allowed: %d  Unallowed: %d", r.Added, r.Removed, r.Modified, r.Allowed, r.Unallowed)
}

// Counts is a path-free, machine-readable summary of a comparison.
type Counts struct {
	Added     int `json:"added"`
	Removed   int `json:"removed"`
	Modified  int `json:"modified"`
	Allowed   int `json:"allowed"`
	Unallowed int `json:"unallowed"`
}

// Counts returns change totals without including any paths or values.
func (r Report) Counts() Counts {
	return Counts{r.Added, r.Removed, r.Modified, r.Allowed, r.Unallowed}
}

// HasUnexpectedChanges is true when the comparison contains unallowed drift.
func (r Report) HasUnexpectedChanges() bool { return r.Unallowed > 0 }

// Compare reads and compares exactly one JSON value from each reader.
// The reader is bounded; duplicate object keys, invalid UTF-8 and excess depth
// are rejected. The caller owns reader lifetimes.
func Compare(before, after io.Reader, opts Options) (Report, error) {
	r := Report{Changes: []Change{}}
	if before == nil || after == nil {
		return r, errors.New("snapshot reader is nil")
	}
	if err := opts.Validate(); err != nil {
		return r, err
	}
	a, err := decode(before)
	if err != nil {
		return r, fmt.Errorf("before snapshot: %w", err)
	}
	b, err := decode(after)
	if err != nil {
		return r, fmt.Errorf("after snapshot: %w", err)
	}
	walk("", a, true, b, true, opts, &r)
	sort.Slice(r.Changes, func(i, j int) bool { return r.Changes[i].Path < r.Changes[j].Path })
	return r, nil
}

func decode(r io.Reader) (any, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, errors.New("snapshot read failed")
	}
	if len(data) > MaxBytes {
		return nil, errors.New("snapshot exceeds 8 MiB limit")
	}
	if !utf8.Valid(data) {
		return nil, errors.New("snapshot contains invalid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	nodes, pathBytes := 0, 0
	v, err := tokenValue(d, 0, 0, &nodes, &pathBytes)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("snapshot must contain exactly one JSON value")
	}
	return v, nil
}

func tokenValue(d *json.Decoder, depth, pathLen int, nodes, pathBytes *int) (any, error) {
	(*nodes)++
	*pathBytes += pathLen
	if pathLen > maxPointerBytes || *pathBytes > maxTotalPathBytes {
		return nil, errors.New("snapshot JSON Pointer path budget exceeded")
	}
	if depth > maxDepth || *nodes > maxNodes {
		return nil, errors.New("snapshot structural limit exceeded")
	}
	t, err := d.Token()
	if err != nil {
		return nil, errors.New("invalid JSON snapshot")
	}
	switch t {
	case json.Delim('{'):
		obj := make(map[string]any)
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, errors.New("invalid JSON object")
			}
			key, ok := k.(string)
			if !ok {
				return nil, errors.New("invalid JSON object key")
			}
			if _, exists := obj[key]; exists {
				return nil, errors.New("duplicate JSON object key")
			}
			encodedLen := len(key) + strings.Count(key, "~") + strings.Count(key, "/")
			v, err := tokenValue(d, depth+1, pathLen+1+encodedLen, nodes, pathBytes)
			if err != nil {
				return nil, err
			}
			obj[key] = v
		}
		if end, err := d.Token(); err != nil || end != json.Delim('}') {
			return nil, errors.New("invalid JSON object")
		}
		return obj, nil
	case json.Delim('['):
		arr := make([]any, 0)
		for d.More() {
			v, err := tokenValue(d, depth+1, pathLen+1+len(strconv.Itoa(len(arr))), nodes, pathBytes)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		if end, err := d.Token(); err != nil || end != json.Delim(']') {
			return nil, errors.New("invalid JSON array")
		}
		return arr, nil
	default:
		switch v := t.(type) {
		case json.Number:
			// Store a normalized decimal representation, without float rounding.
			n, ok := normalizeNumber(v.String())
			if !ok {
				return nil, errors.New("JSON number exponent exceeds supported range")
			}
			return number(n), nil
		case string, bool, nil:
			return v, nil
		default:
			return nil, errors.New("invalid JSON value")
		}
	}
}

type number string

func normalizeNumber(s string) (string, bool) {
	// JSON syntax was checked by Decoder. Canonical form is sign, significant
	// digits and base-10 power, kept as text without expanding large exponents.
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}
	power := int64(0)
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		p, err := strconv.ParseInt(s[i+1:], 10, 64)
		if err != nil || p > 1000000 || p < -1000000 {
			return "", false
		}
		power = p
		s = s[:i]
	}
	if i := strings.IndexByte(s, '.'); i >= 0 {
		power -= int64(len(s) - i - 1)
		s = s[:i] + s[i+1:]
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0", true
	}
	trimmed := strings.TrimRight(s, "0")
	power += int64(len(s) - len(trimmed))
	return sign + trimmed + "e" + strconv.FormatInt(power, 10), true
}

func validPointer(p string) bool {
	if p == "" {
		return true
	}
	if p[0] != '/' || !utf8.ValidString(p) {
		return false
	}
	for i := 0; i < len(p); i++ {
		if p[i] == '~' {
			if i+1 >= len(p) || (p[i+1] != '0' && p[i+1] != '1') {
				return false
			}
			i++
		}
	}
	return true
}

func pointer(parent, key string) string {
	key = strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
	return parent + "/" + key
}
func matches(path string, rules []string) bool {
	for _, rule := range rules {
		if path == rule || rule == "" || (len(path) > len(rule) && path[len(rule)] == '/' && strings.HasPrefix(path, rule)) {
			return true
		}
	}
	return false
}
func typeOf(v any, exists bool) string {
	if !exists {
		return "missing"
	}
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case number:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}
func walk(path string, a any, hasA bool, b any, hasB bool, opts Options, r *Report) {
	if matches(path, opts.Ignore) {
		return
	}
	ta, tb := typeOf(a, hasA), typeOf(b, hasB)
	if !hasA || !hasB || ta != tb {
		addChange(r, path, ta, tb, opts)
		return
	}
	switch v := a.(type) {
	case map[string]any:
		w := b.(map[string]any)
		for key, av := range v {
			bv, ok := w[key]
			walk(pointer(path, key), av, true, bv, ok, opts, r)
		}
		for key, bv := range w {
			if _, ok := v[key]; !ok {
				walk(pointer(path, key), nil, false, bv, true, opts, r)
			}
		}
	case []any:
		w := b.([]any)
		n := len(v)
		if len(w) > n {
			n = len(w)
		}
		for i := 0; i < n; i++ {
			var av, bv any
			ia, ib := i < len(v), i < len(w)
			if ia {
				av = v[i]
			}
			if ib {
				bv = w[i]
			}
			walk(pointer(path, strconv.Itoa(i)), av, ia, bv, ib, opts, r)
		}
	case string, number, bool, nil:
		if a != b {
			addChange(r, path, ta, tb, opts)
		}
	}
}
func addChange(r *Report, path, ta, tb string, opts Options) {
	op := "modified"
	switch {
	case ta == "missing":
		op = "added"
		r.Added++
	case tb == "missing":
		op = "removed"
		r.Removed++
	default:
		r.Modified++
	}
	allowed := matches(path, opts.Allow)
	if allowed {
		r.Allowed++
	} else {
		r.Unallowed++
	}
	r.Changes = append(r.Changes, Change{path, op, ta, tb, allowed})
}
