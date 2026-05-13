package main

// Skill is the parsed representation of a SKILL.md file. The shape is
// modelled on Anthropic's Skills protocol: a YAML frontmatter block
// followed by a Markdown body.
//
// Required frontmatter fields are Name and Description; everything else
// lands in Extra so downstream sessions can use unknown fields (e.g.
// version, dependencies) without modifying this struct.
type Skill struct {
	Name        string
	Description string
	Body        string
	Path        string         // absolute path of the source file
	Extra       map[string]any // unrecognised frontmatter
}

// MustString returns Extra[key] as a string, or "" if absent / wrong type.
func (s *Skill) MustString(key string) string {
	if v, ok := s.Extra[key].(string); ok {
		return v
	}
	return ""
}
