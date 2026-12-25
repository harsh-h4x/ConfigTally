package configtally

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestReadPolicy(t *testing.T) {
	p, err := ReadPolicy(strings.NewReader(`{"version":1,"allow":["/workers","/a~1b"],"ignore":["/metadata"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Allow) != 2 || p.Allow[1] != "/a~1b" || p.Ignore[0] != "/metadata" {
		t.Fatalf("%+v", p)
	}
	merged, err := MergeOptions(p, Options{Ignore: []string{"/workers"}, Allow: []string{"/debug"}})
	if err != nil {
		t.Fatal(err)
	}
	r := cmp(t, `{"workers":1,"debug":false,"metadata":1,"a/b":0}`, `{"workers":2,"debug":true,"metadata":2,"a/b":1}`, merged)
	if r.Modified != 2 || r.Unallowed != 0 || r.Allowed != 2 {
		t.Fatalf("%+v", r)
	}
	if r.HasUnexpectedChanges() {
		t.Fatal("allowed changes are unexpected")
	}
	if len(p.Allow) != 2 || len(p.Ignore) != 1 {
		t.Fatal("source policy mutated")
	}
	got := r.Counts()
	b, _ := json.Marshal(got)
	if string(b) != `{"added":0,"removed":0,"modified":2,"allowed":2,"unallowed":0}` {
		t.Fatalf("counts %s", b)
	}
}

func TestInvalidPolicy(t *testing.T) {
	bad := []string{
		`null`, `[]`, `{}`, `{"version":2}`, `{"version":"1"}`, `{"version":{}}`, `{"version":1,"allow":null}`,
		`{"version":1,"allow":[1]}`, `{"version":1,"ignore":["not-pointer"]}`, `{"version":1,"allow":["/~x"]}`,
		`{"version":1,"allow":[],"allow":[]}`, `{"version":1,"version":1}`,
		`{"version":1,"PRIVATE_KEY":"PRIVATE_VALUE"}`, `{"version":1}{}`,
		strings.Repeat(" ", MaxPolicyBytes+1),
	}
	for i, s := range bad {
		_, e := ReadPolicy(strings.NewReader(s))
		if e == nil {
			t.Fatalf("case %d accepted", i)
		}
		if strings.Contains(e.Error(), "PRIVATE_KEY") || strings.Contains(e.Error(), "PRIVATE_VALUE") {
			t.Fatal("policy error leaked data")
		}
	}
	if _, err := ReadPolicy(nil); err == nil {
		t.Fatal("nil reader")
	}
}
func TestRuleBounds(t *testing.T) {
	rules := make([]string, 257)
	for i := range rules {
		rules[i] = fmt.Sprintf("/key%d", i)
	}
	if err := (Options{Allow: rules}).Validate(); err == nil {
		t.Fatal("too many rules accepted")
	}
	if _, err := MergeOptions(Options{Allow: rules[:128]}, Options{Ignore: rules[:129]}); err == nil {
		t.Fatal("combined count excessive")
	}
	if err := (Options{Allow: []string{"/" + strings.Repeat("x", 4096)}}).Validate(); err == nil {
		t.Fatal("overlong pointer")
	}
	long := make([]string, 20)
	for i := range long {
		long[i] = "/" + strings.Repeat("x", 4095)
	}
	if err := (Options{Allow: long}).Validate(); err == nil {
		t.Fatal("rule byte budget exceeded")
	}
	if err := (Options{Allow: []string{"/" + strings.Repeat("x", 4095)}}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestPathBudget(t *testing.T) {
	long := fmt.Sprintf("{%q:0}", strings.Repeat("/", 2050))
	if _, err := Compare(strings.NewReader(long), strings.NewReader("null"), Options{}); err == nil {
		t.Fatal("long escaped path accepted")
	}
	// The object key itself fits the per-pointer limit. A lot of short array
	// entries exceed the aggregate path budget without a huge JSON document.
	array := strings.TrimSuffix(strings.Repeat("0,", 5000), ",")
	many := fmt.Sprintf("{%q:[%s]}", strings.Repeat("x", 4080), array)
	if _, err := Compare(strings.NewReader(many), strings.NewReader("null"), Options{}); err == nil {
		t.Fatal("aggregate path budget exceeded")
	}
	ok := fmt.Sprintf("{%q:1}", strings.Repeat("x", 4095))
	if _, err := Compare(strings.NewReader(ok), strings.NewReader(ok), Options{}); err != nil {
		t.Fatal(err)
	}
}
func FuzzReadPolicy(f *testing.F) {
	f.Add(`{"version":1,"ignore":["/metadata"]}`)
	f.Add(`{"version":1,"allow":[false]}`)
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			return
		}
		opts, err := ReadPolicy(strings.NewReader(s))
		if err == nil && opts.Validate() != nil {
			t.Fatal("accepted invalid policy")
		}
	})
}
