# learn-Agent-Skills-for-Context-Engineering

> 🇨🇳 [中文版（本文档）](./README.md) · 🇺🇸 [English](./README.en.md)

用 Go 从零渐进式重写 [muratcankoylan/Agent-Skills-for-Context-Engineering](https://github.com/muratcankoylan/Agent-Skills-for-Context-Engineering) 背后的 **Skills 协议运行时**：解析、注册、匹配、调用 Markdown+YAML 形式的技能文件。上游 14 个真实技能可以作为测试数据。

由 Anthropic 的 [`learn-repo-generator`](https://github.com/anthropics/claude-code) skill 生成；教学法仿照 [shareAI-lab/learn-claude-code](https://github.com/shareAI-lab/learn-claude-code).

> 上游 SHA: `7a95d94` · 上游 14 个 SKILL.md · 章节数: 8 + 集成 + 2 附录

## Quickstart

```bash
git clone https://github.com/Ding-Ye/learn-Agent-Skills-for-Context-Engineering
cd learn-Agent-Skills-for-Context-Engineering/agents/s01-skill-parser
go test ./...
go run . -v testdata/valid.md
```

## 课程表

| # | 章节 | 教什么 | 状态 |
|---|---|---|---|
| s01 | [YAML 前置元数据解析](./docs/zh/s01-skill-parser.md) | hand-rolled YAML subset + Skill 结构体 | ✅ |
| s02 | 插件清单与市场 | `.plugin/plugin.json` + `marketplace.json` | ⏳ |
| s03 | 技能目录扫描与注册表 | `WalkDir` → `map[name]*Skill` | ⏳ |
| s04 | 触发条件匹配 | regex 抽引号短语 + LLM 兜底 | ⏳ |
| s05 | 技能正文模板化 | `{{ var }}` 替换 | ⏳ |
| s06 | 技能调用（注入 system prompt） | OpenAI-compat HTTP + skill body 注入 | ⏳ |
| s07 | 引用与链式调用 | `[[ref:foo.md]]`、`[[skill:other]]` 延迟解析 | ⏳ |
| s08 | end-to-end CLI | `skillctl list / match / run` | ⏳ |
| s_full | 端到端集成 | 跑真实 14 个 skill 的一次用户提问 | ⏳ |
| 附录 A | 静态 vs 动态技能 | mental model（含 PKU 2026 论文引用） | ⏳ |
| 附录 B | 上游导读地图 | 4 个文件 + 4 道扩展练习 | ⏳ |

## 致谢

- [muratcankoylan/Agent-Skills-for-Context-Engineering](https://github.com/muratcankoylan/Agent-Skills-for-Context-Engineering) — 上游
- [shareAI-lab/learn-claude-code](https://github.com/shareAI-lab/learn-claude-code) — 教学法蓝本
- Anthropic Claude Code + `learn-repo-generator` skill

## 协议

MIT (与上游一致). 见 [LICENSE](./LICENSE) 和 [NOTICE](./NOTICE).
