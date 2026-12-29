# When upstream outgrows cmd/generate

`cmd/generate` builds the library from Render's own specification,
`api/openapi-v1_original.json`, which `go generate` fetches afresh outside a
Claude Code session or CI, together with Render's index of its API reference,
`api/llms.txt`. Where Render's docs refuse the fetch with 403 Forbidden, as
the Cloudflare in front of them refuses some servers, it keeps the committed
copy and logs that it did; any other answer but 200 fails.

Upstream writes OpenAPI 3.0; the openapi library reads 3.1. `upgrade.go`
turns the one into the other by rules, before the library reads it:

- `bearerOnly` keeps the `BearerAuth` scheme alone and names the variable the
  client reads the key from `RENDER_API_KEY`; it fails if upstream renames the
  scheme.
- `inlinePathRefs` replaces each reference into `#/paths`, or into the inside
  of a component, with a copy of what it points at: codegen would name the
  type after the pointer's last segment, such as `schema`, and the openapi
  library resolves no reference into a component's inside.
- `dropWebSockets` leaves out an operation that answers by switching
  protocols, as `/logs/subscribe` upgrades to a WebSocket.
- `emptyBody` drops a request body that names no media type.
- `arrayRequired` drops `required` from an array, where upstream lists
  `items`.
- `unionType` drops `"type": "object"` beside a `oneOf` or `anyOf` with no
  properties of its own, which codegen would read as an empty struct.
- `nullableRef` and `singleAllOf` turn an `allOf` of one schema into that
  schema, or that schema or null where it is nullable.
- `nullable` and `exclusiveBounds` are 3.0's forms of the null type and of
  exclusive bounds; a pattern Go's regexp package cannot compile, the format
  `int` and `minProperties` are dropped.

After the openapi-enrich, openapi-flatten and openapi-compress passes, run as
libraries with the recordings in `api/interactions.json`, `objectTypes` gives
a schema with properties and no type the object type, and `renameTypes`
renames schemas. Then openapi-codegen writes `pkg/render`. `TestRun` runs all
of it offline and finds the result as committed.

Three tables hold what no rule can know. When upstream changes in a way one no
longer fits, `go generate` fails and names it; an entry nothing needs fails
the run too:

- `pathParameterDescriptions` in `parameters.go`: what a path parameter
  upstream leaves undescribed is, by its name, the ID of what the path names.
- `operationParameterDescriptions` in `parameters.go`: what any other
  undescribed parameter is, by method, path and name, as a `state` or a
  `resourceId` means something else on each operation. The generated
  specification must pass `ValidateStrict`, which wants every parameter
  described.
- `typeNames` in `names.go`: schemas renamed where their names collide in Go,
  as `envVar` and `EnvVar`, or say too little.

`pkg/render/errors.go` is hand-written: it gives each error body the API sends
an `Error` method. A new error schema upstream fails the build until it has
one.
