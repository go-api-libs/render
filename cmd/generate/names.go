package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/MarkRosemaker/openapi"
	edit "github.com/MarkRosemaker/openapi-edit"
)

// typeNames renames schemas whose names, as upstream or flatten gives them, say too little or collide in Go.
var typeNames = map[string]string{
	// a field of the conflict union below is named after its type, and a type with a field Error can have no method
	// Error, which it needs to be returned as an error
	"error": "APIError",
	// envVar and EnvVar, the union of it and EnvVarOneOf, differ only in case, which Go names apart as EnvVar2
	"envVar":      "EnvVarKeyValue",
	"EnvVarOneOf": "EnvVarGenerated",
	// envVars and EnvVars differ only in case too: this one is an environment group's
	"envVars": "EnvGroupEnvVars",
	// the first variant of the conflict ExposeSandboxPort answers, a sandbox's limit of ports reached
	"ExposeSandboxPortConflictAnyOf0": "PortLimitError",
}

// renameTypes renames the schemas typeNames names, and fails where one no longer exists.
func renameTypes(doc *openapi.Document) error {
	unused := maps.Clone(typeNames)

	if err := edit.RenameSchemasFunc(doc, func(name string) string {
		if to, ok := typeNames[name]; ok {
			delete(unused, name)
			return to
		}

		return name
	}); err != nil {
		return err
	}

	if len(unused) > 0 {
		return fmt.Errorf("typeNames names schemas upstream no longer has: %s",
			strings.Join(slices.Sorted(maps.Keys(unused)), ", "))
	}

	return nil
}
