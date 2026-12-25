// Command configtally compares local JSON configuration snapshots.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/harsh-h4x/ConfigTally"
)

const version = "0.1.0"

type pointers []string

func (p *pointers) String() string     { return fmt.Sprint([]string(*p)) }
func (p *pointers) Set(v string) error { *p = append(*p, v); return nil }

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func openSnapshot(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("snapshot must be a readable regular file (symlinks not accepted)")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("snapshot could not be opened")
	}
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("snapshot must be a regular file")
	}
	return f, nil
}

func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("configtally", flag.ContinueOnError)
	fs.SetOutput(errOut)
	format := fs.String("format", "text", "text or json")
	showVersion := fs.Bool("version", false, "print version")
	var ignore, allow pointers
	fs.Var(&ignore, "ignore", "JSON Pointer subtree to omit (repeatable)")
	fs.Var(&allow, "allow", "JSON Pointer subtree for expected changes (repeatable)")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: configtally [options] before.json after.json")
		fs.PrintDefaults()
	}
	if e := fs.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(out, version)
		return 0
	}
	if fs.NArg() != 2 || (*format != "text" && *format != "json") {
		fs.Usage()
		return 2
	}
	a, e := openSnapshot(fs.Arg(0))
	if e != nil {
		fmt.Fprintln(errOut, "error: before:", e)
		return 2
	}
	defer a.Close()
	b, e := openSnapshot(fs.Arg(1))
	if e != nil {
		fmt.Fprintln(errOut, "error: after:", e)
		return 2
	}
	defer b.Close()
	r, e := configtally.Compare(a, b, configtally.Options{Ignore: ignore, Allow: allow})
	if e != nil {
		fmt.Fprintln(errOut, "error:", e)
		return 2
	}
	if *format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if e = enc.Encode(r); e != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	} else {
		for _, c := range r.Changes {
			status := "unallowed"
			if c.Allowed {
				status = "allowed"
			}
			// Quoted pointers keep control characters out of terminal output.
			if _, e = fmt.Fprintf(out, "%-8s %q (%s -> %s) [%s]\n", c.Operation, c.Path, c.Before, c.After, status); e != nil {
				fmt.Fprintln(errOut, "error: report write failed")
				return 2
			}
		}
		if _, e = fmt.Fprintf(out, "Added: %d  Removed: %d  Modified: %d  Allowed: %d  Unallowed: %d\n", r.Added, r.Removed, r.Modified, r.Allowed, r.Unallowed); e != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	}
	if r.Unallowed > 0 {
		return 1
	}
	return 0
}
