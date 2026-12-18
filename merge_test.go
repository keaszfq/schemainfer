package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMergeIntegerIntoNumber(t *testing.T) {
	tests := []struct {
		name  string
		left  any
		right any
		want  []string
	}{
		{"integer then number", json.Number("1"), json.Number("1.5"), []string{"number"}},
		{"number then integer", json.Number("1.5"), json.Number("1"), []string{"number"}},
		{"string then null", "x", nil, []string{"null", "string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inferRecords([]any{tt.left, tt.right})
			if !reflect.DeepEqual(got.Type, tt.want) {
				t.Fatalf("type = %v, want %v", got.Type, tt.want)
			}
		})
	}
}
