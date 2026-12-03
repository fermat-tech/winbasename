package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBasename(t *testing.T) {
	cases := []struct{ in, want string }{
		// POSIX / GNU behavior with forward slashes.
		{"/usr/bin/sort", "sort"},
		{"/usr/bin/", "bin"},
		{"include/stdio.h", "stdio.h"},
		{"stdio.h", "stdio.h"},
		{"", ""},
		{"/", "/"},
		{"///", "/"},
		{"a//b//", "b"},
		{".", "."},
		{"..", ".."},
		// Backslash is a separator too.
		{`\`, `\`},
		{`a\b`, `b`},
		{`a\b\`, `b`},
		{`a\b/c`, `c`},
		{`a/b\c\\`, `c`},
		{`C:\Users\na\CLAUDE_COWORK_FOLDER\realtor-sites`, `realtor-sites`},
		// Drive prefixes.
		{`C:\x`, `x`},
		{`C:\`, `C:\`},
		{`C:\\`, `C:\`},
		{`C:/`, `C:/`},
		{`C:`, `C:`},
		{`C:x`, `x`},
		{`c:/a/b/`, `b`},
		// A component that reads as a drive prefix gets "./".
		{`a/b:c`, `./b:c`},
		{`a\b:c\`, `./b:c`},
		{`b:c`, `c`},
		// Double-separator (UNC) roots stay distinct; three or more collapse.
		{`//`, `//`},
		{`\\`, `\\`},
		{`\/`, `\/`},
		{`\\server`, `server`},
		{`\\server\share\f`, `f`},
		{`\\\`, `\`},
		// Non-ASCII passes through untouched.
		{"Ünïcode/файл", "файл"},
	}
	for _, c := range cases {
		if got := basename(c.in); got != c.want {
			t.Errorf("basename(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRemoveSuffix(t *testing.T) {
	cases := []struct{ name, suffix, want string }{
		{"stdio.h", ".h", "stdio"},
		{".h", ".h", ".h"},
		{"stdio.h", "stdio.h", "stdio.h"},
		{"stdio.h", "", "stdio.h"},
		{"stdio.h", ".c", "stdio.h"},
		{"/", "/", "/"},
		{"//", "/", "//"},
		{`C:\`, `\`, `C:\`},
		{"C:", ":", "C:"},
		{"./b:c", "b:c", "./"},
	}
	for _, c := range cases {
		if got := removeSuffix(c.name, c.suffix); got != c.want {
			t.Errorf("removeSuffix(%q, %q) = %q, want %q", c.name, c.suffix, got, c.want)
		}
	}
}

func runArgs(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return out.String(), errb.String(), code
}

func TestRun(t *testing.T) {
	progName = "basename"
	cases := []struct {
		args []string
		out  string
	}{
		{[]string{`C:\a\b.txt`}, "b.txt\n"},
		{[]string{"include/stdio.h", ".h"}, "stdio\n"},
		{[]string{"-s", ".h", "include/stdio.h", `a\b.h`}, "stdio\nb\n"},
		{[]string{"-s.h", "x.h"}, "x\n"},
		{[]string{"--suffix=.h", "x.h"}, "x\n"},
		{[]string{"--su", ".h", "x.h"}, "x\n"},
		{[]string{"-a", "any/str1", `any\str2`}, "str1\nstr2\n"},
		{[]string{"--mul", "a/b", "c"}, "b\nc\n"},
		{[]string{"-z", "a/b"}, "b\x00"},
		{[]string{"-azs.h", "a/b.h", "c.h"}, "b\x00c\x00"},
		// No permutation: an option after the first operand is an operand.
		{[]string{"a", "-z"}, "a\n"},
		{[]string{"--", "-z"}, "-z\n"},
		{[]string{"-"}, "-\n"},
		{[]string{"x.h", ""}, "x.h\n"},
		{[]string{""}, "\n"},
		{[]string{"//", "/"}, "//\n"},
	}
	for _, c := range cases {
		out, e, code := runArgs(t, c.args...)
		if out != c.out || code != 0 || e != "" {
			t.Errorf("%q: out %q err %q code %d, want %q", c.args, out, e, code, c.out)
		}
	}

	errs := []struct {
		args []string
		msg  string
	}{
		{nil, "basename: missing operand\n"},
		{[]string{"-a"}, "basename: missing operand\n"},
		{[]string{"x", ".h", ".c"}, "basename: extra operand '.c'\n"},
		{[]string{"-x", "a"}, "basename: invalid option -- 'x'\n"},
		{[]string{"-s"}, "basename: option requires an argument -- 's'\n"},
		{[]string{"--suffix"}, "basename: option '--suffix' requires an argument\n"},
		{[]string{"--bogus"}, "basename: unrecognized option '--bogus'\n"},
		{[]string{"--zero=1", "a"}, "basename: option '--zero' doesn't allow an argument\n"},
	}
	for _, c := range errs {
		_, e, code := runArgs(t, c.args...)
		want := c.msg + "Try 'basename --help' for more information.\n"
		if e != want || code != 1 {
			t.Errorf("%q: err %q code %d, want %q", c.args, e, code, want)
		}
	}

	if out, _, code := runArgs(t, "--he"); code != 0 || !strings.HasPrefix(out, "Usage: basename NAME [SUFFIX]") {
		t.Errorf("--help: %q %d", out, code)
	}
	if out, _, code := runArgs(t, "--vers"); code != 0 || out != "basename "+version+"\n" {
		t.Errorf("--version: %q %d", out, code)
	}
}

func TestIsReleaseVersion(t *testing.T) {
	cases := map[string]bool{
		"v1.0.0":                               true,
		"v1.2.3-rc.1":                          true,
		"":                                     false,
		"(devel)":                              false,
		"v1.0.0+dirty":                         false,
		"v0.0.0-20261203120000-0123456789ab":   false,
		"v1.0.1-0.20261203120000-0123456789ab": false,
	}
	for v, want := range cases {
		if got := isReleaseVersion(v); got != want {
			t.Errorf("isReleaseVersion(%q) = %v, want %v", v, got, want)
		}
	}
}
