# Recording

`make record` runs `TestRecord` in `pkg/render/record_test.go`, against the
real API, with the key in `RENDER_API_KEY`. In a Claude Code session the
network proxy adds the key, so any value will do:
`RENDER_API_KEY=proxy-injected make record`. The key needs read and write
scopes for environment groups, webhooks, services, Postgres, Key Value and
projects. Free plans are enough: everything it makes is free.

It reads the workspace and asks for an unknown service, so that the 404 Render
answers is recorded. Then it makes a sandbox, every part named
`go-api-libs-record`, and works only there:

- an environment group with a variable and a secret file: read, listed,
  renamed, the variable and the file changed and read;
- a disabled webhook to `example.com`: read, renamed, its events listed;
- a static site built from `render-examples/express-hello-world`: read,
  listed, renamed, its first deploy awaited, deploys and events listed, a
  variable and a secret file set, read and deleted, linked to the environment
  group and unlinked, deployed again;
- a free Postgres and a free Key Value: read, listed, their connection info
  read;
- a project with an environment: read, its environments listed and read.

Every list is filtered to the sandbox's name or project, so the workspace's
own resources are never read. Each part is deleted in the test's cleanup, so
it goes even where the test fails.

`maskAccount` masks the recordings before they replace
`api/interactions.json`: every value the answers about the workspace give
under `id`, `name` or `email`, wherever it occurs, as the owner's ID in a
request body; and the members `email` and the connection strings and
commands of Postgres and Key Value, which carry a password. cassette masks
`password`, `secret`, a webhook's, and the `Authorization` header itself.
