package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/MarkRosemaker/openapi"
)

// pathParameterDescriptions says what a path parameter upstream leaves undescribed is, by its name: a path
// parameter of a name means the same on every path, the ID of what the path names. The generated specification must
// pass ValidateStrict, which wants every parameter described. Each is worded as upstream words the parameter of that
// name elsewhere, or as the path says, as a sandbox's ports.
var pathParameterDescriptions = map[string]string{
	"attempt":          "The number of the failed attempt of the step.",
	"buildId":          "The ID of the build.",
	"buildSourceId":    "The ID of the build source.",
	"envGroupId":       "The ID of the environment group.",
	"maintenanceRunID": "The ID of the maintenance run.",
	"environmentId":    "The ID of the environment.",
	"port":             "The number of the sandbox's port.",
	"postgresId":       "The ID of the Postgres instance.",
	"projectId":        "The ID of the project.",
	"redisId":          "The ID of the Key Value instance.",
	"serviceId":        "The ID of the service.",
	"username":         "The username of the credential.",
}

// operationParameterDescriptions says what another parameter upstream leaves undescribed is, by method, path and
// name, where its name says too little: what a resourceId or a state is depends on the operation.
var operationParameterDescriptions = map[string]string{
	// upstream describes the items: "The ID of an env group, a service, a Postgres database, or a Redis instance"
	"DELETE /environments/{environmentId}/resources resourceIds": "The IDs of the resources to remove from the environment: environment groups, services, Postgres or Key Value instances.",
	// upstream describes the items: "The Id of a resource that can undergo maintenance"
	"GET /maintenance resourceId": "Filter for maintenance runs of these resources: services, Postgres or Key Value instances.",
	"GET /maintenance state":      "Filter for maintenance runs in these states.",
	// upstream's description of the same filter on other lists
	"GET /build-sources projectId": "Filter for build sources that belong to a project.",
	// the step it returns has failedAttempts
	"GET /flow-runs/{flowRunId}/steps/{stepSeq} includeAttempts": "Whether to include the step's failed attempts.",
	// upstream words envVarKey under secret-files so
	"PUT /env-groups/{envGroupId}/secret-files/{envVarKey} envVarKey": "The name of the secret file.",
}

// describeParameters gives each parameter upstream leaves undescribed its description from
// operationParameterDescriptions or, for a path parameter, pathParameterDescriptions, and fails where one has none
// there, or where an entry describes no parameter at all.
func describeParameters(doc *openapi.Document) error {
	used := map[string]bool{}

	describe := func(method, path string, params openapi.ParameterList) error {
		for _, ref := range params {
			p := ref.Value
			if ref.Ref != nil || p.Description != "" {
				continue
			}

			key := method + " " + path + " " + p.Name
			if d, ok := operationParameterDescriptions[key]; ok {
				p.Description, used[key] = d, true
				continue
			}

			if d, ok := pathParameterDescriptions[p.Name]; ok && p.In == openapi.ParameterLocationPath {
				p.Description, used[p.Name] = d, true
				continue
			}

			return fmt.Errorf("%s: parameter %q has no description: add it to pathParameterDescriptions, "+
				"or operationParameterDescriptions as %q", path, p.Name, key)
		}

		return nil
	}

	for path, pi := range doc.Paths.ByIndex() {
		for method, op := range pi.Operations {
			// a parameter of the path applies to each of its operations
			if err := describe(method, string(path), pi.Parameters); err != nil {
				return err
			}

			if err := describe(method, string(path), op.Parameters); err != nil {
				return err
			}
		}
	}

	for _, table := range []map[string]string{pathParameterDescriptions, operationParameterDescriptions} {
		for _, key := range slices.Sorted(maps.Keys(table)) {
			if !used[key] {
				return fmt.Errorf("%q describes no parameter upstream leaves undescribed: remove it", key)
			}
		}
	}

	return nil
}
