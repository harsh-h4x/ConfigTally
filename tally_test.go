package configtally

import (
	"encoding/json"
	"strings"
	"testing"
)

func cmp(t *testing.T, a, b string, o Options) Report {
	t.Helper()
	r, err := Compare(strings.NewReader(a), strings.NewReader(b), o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestDeterministicPrivacy(t *testing.T) {
	a := `{"z":"SECRET_BEFORE","nodes":[1,2],"a":{"x":true},"removed":null}`
	b := `{"z":"SECRET_AFTER","nodes":[1,3,4],"a":{"x":false},"add":{}}`
	r := cmp(t, a, b, Options{})
	if r.Added != 2 || r.Removed != 1 || r.Modified != 3 || r.Unallowed != 6 {
		t.Fatalf("%+v", r)
	}
	if r.Changes[0].Path != "/a/x" || r.Changes[len(r.Changes)-1].Path != "/z" {
		t.Fatalf("%+v", r)
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "SECRET") {
		t.Fatal("value leaked")
	}
	for i := 0; i < 20; i++ {
		next, _ := json.Marshal(cmp(t, a, b, Options{}))
		if string(next) != string(raw) {
			t.Fatal("nondeterministic")
		}
	}
}
func TestRules(t *testing.T) {
	r := cmp(t, `{"a":{"b":1},"ab":1,"x/y":{"~":0},"drop":1}`, `{"a":{"b":2},"ab":2,"x/y":{"~":1},"drop":2}`, Options{Ignore: []string{"/drop"}, Allow: []string{"/a", "/x~1y/~0"}})
	if r.Allowed != 2 || r.Unallowed != 1 || len(r.Changes) != 3 {
		t.Fatalf("%+v", r)
	}
	if r.Changes[1].Path != "/ab" || r.Changes[1].Allowed {
		t.Fatalf("%+v", r)
	}
	if r := cmp(t, `{"a":1}`, `{"a":2}`, Options{Ignore: []string{""}}); len(r.Changes) != 0 {
		t.Fatal("root ignore failed")
	}
}
func TestNumerics(t *testing.T) {
	if r := cmp(t, `[1,0.0100,-0,9007199254740993,100e2]`, `[1.0,1e-2,0.0,9007199254740993,10000]`, Options{}); r.Unallowed != 0 {
		t.Fatalf("%+v", r)
	}
	if r := cmp(t, `9007199254740992`, `9007199254740993`, Options{}); r.Unallowed != 1 {
		t.Fatal("precision lost")
	}
}
func TestRejectsMalformed(t *testing.T) {
	for _, bad := range []string{`{"x":1,"x":2}`, `{"a":[}`, `true false`, `1e1000001`, strings.Repeat("[", 130) + strings.Repeat("]", 130), "\xff"} {
		if _, err := Compare(strings.NewReader(bad), strings.NewReader("null"), Options{}); err == nil {
			t.Fatal("accepted invalid", bad)
		}
	}
	for _, rule := range []string{"bad", "/~9", "/~"} {
		if _, err := Compare(strings.NewReader("null"), strings.NewReader("null"), Options{Allow: []string{rule}}); err == nil {
			t.Fatal("bad rule accepted")
		}
	}
	if _, err := Compare(strings.NewReader(strings.Repeat(" ", MaxBytes+1)), strings.NewReader("null"), Options{}); err == nil {
		t.Fatal("oversize accepted")
	}
}
func TestRootAndTypes(t *testing.T) {
	r := cmp(t, `{"a":1}`, `["a"]`, Options{Allow: []string{""}})
	if len(r.Changes) != 1 || r.Changes[0].Path != "" || r.Changes[0].Before != "object" || r.Changes[0].After != "array" || r.Unallowed != 0 {
		t.Fatalf("%+v", r)
	}
	r = cmp(t, `{"missing":null}`, `{}`, Options{})
	if r.Removed != 1 || r.Changes[0].Before != "null" || r.Changes[0].After != "missing" {
		t.Fatalf("%+v", r)
	}
}
func FuzzCompare(f *testing.F) {
	f.Add(`{"a":1}`, `{"a":2}`)
	f.Add(`[true,null]`, `[]`)
	f.Fuzz(func(t *testing.T, a, b string) {
		if len(a) > 4096 || len(b) > 4096 {
			return
		}
		r, e := Compare(strings.NewReader(a), strings.NewReader(b), Options{})
		if e == nil && r.Unallowed != len(r.Changes) {
			t.Fatal("count mismatch")
		}
	})
}

func TestSummary(t *testing.T) {
	r := cmp(t, `{"privateKeyName":1}`, `{"privateKeyName":2,"newKey":0}`, Options{Allow: []string{"/newKey"}})
	want := "Added: 1  Removed: 0  Modified: 1  Allowed: 1  Unallowed: 1"
	if got := r.Summary(); got != want {
		t.Fatalf("summary=%q want=%q", got, want)
	}
}
