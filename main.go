// winbasename strips directory and suffix from file names.
//
// Usage:
//
//	winbasename NAME [SUFFIX]
//	winbasename OPTION... NAME...
//
// winbasename is a Windows port of the GNU coreutils basename(1) command. Each
// NAME is printed with any leading directory components and trailing
// separators removed, and, if given, a trailing SUFFIX.
//
// Both "/" and "\" are separators, so a path written either way (or mixed) is
// handled, as brash and the Windows API both accept. Drive prefixes ("C:",
// "C:\") and "//" or "\\" roots (UNC) follow gnulib's rules for native
// Windows, which is what GNU basename itself does when built for Windows.
//
// Options:
//
//	-a, --multiple       support multiple arguments and treat each as a NAME
//	-s, --suffix=SUFFIX  remove a trailing SUFFIX; implies -a
//	-z, --zero           end each output line with NUL, not newline
//	--help               display usage and exit
//	--version            output version information and exit
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

var progName string

// version is what --version reports. It is empty here so a release build can
// stamp it with -ldflags "-X main.version=vX.Y.Z"; otherwise buildVersion
// resolves it.
var version = ""

// defaultVersion is the version of this source: what --version reports for
// any build the toolchain cannot name a released version for (a source
// archive, an untagged commit, a modified working tree).
const defaultVersion = "v1.0.0"

func init() {
	progName = strings.TrimSuffix(filepath.Base(os.Args[0]), filepath.Ext(os.Args[0]))
	if version == "" {
		version = buildVersion()
	}
}

// buildVersion prefers the version the Go toolchain stamped, but only when it
// names a real release (`go install …@vX.Y.Z`, or a clean checkout on a tag),
// so a later tag reports itself with no edit here.
func buildVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && isReleaseVersion(bi.Main.Version) {
		return bi.Main.Version
	}
	return defaultVersion
}

// isReleaseVersion rejects "", "(devel)", a "+dirty" build and Go's
// pseudo-versions.
func isReleaseVersion(v string) bool {
	if len(v) < 2 || v[0] != 'v' || strings.ContainsRune(v, '+') {
		return false
	}
	return !isPseudoVersion(v)
}

// isPseudoVersion reports whether v ends the way every Go pseudo-version does:
// a 14-digit UTC timestamp, then "-" and a 12-hex-digit commit prefix. The
// separator before the timestamp is "-" in v0.0.0-… and "." in the forms that
// carry a base version (v1.2.3-0.…, v1.2.3-pre.0.…).
func isPseudoVersion(v string) bool {
	const stampLen, hashLen = 14, 12
	if len(v) < stampLen+hashLen+3 {
		return false
	}
	hash := v[len(v)-hashLen:]
	stamp := v[len(v)-hashLen-1-stampLen : len(v)-hashLen-1]
	if v[len(v)-hashLen-1] != '-' {
		return false
	}
	if sep := v[len(v)-hashLen-1-stampLen-1]; sep != '-' && sep != '.' {
		return false
	}
	for i := 0; i < len(stamp); i++ {
		if stamp[i] < '0' || stamp[i] > '9' {
			return false
		}
	}
	for i := 0; i < len(hash); i++ {
		c := hash[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "Usage: %s NAME [SUFFIX]\n  or:  %s OPTION... NAME...\n", progName, progName)
	fmt.Fprint(w, `Print NAME with any leading directory components removed.
If specified, also remove a trailing SUFFIX.
Both / and \ count as directory separators.

Mandatory arguments to long options are mandatory for short options too.
  -a, --multiple       support multiple arguments and treat each as a NAME
  -s, --suffix=SUFFIX  remove a trailing SUFFIX; implies -a
  -z, --zero           end each output line with NUL, not newline
      --help     display this help and exit
      --version  output version information and exit

Examples:
`)
	fmt.Fprintf(w, "  %s /usr/bin/sort          -> \"sort\"\n", progName)
	fmt.Fprintf(w, "  %s C:\\Users\\me\\notes.txt -> \"notes.txt\"\n", progName)
	fmt.Fprintf(w, "  %s include/stdio.h .h     -> \"stdio\"\n", progName)
	fmt.Fprintf(w, "  %s -s .h include/stdio.h  -> \"stdio\"\n", progName)
	fmt.Fprintf(w, "  %s -a any/str1 any\\str2   -> \"str1\" followed by \"str2\"\n", progName)
}

func tryHelp(stderr io.Writer) {
	fmt.Fprintf(stderr, "Try '%s --help' for more information.\n", progName)
}

// longOpts lists the long options; the ones that take an argument are marked.
var longOpts = []struct {
	name   string
	hasArg bool
}{
	{"multiple", false},
	{"suffix", true},
	{"zero", false},
	{"help", false},
	{"version", false},
}

// run parses args the way GNU basename's getopt_long call does — "+as:z", so
// option parsing stops at the first operand even without POSIXLY_CORRECT,
// long options may be abbreviated to a unique prefix, and "--" ends options —
// and returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	multiple, zero := false, false
	var suffix string
	haveSuffix := false

	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "%s: "+format+"\n", append([]any{progName}, a...)...)
		tryHelp(stderr)
		return 1
	}

	i := 0
opts:
	for ; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			i++
			break opts
		case strings.HasPrefix(a, "--"):
			body := a[2:]
			name, val, hasVal := body, "", false
			if eq := strings.IndexByte(body, '='); eq >= 0 {
				name, val, hasVal = body[:eq], body[eq+1:], true
			}
			match := -1
			var candidates []string
			for k, o := range longOpts {
				if o.name == name {
					match, candidates = k, nil
					break
				}
				if strings.HasPrefix(o.name, name) {
					match = k
					candidates = append(candidates, o.name)
				}
			}
			if match < 0 {
				return fail("unrecognized option '%s'", a)
			}
			if len(candidates) > 1 {
				var b strings.Builder
				for _, c := range candidates {
					fmt.Fprintf(&b, " '--%s'", c)
				}
				return fail("option '%s' is ambiguous; possibilities:%s", a, b.String())
			}
			o := longOpts[match]
			if hasVal && !o.hasArg {
				return fail("option '--%s' doesn't allow an argument", o.name)
			}
			if o.hasArg && !hasVal {
				if i+1 >= len(args) {
					return fail("option '--%s' requires an argument", o.name)
				}
				i++
				val = args[i]
			}
			switch o.name {
			case "help":
				usage(stdout)
				return 0
			case "version":
				fmt.Fprintf(stdout, "%s %s\n", progName, version)
				return 0
			case "multiple":
				multiple = true
			case "suffix":
				suffix, haveSuffix, multiple = val, true, true
			case "zero":
				zero = true
			}
		case len(a) > 1 && a[0] == '-':
			for j := 1; j < len(a); j++ {
				switch c := a[j]; c {
				case 'a':
					multiple = true
				case 'z':
					zero = true
				case 's':
					if j+1 < len(a) {
						suffix = a[j+1:]
					} else if i+1 < len(args) {
						i++
						suffix = args[i]
					} else {
						return fail("option requires an argument -- 's'")
					}
					haveSuffix, multiple = true, true
					j = len(a)
				default:
					return fail("invalid option -- '%c'", c)
				}
			}
		default:
			break opts
		}
	}
	names := args[i:]

	if len(names) == 0 {
		return fail("missing operand")
	}
	if !multiple {
		switch len(names) {
		case 1:
		case 2:
			suffix, haveSuffix = names[1], true
			names = names[:1]
		default:
			return fail("extra operand '%s'", names[2])
		}
	}

	end := byte('\n')
	if zero {
		end = 0
	}
	w := bufio.NewWriter(stdout)
	for _, n := range names {
		b := basename(n)
		if haveSuffix {
			b = removeSuffix(b, suffix)
		}
		w.WriteString(b)
		w.WriteByte(end)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(stderr, "%s: write error: %v\n", progName, err)
		return 1
	}
	return 0
}

func isSlash(c byte) bool { return c == '/' || c == '\\' }

// prefixLen is gnulib's FILE_SYSTEM_PREFIX_LEN for native Windows: 2 for a
// drive letter followed by a colon, otherwise 0.
func prefixLen(s string) int {
	if len(s) >= 2 && s[1] == ':' && (s[0]|0x20) >= 'a' && (s[0]|0x20) <= 'z' {
		return 2
	}
	return 0
}

// lastComponent is gnulib's last_component: the index where the final
// non-separator component starts (len(s) if there is none).
func lastComponent(s string) int {
	base := prefixLen(s)
	for base < len(s) && isSlash(s[base]) {
		base++
	}
	lastWasSlash := false
	for p := base; p < len(s); p++ {
		if isSlash(s[p]) {
			lastWasSlash = true
		} else if lastWasSlash {
			base = p
			lastWasSlash = false
		}
	}
	return base
}

// baseLen is gnulib's base_len with native-Windows settings
// (FILE_SYSTEM_DRIVE_PREFIX_CAN_BE_RELATIVE and DOUBLE_SLASH_IS_DISTINCT_ROOT
// both true): the length of s with trailing separators dropped, except that a
// root keeps the separators that make it one.
func baseLen(s string) int {
	n := len(s)
	for n > 1 && isSlash(s[n-1]) {
		n--
	}
	if n == 1 && len(s) == 2 && isSlash(s[0]) && isSlash(s[1]) {
		return 2
	}
	if p := prefixLen(s); p != 0 && n == p && len(s) > p && isSlash(s[p]) {
		return p + 1
	}
	return n
}

// baseName is gnulib's base_name: the last component with at most one
// trailing separator, or the root itself. A component that would read as a
// drive prefix ("a/b:c") is returned as "./b:c", as gnulib does.
func baseName(s string) string {
	b := lastComponent(s)
	if b == len(s) {
		return s[:baseLen(s)]
	}
	base := s[b:]
	n := baseLen(base)
	if n < len(base) && isSlash(base[n]) {
		n++
	}
	if prefixLen(base) != 0 {
		return "./" + base[:n]
	}
	return base[:n]
}

// stripTrailingSlashes is gnulib's strip_trailing_slashes.
func stripTrailingSlashes(s string) string {
	b := lastComponent(s)
	if b == len(s) {
		b = 0
	}
	return s[:b+baseLen(s[b:])]
}

// basename returns what GNU basename prints for s before any suffix is
// removed (coreutils' perform_basename: base_name, then
// strip_trailing_slashes).
func basename(s string) string {
	return stripTrailingSlashes(baseName(s))
}

// removeSuffix is coreutils' remove_suffix, guarded as perform_basename
// guards it: a root ("/", "//", "C:\") or a drive-prefixed name is never
// trimmed, and the suffix must be shorter than the name, so that
// "basename .h .h" still prints ".h".
func removeSuffix(name, suffix string) string {
	if len(name) > 0 && isSlash(name[0]) || prefixLen(name) != 0 {
		return name
	}
	if len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
		return name[:len(name)-len(suffix)]
	}
	return name
}
