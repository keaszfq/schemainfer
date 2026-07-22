package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestInferScalars(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  []string
	}{
		{"null", nil, []string{"null"}},
		{"boolean", false, []string{"boolean"}},
		{"integer", json.Number("12"), []string{"integer"}},
		{"number", json.Number("12.5"), []string{"number"}},
		{"string", "hello", []string{"string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inferValue(tt.value)
			if !reflect.DeepEqual(got.Type, tt.want) {
				t.Fatalf("type = %v, want %v", got.Type, tt.want)
			}
		})
	}
}

func TestInferObjectMerge(t *testing.T) {
	records := []any{
		map[string]any{"id": json.Number("1"), "active": true},
		map[string]any{"id": json.Number("2"), "score": json.Number("3.5")},
	}
	got := inferRecords(records)
	if !reflect.DeepEqual(got.Type, []string{"object"}) {
		t.Fatalf("root type = %v", got.Type)
	}
	if !reflect.DeepEqual(got.Required, []string{"id"}) {
		t.Fatalf("required = %v", got.Required)
	}
	if !reflect.DeepEqual(got.Properties["id"].Type, []string{"integer"}) {
		t.Fatalf("id type = %v", got.Properties["id"].Type)
	}
	if !reflect.DeepEqual(got.Properties["score"].Type, []string{"number"}) {
		t.Fatalf("score type = %v", got.Properties["score"].Type)
	}
}

func TestInferArrayItems(t *testing.T) {
	records := []any{
		[]any{json.Number("1")},
		[]any{json.Number("2.5")},
	}
	got := inferRecords(records)
	if !reflect.DeepEqual(got.Type, []string{"array"}) {
		t.Fatalf("root type = %v", got.Type)
	}
	if got.Items == nil || !reflect.DeepEqual(got.Items.Type, []string{"number"}) {
		t.Fatalf("items = %+v", got.Items)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantIn  string
		wantOut string
		wantErr bool
	}{
		{"positional then flag", []string{"samples.jsonl", "--out", "schema.json"}, "samples.jsonl", "schema.json", false},
		{"flag equals", []string{"--out=custom.json", "samples.jsonl"}, "samples.jsonl", "custom.json", false},
		{"default out", []string{"samples.jsonl"}, "samples.jsonl", "schema.json", false},
		{"missing input", []string{"--out", "schema.json"}, "", "", true},
		{"unknown flag", []string{"--fast", "samples.jsonl"}, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIn, gotOut, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if gotIn != tt.wantIn || gotOut != tt.wantOut {
				t.Fatalf("got (%q, %q), want (%q, %q)", gotIn, gotOut, tt.wantIn, tt.wantOut)
			}
		})
	}
}
