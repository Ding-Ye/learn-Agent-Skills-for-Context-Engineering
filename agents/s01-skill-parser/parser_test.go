package main

import (
	"errors"
	"strings"
	"testing"
)

func TestParse_Valid(t *testing.T) {
	s, err := Parse("testdata/valid.md")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if s.Name != "context-fundamentals" {
		t.Errorf("name = %q", s.Name)
	}
	if !strings.Contains(s.Description, "attention mechanics") {
		t.Errorf("description missing key phrase: %q", s.Description)
	}
	if !strings.HasPrefix(s.Body, "# Context Engineering Fundamentals") {
		t.Errorf("body starts: %q", s.Body[:30])
	}
	if v, ok := s.Extra["version"].(string); !ok || v != "1.0.0" {
		t.Errorf("version: %v", s.Extra["version"])
	}
	if v, ok := s.Extra["strict"].(bool); !ok || !v {
		t.Errorf("strict: %v", s.Extra["strict"])
	}
	tags, ok := s.Extra["tags"].([]any)
	if !ok || len(tags) != 2 {
		t.Fatalf("tags: %v (%T)", s.Extra["tags"], s.Extra["tags"])
	}
	if tags[0] != "context" || tags[1] != "foundational" {
		t.Errorf("tags content: %v", tags)
	}
}

func TestParse_MissingFrontmatter(t *testing.T) {
	_, err := Parse("testdata/no-frontmatter.md")
	if !errors.Is(err, ErrNoFrontmatter) {
		t.Fatalf("want ErrNoFrontmatter, got %v", err)
	}
}

func TestParse_MissingRequiredField(t *testing.T) {
	_, err := Parse("testdata/missing-name.md")
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Fatalf("want missing-name error, got %v", err)
	}
}

func TestParse_QuotedValues(t *testing.T) {
	src := "---\nname: \"my-skill\"\ndescription: 'has quotes'\n---\nbody\n"
	s, err := ParseReader("/in-mem", strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "my-skill" || s.Description != "has quotes" {
		t.Errorf("got name=%q desc=%q", s.Name, s.Description)
	}
}

func TestParse_CRLF(t *testing.T) {
	src := "---\r\nname: crlf-skill\r\ndescription: works with CRLF\r\n---\r\nbody\r\n"
	s, err := ParseReader("/in-mem", strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "crlf-skill" {
		t.Errorf("name=%q", s.Name)
	}
}

func TestParse_UnclosedFrontmatter(t *testing.T) {
	src := "---\nname: x\ndescription: y\nbody never closes the frontmatter\n"
	_, err := ParseReader("/in-mem", strings.NewReader(src))
	if err == nil || !strings.Contains(err.Error(), "not closed") {
		t.Fatalf("want not-closed error, got %v", err)
	}
}
