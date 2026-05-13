# s01 · Skill Frontmatter Parser

> Scope: parse a single SKILL.md (YAML frontmatter + Markdown body) into a Go `*Skill` struct. **No external YAML library.**

## Problem

Anthropic's Skills protocol shape is: each skill is one `SKILL.md` file with a YAML frontmatter block, then Markdown body. Looks simple, but three traps:

1. **Boundary recognition.** The file *must* start with `---`; the frontmatter *must* close with another `---` on its own line. Missing either is "no frontmatter," which is a different error from "missing required field."
2. **YAML is huge but we only use one corner of it.** Anthropic in practice uses `key: value`, quoted strings, and the occasional `- item` list. Pulling in yaml.v3 to parse ten lines is overkill.
3. **Unknown fields must not fail the parse.** `version`, `strict`, `tags` — optional fields land in `Extra map[string]any` so later sessions (s07/s08) can use them without modifying the parser.

## Solution

Hand-roll a ~150-line line-oriented parser. Two phases:
1. **Boundary scan**: find the first `---`, find the second `---`, collect frontmatter lines and body lines.
2. **YAML subset**: each line `key: value`; empty value → block mode (next indented lines must start with `- `).

Body starts on the line after the second `---`; we consume **one** blank separator line for ergonomic authoring.

## How It Works

```
   file
   │
   ▼
┌──────────────────────────┐
│ first line == "---" ?    │
│    no  → ErrNoFrontmatter │
└──────┬───────────────────┘
       │ yes
       ▼
┌──────────────────────────┐
│ scan until "---" again,  │
│ collect into fmLines     │
└──────┬───────────────────┘
       │
       ▼
┌──────────────────────────┐
│ parseYAMLSubset(fmLines) │  → map[string]any
└──────┬───────────────────┘
       │
       ▼
┌──────────────────────────┐
│ Skill{Name, Description, │
│   Body, Path, Extra}     │
└──────────────────────────┘
```

YAML subset core:

```go
for i < len(lines) {
    raw := lines[i]; i++
    idx := strings.Index(raw, ":")
    k := strings.TrimSpace(raw[:idx])
    v := strings.TrimSpace(raw[idx+1:])

    if v != "" {                            // inline scalar
        out[k] = coerce(unquote(v))
        continue
    }
    // block value — must be a list
    var items []any
    for i < len(lines) {
        next := lines[i]
        if leadingSpaces(next) == 0 { break } // back at top level
        item := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(next), "-"))
        items = append(items, coerce(unquote(item)))
        i++
    }
    out[k] = items
}
```

Things to notice:
- **`coerce` promotes `"true"`/`"false"`/integers** to typed values; everything else stays a string. Matches real YAML semantics.
- **`unquote` accepts both single and double quotes** — as long as the opener matches the closer.
- **Error messages carry the offending line.** `"unexpected indented line at top level: \"  bad\""` beats `"syntax error"` 100×.

## What Changed

s01 is the seed — no diff.

## Try It

```bash
cd agents/s01-skill-parser
go test -count=1 ./...
go run . -v testdata/valid.md
# Or parse a real upstream skill:
go run . -v ../../.learn/upstream/skills/context-fundamentals/SKILL.md
```

Expected (last invocation):
```
name: context-fundamentals
description: This skill should be used when the user asks to "understand context", ...
body length: 14322 bytes
extra fields: 0
```

Experiment: delete the `name:` line from `testdata/valid.md` and watch `TestParse_MissingRequiredField` fire. Then add a `dependencies:` list and verify it lands in `Extra`.

## Upstream Source Reading

Full annotated excerpt → `upstream-readings/s01-template-skill.md`

Mapping:

| s01 (Go) | Upstream (SKILL.md) |
|---|---|
| `first line == "---" ?` | line 1 of any `skills/*/SKILL.md` |
| `Skill.Name` | frontmatter `name: ...` |
| `Skill.Description` | `description: ...` (NL trigger spec) |
| `Skill.Body` | everything after the closing `---` |
| `Skill.Extra["tags"]` | optional `tags:\n  - foo\n  - bar` |

Reading notes:
1. **Real upstream has no `version` field.** Our `testdata/valid.md` adds one, but none of the 14 real skills use it — that's exactly why `Extra` exists: the parser stays open to future fields without breaking.
2. **Description is natural language, not structured.** Phrases like `"This skill should be used when the user asks to 'X', 'Y', or discusses Z."` are handled by s04 (a regex extractor + LLM-based fallback).
3. **Body can reference other skills / files.** s07 teaches lazy resolution of `[[skill:name]]` and `[[ref:path]]` markers.
4. **What the YAML subset doesn't do.** Nested objects (`foo:\n  bar: baz`), anchors (`&`), tags (`!Tag`), multiple documents — Anthropic doesn't use any of these, so we don't implement them.
5. **`Extra` vs typed fields trade-off.** When 80% of skills start using `version`, promote it to a struct field; until then `MustString("version")` is enough.
