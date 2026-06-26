package main

import "sort"

const draft2020 = "https://json-schema.org/draft/2020-12/schema"

type Schema struct {
	Schema      string             `json:"$schema,omitempty"`
	Type        []string           `json:"type,omitempty"`
	Properties  map[string]*Schema `json:"properties,omitempty"`
	Required    []string           `json:"required,omitempty"`
	Items       *Schema            `json:"items,omitempty"`
	requiredSet bool
}

func (s *Schema) normalize() {
	if s == nil {
		return
	}
	s.Type = normalizeTypes(s.Type)
	sort.Strings(s.Required)
	s.Required = uniqueStrings(s.Required)
	if len(s.Properties) == 0 {
		s.Properties = nil
	}
	if s.Items != nil {
		s.Items.normalize()
	}
}

func normalizeTypes(types []string) []string {
	seen := make(map[string]bool, len(types))
	for _, value := range types {
		if value != "" {
			seen[value] = true
		}
	}
	if seen["number"] {
		delete(seen, "integer")
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func uniqueStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := in[:0]
	for i, value := range in {
		if i == 0 || value != in[i-1] {
			out = append(out, value)
		}
	}
	return out
}
