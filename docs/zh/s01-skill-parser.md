# s01 · 技能前置元数据解析器

> 范围: 把一个 SKILL.md（YAML 前置元数据 + Markdown 正文）解析成 Go 的 `*Skill` 结构体。**不引入任何 YAML 库。**

## 问题

Anthropic 的 Skills 协议长这样：每个技能是一个 `SKILL.md` 文件，开头一个 YAML 块，下面接 Markdown 正文。看起来简单，但有几个坑：

1. **边界识别。** 文件**必须**以 `---` 开头；frontmatter **必须**以另一行 `---` 结束。少一行少一行就是 "no frontmatter" 错误，跟"missing required field"是两回事。
2. **YAML 是个庞然大物，但我们只用一个角落。** Anthropic 实际只用 `key: value`、引号包裹的字符串、还有偶尔的 `- item` 列表。引一个 yaml.v3 包来解析这十几行，是用大炮打蚊子。
3. **未知字段不应该让整个解析失败。** `version`、`strict`、`tags` 这些可选字段必须存进 `Extra map[string]any`，让以后 s07 / s08 用得上，不必改解析器。

## 解决方案

手写一个 ~150 行的 line-oriented 解析器。两阶段：
1. **扫一遍找边界**：找到第一个 `---`、第二个 `---`，把中间的行收起来当 frontmatter，剩下的当 body。
2. **YAML 子集解析**：每行 `key: value`，value 为空则进入 list 模式（看下一行是否有 `- `）。

正文从第二个 `---` 后的下一行开始；为了让 Markdown 写起来顺手，我们吃掉**一行空行**做分隔符。

## 工作原理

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

YAML 子集核心代码：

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

注意：
- **`coerce` 把 `"true"`/`"false"`/整数转成强类型**；其它原样字符串。这跟真 YAML 一致。
- **`unquote` 同时支持单引号双引号**——只要前后引号一致即可。
- **错误信息要带行内容**。"unexpected indented line at top level: \"  bad\"" 比 "syntax error" 有用 100 倍。

## 与上一节的变化

s01 是种子，没有 diff。

## 动手试一试

```bash
cd agents/s01-skill-parser
go test -count=1 ./...
go run . -v testdata/valid.md
# 用真实的上游技能跑一下：
go run . -v ../../.learn/upstream/skills/context-fundamentals/SKILL.md
```

期望输出（最后一条）：
```
name: context-fundamentals
description: This skill should be used when the user asks to "understand context", ...
body length: 14322 bytes
extra fields: 0
```

练习：把 `testdata/valid.md` 里的 `name:` 行删掉，看 `TestParse_MissingRequiredField` 失败的什么样子。再加一个 `dependencies:` 列表字段试试。

## 上游源码阅读

完整片段 → `upstream-readings/s01-template-skill.md`

对照表：

| s01 (Go) | upstream (SKILL.md) |
|---|---|
| `first line == "---" ?` | 任意 `skills/*/SKILL.md` 文件的第 1 行 |
| `Skill.Name` | frontmatter 的 `name: ...` |
| `Skill.Description` | `description: ...`（NL 触发说明） |
| `Skill.Body` | 第二个 `---` 之后的所有内容 |
| `Skill.Extra["tags"]` | 可选 `tags:\n  - foo\n  - bar` |

阅读笔记：
1. **真上游没有 `version` 字段。** 我们的 `testdata/valid.md` 加了它，但十四个真 skill 都没用——这正是 `Extra` 存在的意义：解析器允许后续扩展，不必立刻 break。
2. **Description 是 NL，不是结构化的。** `"This skill should be used when the user asks to 'X', 'Y', or discusses Z."` 这种说法 s04 才会处理（regex 提引号 + LLM-based 双策略）。
3. **Body 可以引用其它 skill / 文件。** s07 会教 `[[skill:name]]` 和 `[[ref:path]]` 标记的 lazy 解析。
4. **YAML 子集省了什么。** 嵌套对象（`foo:\n  bar: baz`）、anchors（`&`）、tags（`!Tag`）、多文档（`---` 多次出现）——这些 Anthropic 都没用，我们也不实现。
5. **`Extra` vs 强类型字段的取舍。** 如果某天 80% 的 skill 都用 `version`，再把它提升成结构体字段；在那之前 `MustString("version")` 已经够用。
