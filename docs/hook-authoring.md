# Author your first Grepple hook

A repository hook is a read-only check that reports findings from source code.
It runs only when `grepple hook` is invoked. Adding YAML does not register a
Pi or Claude Code event hook or add a CI step; configure those separately if needed.

## 1. Save a rule

Start in an empty scratch directory so existing findings do not obscure the test.
For a real rule, use your repository root instead. Create `.grepple/hooks/`
if needed, then save this as `.grepple/hooks/no-goto.yaml`. Use the `.yaml`
extension and make the YAML `id` match the filename stem (`no-goto`). Normal
Grepple source discovery excludes `.grepple/`; use the exact path to inspect a rule.

```yaml
version: 1
id: no-goto
engine: gritql-v1
include: ["**/*.go"]
severity: warning
message: "Avoid goto"
query: |
  language go
  goto_statement()
```

This file-local rule reports every Go `goto` statement in the selected files.
`include` is relative to the repository root. Start the query with `language ID`
and use `grepple grit` to try the selector on a known file before changing the rule.

## 2. Verify a clean file and a matching file

In the same directory, start with just `clean.go`:

```go
package demo

func clean() {}
```

Run from the root:

```sh
grepple hook --id no-goto --all --json
```

Expect exit status `0` and `"findings": []`. Then add `finding.go` and rerun:

```go
package demo

func finding() {
	goto done
done:
	return
}
```

Expect one finding at the `goto` in `finding.go`, none in `clean.go`, and exit
status `1` (even for a warning). Check that `hooks` contains `no-goto` and
`files` is `1` on the first run and `2` on the second. A configuration error,
parse error, or incomplete scan is not a clean result: inspect diagnostics if
there is no complete JSON report. A zero-file scan does not verify the rule.

`--id` selects this rule; `--all` scans all selected files rather than only
Git-changed files for this file-local rule. Repository source selection still applies.

For more, see [GritQL syntax and hook engines](gritql-compatibility.md),
[string assertions](hook-string-assertions.md), and [source selection](source-scope.md).
