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

const version = "0.3.0"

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
	format := fs.String("format", "text", "text, json, summary, or json-summary (counts only)")
	showVersion := fs.Bool("version", false, "print version")
	policyPath := fs.String("policy", "", "local version-1 JSON rule file")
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
		if _, err := fmt.Fprintln(out, version); err != nil {
			fmt.Fprintln(errOut, "error: version write failed")
			return 2
		}
		return 0
	}
	if fs.NArg() != 2 || (*format != "text" && *format != "json" && *format != "summary" && *format != "json-summary") {
		fs.Usage()
		return 2
	}
	opts := configtally.Options{Ignore: ignore, Allow: allow}
	if *policyPath != "" {
		file, err := openSnapshot(*policyPath)
		if err != nil {
			fmt.Fprintln(errOut, "error: policy: unreadable or non-regular file")
			return 2
		}
		policy, err := configtally.ReadPolicy(file)
		file.Close()
		if err != nil {
			fmt.Fprintln(errOut, "error:", err)
			return 2
		}
		opts, err = configtally.MergeOptions(policy, opts)
		if err != nil {
			fmt.Fprintln(errOut, "error:", err)
			return 2
		}
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintln(errOut, "error:", err)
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
	r, e := configtally.Compare(a, b, opts)
	if e != nil {
		fmt.Fprintln(errOut, "error:", e)
		return 2
	}
	if *format == "json" || *format == "json-summary" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		var payload any = r
		if *format == "json-summary" {
			payload = r.Counts()
		}
		if e = enc.Encode(payload); e != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	} else {
		if *format == "text" {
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
		}
		if _, e = fmt.Fprintln(out, r.Summary()); e != nil {
			fmt.Fprintln(errOut, "error: report write failed")
			return 2
		}
	}
	if r.HasUnexpectedChanges() {
		return 1
	}
	return 0
}
