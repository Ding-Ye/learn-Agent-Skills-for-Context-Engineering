# s01 · Skill Frontmatter Parser / 技能前置元数据解析器

> Scope · 范围: parse a single SKILL.md (YAML frontmatter + Markdown body)
> into a `*Skill` struct. No external YAML library.

## Run

```bash
go test -count=1 ./...
go run . -v testdata/valid.md
# or parse a real upstream skill (after `gh repo clone` of upstream):
go run . -v ../../.learn/upstream/skills/context-fundamentals/SKILL.md
```

## Files

| file | purpose |
|---|---|
| `skill.go` | `Skill` struct with `Name`, `Description`, `Body`, `Path`, `Extra`. |
| `parser.go` | `Parse` + `ParseReader` + a hand-rolled YAML subset (`key:value`, lists, quoted strings, int/bool coercion). |
| `main.go` | CLI: `s01 [-v] <path>`. |
| `parser_test.go` | 6 tests covering valid / missing-frontmatter / missing-name / quoted values / CRLF / unclosed-frontmatter. |
| `testdata/*.md` | Fixtures used by tests + as a demo input. |

## What it teaches

1. **Frontmatter parsing is line-oriented.** The "tricky" thing is recognising the boundary: file *must* start with `---`, must close with `---`, and the body starts on the next line. Beginners often try to use a regex; line scanning is simpler and survives CRLF.
2. **The YAML subset is small on purpose.** Anthropic's Skill format only uses scalars and short lists. Writing 80 lines of YAML by hand teaches you what the format *actually* requires; pulling in a 5,000-LOC library would skip the lesson.
3. **`Extra` keeps the parser open.** Unknown frontmatter fields land in `Extra map[string]any` rather than failing. Future sessions can use them (e.g. `version` in s07) without touching the parser.

## Deliberately missing
- Multiple skills at once → s03 (`Registry`)
- Plugin manifest / marketplace → s02
- Trigger matching (description → user prompt) → s04
- Body templating / variable substitution → s05
- Real LLM invocation → s06
- Skill chaining + references → s07
- Full CLI → s08
