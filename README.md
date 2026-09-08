# palcheck

`palcheck` reports whether each candidate reads the same forwards and
backwards once case and punctuation are ignored. Candidates come from the
command line or, when none are given, one per line on standard input.

## Quick start

```sh
go build -o palcheck .
./palcheck "A man, a plan, a canal: Panama" nginx-log
```

```
palindrome A man, a plan, a canal: Panama
not palindrome nginx-log
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-json` | off | Write one JSON object per candidate instead of a text line. |
| `-quiet` | off | Print nothing; the exit status carries the verdict. |
| `-h` | off | Print usage on stderr and exit. |

There are no environment variables or config files; the flags above are the
whole interface.

## JSON output

```sh
./palcheck -json "No 'x' in Nixon"
```

```json
{"input":"No 'x' in Nixon","normalized":"noxinnixon","palindrome":true,"length":10}
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every candidate is a palindrome. |
| `1` | At least one candidate is not a palindrome. |
| `2` | Usage error, unreadable stdin, or a candidate with no letters or digits. |

## Reading from stdin

```sh
printf 'racecar\nnginx-log\n' | ./palcheck -quiet
echo $?
```

The second line is not a palindrome, so the pipeline exits with `1`.

## Tests

```sh
go test ./...
```

Normalization keeps letters and digits only and folds them to lower case, so
spacing, punctuation, and case never decide a verdict.
