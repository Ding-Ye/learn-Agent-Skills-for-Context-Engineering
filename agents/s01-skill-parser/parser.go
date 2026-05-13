package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Parse reads a SKILL.md file and returns a *Skill. The file must start
// with a YAML frontmatter block delimited by lines containing only "---",
// followed by an arbitrary Markdown body.
//
// We implement a tiny YAML subset by hand rather than pulling in
// gopkg.in/yaml.v3 — this keeps s01 dependency-free and forces the
// learner to confront how frontmatter maps to a struct.
//
// Supported shapes:
//   scalar:   key: value           (value plain, double-quoted, or single-quoted)
//   list:     key:                 (list items on following indented lines)
//               - item1
//               - item2
func Parse(path string) (*Skill, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	return ParseReader(path, f)
}

// ErrNoFrontmatter is returned when the file doesn't begin with `---`.
var ErrNoFrontmatter = errors.New("missing YAML frontmatter (must start with ---)")

func ParseReader(path string, r io.Reader) (*Skill, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)

	if !sc.Scan() {
		return nil, ErrNoFrontmatter
	}
	if strings.TrimRight(sc.Text(), "\r ") != "---" {
		return nil, ErrNoFrontmatter
	}

	var fmLines []string
	closed := false
	for sc.Scan() {
		ln := strings.TrimRight(sc.Text(), "\r ")
		if ln == "---" {
			closed = true
			break
		}
		fmLines = append(fmLines, ln)
	}
	if !closed {
		return nil, errors.New("frontmatter not closed by ---")
	}

	// Body: everything after the closing `---`. Strip up to one leading
	// blank separator line for ergonomic Markdown authoring.
	var body strings.Builder
	first := true
	for sc.Scan() {
		ln := sc.Text()
		if first {
			first = false
			if strings.TrimRight(ln, "\r ") == "" {
				continue
			}
		}
		body.WriteString(ln)
		body.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	extra, err := parseYAMLSubset(fmLines)
	if err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}

	name, _ := extra["name"].(string)
	desc, _ := extra["description"].(string)
	if name == "" {
		return nil, errors.New("frontmatter missing required field: name")
	}
	if desc == "" {
		return nil, errors.New("frontmatter missing required field: description")
	}
	delete(extra, "name")
	delete(extra, "description")

	return &Skill{
		Name:        name,
		Description: desc,
		Body:        body.String(),
		Path:        path,
		Extra:       extra,
	}, nil
}

// parseYAMLSubset is a tiny line-oriented YAML parser. It is NOT general:
// it handles only `key: value` and `key:\n  - item` shapes.
func parseYAMLSubset(lines []string) (map[string]any, error) {
	out := map[string]any{}

	i := 0
	for i < len(lines) {
		raw := lines[i]
		i++

		if strings.TrimSpace(raw) == "" {
			continue
		}
		if leadingSpaces(raw) != 0 {
			return nil, fmt.Errorf("unexpected indented line at top level: %q", raw)
		}

		idx := strings.Index(raw, ":")
		if idx < 0 {
			return nil, fmt.Errorf("invalid line (no colon): %q", raw)
		}
		k := strings.TrimSpace(raw[:idx])
		v := strings.TrimSpace(raw[idx+1:])
		if k == "" {
			return nil, fmt.Errorf("empty key in line: %q", raw)
		}

		// Inline value.
		if v != "" {
			out[k] = coerce(unquote(v))
			continue
		}

		// Block value — peek next lines for list items.
		var items []any
		for i < len(lines) {
			next := lines[i]
			if strings.TrimSpace(next) == "" {
				i++
				continue
			}
			indent := leadingSpaces(next)
			if indent == 0 {
				break // back at top level — new key
			}
			trim := strings.TrimSpace(next)
			if !strings.HasPrefix(trim, "- ") && trim != "-" {
				return nil, fmt.Errorf("expected list item under key %q, got %q", k, next)
			}
			item := strings.TrimSpace(strings.TrimPrefix(trim, "-"))
			items = append(items, coerce(unquote(item)))
			i++
		}
		out[k] = items
	}

	return out, nil
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[0] == s[len(s)-1] {
		return s[1 : len(s)-1]
	}
	return s
}

// coerce promotes "true"/"false"/integers to typed values; everything
// else stays a string.
func coerce(s string) any {
	switch s {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}
