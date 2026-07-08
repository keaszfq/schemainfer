package main

import (
	"encoding/json"
	"sort"
	"strings"
)

func inferRecords(records []any) *Schema {
	root := &Schema{Schema: draft2020}
	for _, record := range records {
		mergeInto(root, inferValue(record))
	}
	root.normalize()
	return root
}

func inferValue(v any) *Schema {
	switch x := v.(type) {
	case nil:
		return &Schema{Type: []string{"null"}}
	case bool:
		return &Schema{Type: []string{"boolean"}}
	case json.Number:
		if isInteger(x.String()) {
			return &Schema{Type: []string{"integer"}}
		}
		return &Schema{Type: []string{"number"}}
	case string:
		return &Schema{Type: []string{"string"}}
	case []any:
		out := &Schema{Type: []string{"array"}}
		for _, item := range x {
			mergeInto(out, &Schema{Items: inferValue(item)})
		}
		return out
	case map[string]any:
		out := &Schema{Type: []string{"object"}, Properties: map[string]*Schema{}, requiredSet: true}
		for key, value := range x {
			out.Properties[key] = inferValue(value)
			out.Required = append(out.Required, key)
		}
		return out
	default:
		return &Schema{}
	}
}

func mergeInto(dst, src *Schema) {
	if dst == nil || src == nil {
		return
	}
	dst.Type = append(dst.Type, src.Type...)
	if src.Properties != nil {
		if dst.Properties == nil {
			dst.Properties = map[string]*Schema{}
		}
		for key, value := range src.Properties {
			if existing, ok := dst.Properties[key]; ok {
				mergeInto(existing, value)
			} else {
				dst.Properties[key] = value
			}
		}
	}
	if src.requiredSet {
		if !dst.requiredSet {
			dst.Required = append([]string(nil), src.Required...)
			dst.requiredSet = true
		} else {
			dst.Required = intersectStrings(dst.Required, src.Required)
		}
	}
	if src.Items != nil {
		if dst.Items == nil {
			dst.Items = src.Items
		} else {
			mergeInto(dst.Items, src.Items)
		}
	}
	dst.normalize()
}

func intersectStrings(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	set := make(map[string]bool, len(b))
	for _, value := range b {
		set[value] = true
	}
	out := make([]string, 0, len(a))
	for _, value := range a {
		if set[value] {
			out = append(out, value)
		}
	}
	sort.Strings(out)
	return out
}

func isInteger(raw string) bool {
	if raw == "" {
		return false
	}
	return !strings.ContainsAny(raw, ".eE")
}
