<!--
Source: template/SKILL.md @ 7a95d94
Upstream license: MIT (Context Engineering Agent Skills Contributors, 2025)

This is the canonical "blank skill" the upstream ships as a starting
template. Annotations (`<!-- (s01) ... -->`) show how each piece maps
to our Go Skill struct.
-->

---
<!-- (s01) — The opening `---` marker. Our parser:
        if first line != "---" return ErrNoFrontmatter -->
name: example-skill
<!-- (s01) — Required. Skill.Name. Lowercase + dashes is the convention;
       we don't enforce it, but s03's registry uses Name as the map key. -->
description: This skill should be used when the user asks to "do X", "do Y", or mentions Z.
<!-- (s01) — Required. Skill.Description. Notice the natural-language
       trigger spec: "should be used when ...". s04 will match this
       against user prompts. -->
version: 1.0.0
<!-- (s01) — Optional. Goes into Skill.Extra["version"]. -->
tags:
  - example
  - template
<!-- (s01) — A YAML list. Our parser handles `key:\n  - item` shape:
        when value-line is empty, peek at the next indented lines for
        `- ` items. Each item is unquoted and coerced (bool/int/string). -->
---
<!-- (s01) — Closing `---`. Body starts on the next non-blank line. -->

# Example Skill
<!-- (s01) — Everything from here on is Skill.Body. Pure Markdown. -->

## When to Activate

Activate this skill when:
- The user explicitly asks for X
- The conversation references Y

## Methodology

(skill body content...)

<!--
Reading map for later sessions:
   - s02: .plugin/plugin.json + .claude-plugin/marketplace.json (plugin manifest shape)
   - s03: scan a directory for any SKILL.md; build name → Skill map
   - s04: match user prompts against descriptions (regex + LLM-based)
   - s05: template substitution inside Body before injection
   - s06: invoke the skill — body becomes a system prompt
   - s07: resolve [[ref:foo.md]] and [[skill:other]] markers in Body
   - s08: end-to-end CLI

(Real upstream skills live in `skills/<14 names>/SKILL.md` — each one
larger than the template but identical in shape. See README.md for the
inventory.)
-->
