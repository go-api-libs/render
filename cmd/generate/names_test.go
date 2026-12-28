package main

import (
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func loadSchemas(t *testing.T, schemas string) *openapi.Document {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},` +
		`"components":{"schemas":` + schemas + `}}`))
	if err != nil {
		t.Fatal(err)
	}

	return doc
}

func TestRenameTypes(t *testing.T) {
	old := typeNames
	typeNames = map[string]string{"error": "APIError"}

	t.Cleanup(func() { typeNames = old })

	doc := loadSchemas(t, `{"error":{"type":"object"},"Other":{"type":"object"}}`)
	if err := renameTypes(doc); err != nil {
		t.Fatal(err)
	}

	if _, ok := doc.Components.Schemas["APIError"]; !ok {
		t.Error("error not renamed")
	}

	if _, ok := doc.Components.Schemas["Other"]; !ok {
		t.Error("Other renamed")
	}

	typeNames = map[string]string{"gone": "Gone"}

	if err := renameTypes(doc); err == nil || !strings.Contains(err.Error(), "gone") {
		t.Fatalf("got %v, want an error naming the stale entry", err)
	}
}

func TestObjectTypes(t *testing.T) {
	doc := loadSchemas(t, `{"A":{"properties":{"x":{"type":"string"}}},"B":{"type":"string"},`+
		`"C":{"properties":{"x":{"type":"string"}},"allOf":[{"type":"object"}]},"D":{}}`)
	objectTypes(doc)

	for name, want := range map[string]openapi.DataType{"A": openapi.TypeObject, "B": openapi.TypeString, "C": "", "D": ""} {
		if got := doc.Components.Schemas[name].Type; got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}
