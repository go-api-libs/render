package main

import (
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func loadDoc(t *testing.T, paths string) *openapi.Document {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":` + paths + `}`))
	if err != nil {
		t.Fatal(err)
	}

	return doc
}

// withTables sets both tables for the length of the test.
func withTables(t *testing.T, path, op map[string]string) {
	t.Helper()

	oldPath, oldOp := pathParameterDescriptions, operationParameterDescriptions
	pathParameterDescriptions, operationParameterDescriptions = path, op

	t.Cleanup(func() { pathParameterDescriptions, operationParameterDescriptions = oldPath, oldOp })
}

const twoOps = `{"/x/{id}":{"parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string"}}],` +
	`"get":{"parameters":[{"name":"state","in":"query","schema":{"type":"string"}},` +
	`{"name":"kept","in":"query","description":"Kept.","schema":{"type":"string"}}],"responses":{"204":{"description":"ok"}}},` +
	`"delete":{"responses":{"204":{"description":"ok"}}}}}`

func TestDescribeParameters(t *testing.T) {
	withTables(t, map[string]string{"id": "The ID."}, map[string]string{"GET /x/{id} state": "The state."})

	doc := loadDoc(t, twoOps)
	if err := describeParameters(doc); err != nil {
		t.Fatal(err)
	}

	pi := doc.Paths["/x/{id}"]
	if got := pi.Parameters[0].Value.Description; got != "The ID." {
		t.Errorf("id: got %q", got)
	}

	for _, ref := range pi.Get.Parameters {
		want := map[string]string{"state": "The state.", "kept": "Kept."}[ref.Value.Name]
		if got := ref.Value.Description; got != want {
			t.Errorf("%s: got %q, want %q", ref.Value.Name, got, want)
		}
	}
}

func TestDescribeParameters_Fails(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path, op map[string]string
		want     string
	}{
		{"a query parameter by name alone", map[string]string{"id": "The ID.", "state": "S."}, nil, `"state" has no description`},
		{"no entry for a path parameter", nil, map[string]string{"GET /x/{id} state": "S."}, `"id" has no description`},
		{"a stale path entry", map[string]string{"id": "The ID.", "other": "O."}, map[string]string{"GET /x/{id} state": "S."}, `"other" describes no parameter`},
		{"a stale operation entry", map[string]string{"id": "The ID."}, map[string]string{"GET /x/{id} state": "S.", "GET /y z": "Z."}, `"GET /y z" describes no parameter`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withTables(t, tc.path, tc.op)

			if err := describeParameters(loadDoc(t, twoOps)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error containing %s", err, tc.want)
			}
		})
	}
}
