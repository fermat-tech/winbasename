# winbasename

A Windows port of the GNU coreutils [`basename`](https://man7.org/linux/man-pages/man1/basename.1.html)
command: strip the directory, and optionally a suffix, from each file name.
Both `/` and `\` count as separators, so it works the same on paths written
either way, as typed in brash, cmd.exe or PowerShell. It is the complement of
[windirname](https://github.com/fermat-tech/windirname).

## Install

```powershell
go install github.com/fermat-tech/winbasename@latest
```

Or build from source:

```powershell
git clone https://github.com/fermat-tech/winbasename
cd winbasename
go build -o winbasename.exe .
```

## Usage

```
winbasename NAME [SUFFIX]
winbasename OPTION... NAME...
```

NAME is printed with any leading directory components and trailing separators
removed. If SUFFIX is given and NAME ends with it, it is removed too, unless
that would leave nothing.

| Option | Description |
|--------|-------------|
| `-a`, `--multiple` | support multiple arguments and treat each as a NAME |
| `-s`, `--suffix=SUFFIX` | remove a trailing SUFFIX; implies `-a` |
| `-z`, `--zero` | end each output line with NUL, not newline |
| `--help` | display help and exit |
| `--version` | output version information and exit |

Options are parsed as GNU basename parses them: long options may be
abbreviated to any unique prefix, `--` ends option processing, and option
processing **stops at the first NAME**. So `winbasename a -z` treats `-z` as
the SUFFIX, not as an option, exactly as GNU basename does.

## Examples

| Command | Output |
|---------|--------|
| `winbasename /usr/bin/sort` | `sort` |
| `winbasename C:\Users\me\notes.txt` | `notes.txt` |
| `winbasename C:\Users\me\notes.txt .txt` | `notes` |
| `winbasename -s .h include/stdio.h a\b.h` | `stdio` then `b` |
| `winbasename a\b/c\` | `c` |
| `winbasename .h .h` | `.h` |
| `winbasename C:\` | `C:\` |
| `winbasename C:x` | `x` |
| `winbasename \\server\share` | `share` |
| `winbasename a/b:c` | `./b:c` |

```sh
name="$(winbasename "$PWD")"
```

## Windows rules

Roots follow gnulib's rules for native Windows, which is what GNU basename
itself does when built for Windows:

- A drive root prints itself: `C:\` gives `C:\`, `C:` gives `C:`. A suffix is
  never removed from a root.
- A leading pair of separators is a distinct root (UNC), so `//` and `\\`
  print themselves; three or more collapse to one, so `///` gives `/`.
- A last component that would read as a drive prefix is printed with `./` in
  front, so `a/b:c` gives `./b:c` rather than something that looks like drive
  `b:`.

On Linux, GNU basename treats `\` as an ordinary character, `//` as `/`, and
`b:c` as a plain name. Apart from those rules and one quoting detail (an
`extra operand` error quotes the operand with ASCII `'…'`, as GNU does in the C
locale, rather than the curly quotes it uses in a UTF-8 locale), the output,
exit status and error messages match GNU basename 8.32. The `--help` text is
winbasename's own.

## License

MIT
