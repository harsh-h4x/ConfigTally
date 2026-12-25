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
