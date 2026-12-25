package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	if e := os.WriteFile(a, []byte(`{"value":1}`), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(b, []byte(`{"value":2}`), 0600); e != nil {
		t.Fatal(e)
	}
	var out, errOut bytes.Buffer
	if c := run([]string{"-format", "json", a, b}, &out, &errOut); c != 1 || !strings.Contains(out.String(), `"unallowed": 1`) {
		t.Fatalf("code=%d out=%s err=%s", c, &out, &errOut)
	}
	out.Reset()
	if c := run([]string{"-allow", "/value", a, b}, &out, &errOut); c != 0 {
		t.Fatalf("code=%d", c)
	}
	if c := run([]string{a, a}, &out, &errOut); c != 0 {
		t.Fatal(c)
	}
	if c := run([]string{a, dir}, &out, &errOut); c != 2 {
		t.Fatal(c)
	}
	if c := run([]string{"-ignore", "not-pointer", a, b}, &out, &errOut); c != 2 {
		t.Fatal(c)
	}
	if e := os.WriteFile(b, []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if c := run([]string{a, b}, &out, &errOut); c != 2 {
		t.Fatal(c)
	}
}

func TestSummaryFormat(t *testing.T) {
	dir := t.TempDir()
	before, after := filepath.Join(dir, "before.json"), filepath.Join(dir, "after.json")
	if err := os.WriteFile(before, []byte(`{"privateKeyName":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(after, []byte(`{"privateKeyName":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"-format", "summary", before, after}, &out, &errOut); code != 1 {
		t.Fatalf("unexpected exit %d", code)
	}
	if out.String() != "Added: 0  Removed: 0  Modified: 1  Allowed: 0  Unallowed: 1\n" {
		t.Fatalf("unexpected output %q", out.String())
	}
	out.Reset()
	if code := run([]string{"-format", "summary", "-allow", "/privateKeyName", before, after}, &out, &errOut); code != 0 {
		t.Fatalf("allowed changes: %d", code)
	}
	if strings.Contains(out.String(), "privateKeyName") {
		t.Fatal("path leaked")
	}
}

func TestPolicyJSONSummary(t *testing.T) {
	d := t.TempDir()
	a, b, p := filepath.Join(d, "before.json"), filepath.Join(d, "after.json"), filepath.Join(d, "policy.json")
	for pathname, value := range map[string]string{
		a: `{"privateKeyName":1,"ignored":1,"allowed":true}`,
		b: `{"privateKeyName":2,"ignored":2,"allowed":false}`,
		p: `{"version":1,"allow":["/allowed"],"ignore":["/ignored"]}`,
	} {
		if err := os.WriteFile(pathname, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code := run([]string{"-format", "json-summary", "-policy", p, a, b}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit=%d out=%s err=%s", code, &out, &errOut)
	}
	if strings.Contains(out.String(), "privateKeyName") || strings.Contains(out.String(), "changes") || !strings.Contains(out.String(), `"unallowed": 1`) {
		t.Fatalf("unexpected summary %s", &out)
	}
	out.Reset()
	if code := run([]string{"-format", "json-summary", "-policy", p, "-allow", "/privateKeyName", a, b}, &out, &errOut); code != 0 {
		t.Fatalf("merged flags exit=%d", code)
	}
	if err := os.WriteFile(p, []byte(`{"version":1,"private":"PRIVATE_VALUE"}`), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"-format", "json-summary", "-policy", p, a, b}, &out, &errOut); code != 2 {
		t.Fatalf("invalid policy exit %d", code)
	}
	if strings.Contains(errOut.String(), "PRIVATE_VALUE") || out.Len() != 0 {
		t.Fatal("policy error leaked content")
	}
}
